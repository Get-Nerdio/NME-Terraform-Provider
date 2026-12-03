package provider

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	nmeapi "github.com/nerdio/terraform-provider-nme/internal/client/api"
)

var _ resource.Resource = (*workspaceResource)(nil)
var _ resource.ResourceWithConfigure = (*workspaceResource)(nil)
var _ resource.ResourceWithImportState = (*workspaceResource)(nil)

type workspaceResource struct {
	client *nmeapi.Client
}

type workspaceModel struct {
	ID              types.String `tfsdk:"id"`
	ResourceGroupID types.String `tfsdk:"resource_group_id"`
	Name            types.String `tfsdk:"name"`
	Location        types.String `tfsdk:"location"`
	FriendlyName    types.String `tfsdk:"friendly_name"`
	Description     types.String `tfsdk:"description"`
	DeploymentScope types.String `tfsdk:"deployment_scope"`
}

func NewWorkspaceResource() resource.Resource {
	return &workspaceResource{}
}

func (r *workspaceResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_workspace"
}

func (r *workspaceResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages an NME workspace.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Azure workspace ID in the form `/subscriptions/{subscription_id}/resourceGroups/{resource_group}/providers/Microsoft.DesktopVirtualization/workspaces/{name}`.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"resource_group_id": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Azure resource group ID that contains the workspace. This can reference `nme_linked_resource_group.example.id` or `data.nme_linked_resource_group.example.id`.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Azure Virtual Desktop workspace name.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"location": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Azure location for the workspace.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"friendly_name": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Friendly display name for the workspace. Updates are not supported until the generated NME workspace update API is available.",
			},
			"deployment_scope": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Workspace deployment scope: Geographical or Regional.",
				Validators: []validator.String{
					stringvalidator.OneOf(string(nmeapi.WorkspaceDeploymentScopeGeographical), string(nmeapi.WorkspaceDeploymentScopeRegional)),
				},
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"description": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Description for the workspace. Updates are not supported until the generated NME workspace update API is available.",
			},
		},
	}
}

func (r *workspaceResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	clients, ok := req.ProviderData.(*providerClients)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Resource Configure Type",
			fmt.Sprintf("Expected *providerClients, got: %T. Please report this issue to the provider developers.", req.ProviderData),
		)
		return
	}

	r.client = clients.generated
}

func (r *workspaceResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan workspaceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if r.client == nil {
		resp.Diagnostics.AddError("Unconfigured NME Client", "The provider client was not configured before creating the workspace.")
		return
	}

	input := expandWorkspaceCreate(plan, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	created, err := r.client.NmeWorkspaceNew(ctx, &input)
	if err != nil {
		resp.Diagnostics.AddError("Unable to create workspace", generatedClientErrorDetail(err))
		return
	}

	if created != nil {
		if workspace, ok := created.Payload.Get(); ok {
			state := flattenWorkspace(workspace)
			state.DeploymentScope = plan.DeploymentScope
			resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
			return
		}
	}

	resourceGroupID, err := parseARMResourceGroupID(plan.ResourceGroupID.ValueString())
	if err != nil {
		resp.Diagnostics.AddAttributeError(path.Root("resource_group_id"), "Invalid workspace resource group ID", err.Error())
		return
	}

	workspace, err := getGeneratedWorkspaceByCompositeID(ctx, r.client, resourceGroupID.SubscriptionID, resourceGroupID.ResourceGroup, plan.Name.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Unable to read created workspace", generatedClientErrorDetail(err))
		return
	}

	state := flattenWorkspace(*workspace)
	state.DeploymentScope = plan.DeploymentScope
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *workspaceResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state workspaceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if r.client == nil {
		resp.Diagnostics.AddError("Unconfigured NME Client", "The provider client was not configured before reading the workspace.")
		return
	}

	resourceGroupID, err := parseARMResourceGroupID(state.ResourceGroupID.ValueString())
	if err != nil {
		resp.Diagnostics.AddAttributeError(path.Root("resource_group_id"), "Invalid workspace resource group ID", err.Error())
		return
	}

	workspace, err := getGeneratedWorkspaceByCompositeID(ctx, r.client, resourceGroupID.SubscriptionID, resourceGroupID.ResourceGroup, state.Name.ValueString())
	if errors.Is(err, errNMEObjectNotFound) || isGeneratedNotFoundError(err) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Unable to read workspace", generatedClientErrorDetail(err))
		return
	}

	newState := flattenWorkspace(*workspace)
	newState.DeploymentScope = state.DeploymentScope
	resp.Diagnostics.Append(resp.State.Set(ctx, &newState)...)
}

