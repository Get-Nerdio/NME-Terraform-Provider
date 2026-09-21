package provider

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	nmeapi "github.com/nerdio/terraform-provider-nme/internal/client/api"
)

var _ resource.Resource = (*linkedResourceGroupResource)(nil)
var _ resource.ResourceWithConfigure = (*linkedResourceGroupResource)(nil)
var _ resource.ResourceWithImportState = (*linkedResourceGroupResource)(nil)

type linkedResourceGroupResource struct {
	client *nmeapi.Client
}

type linkedResourceGroupModel struct {
	ID             types.String `tfsdk:"id"`
	DbID           types.String `tfsdk:"db_id"`
	SubscriptionID types.String `tfsdk:"subscription_id"`
	Name           types.String `tfsdk:"name"`
	IsDefault      types.Bool   `tfsdk:"is_default"`
}

func NewLinkedResourceGroupResource() resource.Resource {
	return &linkedResourceGroupResource{}
}

func (r *linkedResourceGroupResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_linked_resource_group"
}

func (r *linkedResourceGroupResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages an NME linked Azure resource group.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Azure resource group ID in the form `/subscriptions/{subscription_id}/resourceGroups/{name}`.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"db_id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "NME database ID for the linked resource group.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"subscription_id": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Azure subscription ID that contains the linked resource group. This can be set from `data.nme_linked_subscription.example.id`.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Azure resource group name to link.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"is_default": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Whether this linked resource group is the default resource group.",
				PlanModifiers: []planmodifier.Bool{
					boolplanmodifier.RequiresReplace(),
				},
			},
		},
	}
}

func (r *linkedResourceGroupResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *linkedResourceGroupResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan linkedResourceGroupModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if r.client == nil {
		resp.Diagnostics.AddError("Unconfigured NME Client", "The provider client was not configured before creating the linked resource group.")
		return
	}

	params := linkedResourceGroupNewParams(plan.SubscriptionID, plan.Name, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	input := nmeapi.LinkedResourceGroupCreate{IsDefault: linkedResourceGroupBoolValue(plan.IsDefault)}
	created, err := r.client.NmeLinkedResourceGroupNew(ctx, &input, params)
	if err != nil {
		resp.Diagnostics.AddError("Unable to create linked resource group", generatedClientErrorDetail(err))
		return
	}
	if err := waitGeneratedJob(ctx, r.client, created); err != nil {
		resp.Diagnostics.AddError("Unable to wait for linked resource group creation", err.Error())
		return
	}

	resourceGroup, err := getGeneratedLinkedResourceGroupByCompositeID(ctx, r.client, plan.SubscriptionID.ValueString(), plan.Name.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Unable to read created linked resource group", generatedClientErrorDetail(err))
		return
	}

	state := flattenLinkedResourceGroup(*resourceGroup)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *linkedResourceGroupResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state linkedResourceGroupModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if r.client == nil {
		resp.Diagnostics.AddError("Unconfigured NME Client", "The provider client was not configured before reading the linked resource group.")
		return
	}

	resourceGroup, err := getGeneratedLinkedResourceGroupByCompositeID(ctx, r.client, state.SubscriptionID.ValueString(), state.Name.ValueString())
	if errors.Is(err, errNMEObjectNotFound) || isGeneratedNotFoundError(err) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Unable to read linked resource group", generatedClientErrorDetail(err))
		return
	}

	newState := flattenLinkedResourceGroup(*resourceGroup)
	resp.Diagnostics.Append(resp.State.Set(ctx, &newState)...)
}

func (r *linkedResourceGroupResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	resp.Diagnostics.AddError(
		"Linked resource group updates are not supported",
		"The generated NME API client does not expose a linked resource group update method. Recreate the resource to change linked resource group settings.",
	)
}

func (r *linkedResourceGroupResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state linkedResourceGroupModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if r.client == nil {
		resp.Diagnostics.AddError("Unconfigured NME Client", "The provider client was not configured before deleting the linked resource group.")
		return
	}

	params := linkedResourceGroupRemoveParams(state.SubscriptionID, state.Name, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	deleted, err := r.client.NmeLinkedResourceGroupRemove(ctx, params)
	if err != nil {
		if isGeneratedNotFoundError(err) {
			return
		}
		resp.Diagnostics.AddError("Unable to delete linked resource group", generatedClientErrorDetail(err))
		return
	}
	if err := waitGeneratedJob(ctx, r.client, deleted); err != nil {
		resp.Diagnostics.AddError("Unable to wait for linked resource group deletion", err.Error())
	}
}

func (r *linkedResourceGroupResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	importID, err := parseARMResourceGroupID(req.ID)
	if err != nil {
		resp.Diagnostics.AddError("Invalid linked resource group import ID", err.Error())
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), importID.String())...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("subscription_id"), importID.SubscriptionID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("name"), importID.ResourceGroup)...)
}

func linkedResourceGroupNewParams(subscriptionID types.String, name types.String, diags *diag.Diagnostics) nmeapi.NmeLinkedResourceGroupNewParams {
	parsedSubscriptionID, err := uuid.Parse(strings.TrimSpace(subscriptionID.ValueString()))
	if err != nil {
		diags.AddAttributeError(path.Root("subscription_id"), "Invalid linked resource group subscription ID", err.Error())
		return nmeapi.NmeLinkedResourceGroupNewParams{}
	}

	return nmeapi.NmeLinkedResourceGroupNewParams{
		SubscriptionId: parsedSubscriptionID,
		ResourceGroup:  strings.TrimSpace(name.ValueString()),
	}
}

func linkedResourceGroupRemoveParams(subscriptionID types.String, name types.String, diags *diag.Diagnostics) nmeapi.NmeLinkedResourceGroupRemoveParams {
	parsedSubscriptionID, err := uuid.Parse(strings.TrimSpace(subscriptionID.ValueString()))
	if err != nil {
		diags.AddAttributeError(path.Root("subscription_id"), "Invalid linked resource group subscription ID", err.Error())
		return nmeapi.NmeLinkedResourceGroupRemoveParams{}
	}

	return nmeapi.NmeLinkedResourceGroupRemoveParams{
		SubscriptionId: parsedSubscriptionID,
		ResourceGroup:  strings.TrimSpace(name.ValueString()),
	}
}

func linkedResourceGroupBoolValue(value types.Bool) bool {
	if value.IsNull() || value.IsUnknown() {
		return false
	}
	return value.ValueBool()
}

func flattenLinkedResourceGroup(resourceGroup nmeapi.LinkedResourceGroup) linkedResourceGroupModel {
	subscriptionID := strings.TrimSpace(resourceGroup.SubscriptionId)
	name := strings.TrimSpace(resourceGroup.Name)
	return linkedResourceGroupModel{
		ID:             types.StringValue(azureResourceGroupID{SubscriptionID: subscriptionID, ResourceGroup: name}.String()),
		DbID:           types.StringValue(resourceGroup.DbId.String()),
		SubscriptionID: types.StringValue(subscriptionID),
		Name:           types.StringValue(name),
		IsDefault:      types.BoolValue(resourceGroup.IsDefault),
	}
}