func (r *workspaceResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan workspaceModel
	var state workspaceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.AddError(
		"Workspace updates are not supported",
		"The current generated NME API client does not expose a workspace update method. This Terraform resource is ready for update support once the API method is generated; for now, recreate the workspace to change friendly_name or description.",
	)
}

func (r *workspaceResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state workspaceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if r.client == nil {
		resp.Diagnostics.AddError("Unconfigured NME Client", "The provider client was not configured before deleting the workspace.")
		return
	}

	resourceGroupID, err := parseARMResourceGroupID(state.ResourceGroupID.ValueString())
	if err != nil {
		resp.Diagnostics.AddAttributeError(path.Root("resource_group_id"), "Invalid workspace resource group ID", err.Error())
		return
	}

	params := nmeapi.NmeWorkspaceRemoveParams{
		SubscriptionId: resourceGroupID.SubscriptionID,
		ResourceGroup:  resourceGroupID.ResourceGroup,
		WorkspaceName:  strings.TrimSpace(state.Name.ValueString()),
	}
	if _, err := r.client.NmeWorkspaceRemove(ctx, params); err != nil && !isGeneratedNotFoundError(err) {
		resp.Diagnostics.AddError("Unable to delete workspace", generatedClientErrorDetail(err))
	}
}

func (r *workspaceResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	importID, err := parseARMWorkspaceID(req.ID)
	if err != nil {
		resp.Diagnostics.AddError("Invalid workspace import ID", err.Error())
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), importID.String())...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("resource_group_id"), importID.ResourceGroupID().String())...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("name"), importID.Name)...)
}

func expandWorkspaceCreate(model workspaceModel, diags *diag.Diagnostics) nmeapi.WorkspaceCreate {
	resourceGroupID, err := parseARMResourceGroupID(model.ResourceGroupID.ValueString())
	if err != nil {
		diags.AddAttributeError(path.Root("resource_group_id"), "Invalid workspace resource group ID", err.Error())
		return nmeapi.WorkspaceCreate{}
	}
	return nmeapi.WorkspaceCreate{
		ID: nmeapi.WvdObjectId{
			SubscriptionId: uuid.MustParse(strings.TrimSpace(resourceGroupID.SubscriptionID)),
			ResourceGroup:  resourceGroupID.ResourceGroup,
			Name:           strings.TrimSpace(model.Name.ValueString()),
		},
		Location:        strings.TrimSpace(model.Location.ValueString()),
		FriendlyName:    optNilString(model.FriendlyName),
		Description:     optNilString(model.Description),
		DeploymentScope: nmeapi.WorkspaceDeploymentScope(model.DeploymentScope.ValueString()),
	}
}

func flattenWorkspace(workspace nmeapi.ArmWorkspace) workspaceModel {
	subscriptionID := workspace.ID.SubscriptionId.String()
	return workspaceModel{
		ID:              types.StringValue(azureWorkspaceID{SubscriptionID: subscriptionID, ResourceGroup: workspace.ID.ResourceGroup, Name: workspace.ID.Name}.String()),
		ResourceGroupID: types.StringValue(azureResourceGroupID{SubscriptionID: subscriptionID, ResourceGroup: workspace.ID.ResourceGroup}.String()),
		Name:            types.StringValue(workspace.ID.Name),
		Location:        types.StringValue(workspace.Location),
		FriendlyName:    stringFromOptNil(workspace.FriendlyName),
		Description:     stringFromOptNil(workspace.Description),
	}
}
