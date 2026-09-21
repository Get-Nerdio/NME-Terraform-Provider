package provider

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/google/uuid"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	nmeapi "github.com/nerdio/terraform-provider-nme/internal/client/api"
)

var _ resource.Resource = (*userAssignmentResource)(nil)
var _ resource.ResourceWithConfigure = (*userAssignmentResource)(nil)
var _ resource.ResourceWithImportState = (*userAssignmentResource)(nil)

type userAssignmentResource struct {
	client *nmeapi.Client
}

type userAssignmentModel struct {
	ID            types.String `tfsdk:"id"`
	ObjectID      types.String `tfsdk:"object_id"`
	ObjectType    types.String `tfsdk:"object_type"`
	Role          types.String `tfsdk:"role"`
	AVDWorkspaces types.List   `tfsdk:"avd_workspaces"`
}

type userAssignmentWorkspaceModel struct {
	WorkspaceID types.String `tfsdk:"workspace_id"`
	HostPoolIDs types.List   `tfsdk:"host_pool_ids"`
}

func NewUserAssignmentResource() resource.Resource {
	return &userAssignmentResource{}
}

func (r *userAssignmentResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_user_assignment"
}

func (r *userAssignmentResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages NME user, group, or service principal workspace assignments.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Canonical object ID for the assignment.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"object_id": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Microsoft Entra object ID for the user, group, or service principal. This can reference `data.azuread_user.example.object_id`, `data.azuread_group.example.object_id`, or `data.azuread_service_principal.example.object_id`.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"object_type": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Type of Entra object assigned to workspaces (`User`, `Group`, or `ServicePrincipal`).",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"role": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Role currently assigned to the object in NME.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"avd_workspaces": schema.ListNestedAttribute{
				Required:            true,
				MarkdownDescription: "List of Azure Virtual Desktop workspaces assigned to the object.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"workspace_id": schema.StringAttribute{
							Required:            true,
							MarkdownDescription: "Azure workspace ID. This can reference `nme_workspace.example.id` or `data.nme_workspace.example.id`.",
						},
						"host_pool_ids": schema.ListAttribute{
							ElementType:         types.StringType,
							Computed:            true,
							MarkdownDescription: "Host pool scope returned by NME for the workspace assignment.",
						},
					},
				},
			},
		},
	}
}

func (r *userAssignmentResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *userAssignmentResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan userAssignmentModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if r.client == nil {
		resp.Diagnostics.AddError("Unconfigured NME Client", "The provider client was not configured before creating the user assignment.")
		return
	}

	objectID, ok := parseUserAssignmentObjectID(path.Root("object_id"), plan.ObjectID, &resp.Diagnostics)
	if !ok {
		return
	}

	request := expandUserAssignmentUpdate(ctx, plan, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	created, err := r.client.NmeRbacAssignmentSet(ctx, request, nmeapi.NmeRbacAssignmentSetParams{ObjectId: objectID})
	if err != nil {
		resp.Diagnostics.AddError("Unable to create user assignment", generatedClientErrorDetail(err))
		return
	}
	if err := waitGeneratedRbacAssignmentJob(ctx, r.client, created); err != nil {
		resp.Diagnostics.AddError("Unable to wait for user assignment creation", err.Error())
		return
	}

	assignment, err := getGeneratedRbacAssignmentByObjectID(ctx, r.client, objectID)
	if err != nil {
		resp.Diagnostics.AddError("Unable to read created user assignment", generatedClientErrorDetail(err))
		return
	}

	state := flattenUserAssignment(ctx, *assignment, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *userAssignmentResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state userAssignmentModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if r.client == nil {
		resp.Diagnostics.AddError("Unconfigured NME Client", "The provider client was not configured before reading the user assignment.")
		return
	}

	objectID, ok := userAssignmentObjectIDFromState(state, &resp.Diagnostics)
	if !ok {
		return
	}

	assignment, err := getGeneratedRbacAssignmentByObjectID(ctx, r.client, objectID)
	if errors.Is(err, errNMEObjectNotFound) || isGeneratedNotFoundError(err) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Unable to read user assignment", generatedClientErrorDetail(err))
		return
	}

	newState := flattenUserAssignment(ctx, *assignment, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &newState)...)
}

func (r *userAssignmentResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan userAssignmentModel
	var state userAssignmentModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if r.client == nil {
		resp.Diagnostics.AddError("Unconfigured NME Client", "The provider client was not configured before updating the user assignment.")
		return
	}

	objectID, ok := userAssignmentObjectIDFromState(state, &resp.Diagnostics)
	if !ok {
		return
	}

	request := expandUserAssignmentUpdate(ctx, plan, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	updated, err := r.client.NmeRbacAssignmentSet(ctx, request, nmeapi.NmeRbacAssignmentSetParams{ObjectId: objectID})
	if err != nil {
		resp.Diagnostics.AddError("Unable to update user assignment", generatedClientErrorDetail(err))
		return
	}
	if err := waitGeneratedRbacAssignmentJob(ctx, r.client, updated); err != nil {
		resp.Diagnostics.AddError("Unable to wait for user assignment update", err.Error())
		return
	}

	assignment, err := getGeneratedRbacAssignmentByObjectID(ctx, r.client, objectID)
	if err != nil {
		resp.Diagnostics.AddError("Unable to read updated user assignment", generatedClientErrorDetail(err))
		return
	}

	newState := flattenUserAssignment(ctx, *assignment, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &newState)...)
}

func (r *userAssignmentResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state userAssignmentModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if r.client == nil {
		resp.Diagnostics.AddError("Unconfigured NME Client", "The provider client was not configured before deleting the user assignment.")
		return
	}

	objectID, ok := userAssignmentObjectIDFromState(state, &resp.Diagnostics)
	if !ok {
		return
	}

	reqBody := &nmeapi.RbacAssignmentUpdate{AvdWorkspaces: []nmeapi.RbacWorkspaceScopeUpdate{}}
	deleted, err := r.client.NmeRbacAssignmentSet(ctx, reqBody, nmeapi.NmeRbacAssignmentSetParams{ObjectId: objectID})
	if err != nil {
		if errors.Is(err, errNMEObjectNotFound) || isGeneratedNotFoundError(err) {
			return
		}
		resp.Diagnostics.AddError("Unable to delete user assignment", generatedClientErrorDetail(err))
		return
	}
	if err := waitGeneratedRbacAssignmentJob(ctx, r.client, deleted); err != nil {
		resp.Diagnostics.AddError("Unable to wait for user assignment deletion", err.Error())
	}
}

func (r *userAssignmentResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	parsedID, err := uuid.Parse(strings.TrimSpace(req.ID))
	if err != nil {
		resp.Diagnostics.AddError("Invalid user assignment import ID", err.Error())
		return
	}

	canonicalID := parsedID.String()
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), canonicalID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("object_id"), canonicalID)...)
}

func userAssignmentWorkspaceAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"workspace_id":  types.StringType,
		"host_pool_ids": types.ListType{ElemType: types.StringType},
	}
}

func userAssignmentObjectIDFromState(state userAssignmentModel, diags *diag.Diagnostics) (uuid.UUID, bool) {
	if !state.ObjectID.IsNull() && !state.ObjectID.IsUnknown() {
		return parseUserAssignmentObjectID(path.Root("object_id"), state.ObjectID, diags)
	}
	return parseUserAssignmentObjectID(path.Root("id"), state.ID, diags)
}

func parseUserAssignmentObjectID(attributePath path.Path, value types.String, diags *diag.Diagnostics) (uuid.UUID, bool) {
	if value.IsNull() || value.IsUnknown() {
		diags.AddAttributeError(attributePath, "Missing assignment object ID", "The assignment object ID must be known and non-null.")
		return uuid.Nil, false
	}

	parsedID, err := uuid.Parse(strings.TrimSpace(value.ValueString()))
	if err != nil {
		diags.AddAttributeError(attributePath, "Invalid assignment object ID", err.Error())
		return uuid.Nil, false
	}

	return parsedID, true
}

func expandUserAssignmentUpdate(ctx context.Context, model userAssignmentModel, diags *diag.Diagnostics) *nmeapi.RbacAssignmentUpdate {
	if model.AVDWorkspaces.IsNull() || model.AVDWorkspaces.IsUnknown() {
		diags.AddAttributeError(path.Root("avd_workspaces"), "Missing workspace assignments", "The avd_workspaces attribute must be known and non-null.")
		return &nmeapi.RbacAssignmentUpdate{}
	}

	var configured []userAssignmentWorkspaceModel
	diags.Append(model.AVDWorkspaces.ElementsAs(ctx, &configured, false)...)
	if diags.HasError() {
		return &nmeapi.RbacAssignmentUpdate{}
	}

	workspaces := make([]nmeapi.RbacWorkspaceScopeUpdate, 0, len(configured))
	for i, workspace := range configured {
		if workspace.WorkspaceID.IsNull() || workspace.WorkspaceID.IsUnknown() {
			diags.AddAttributeError(path.Root("avd_workspaces"), "Invalid workspace assignment", fmt.Sprintf("avd_workspaces[%d].workspace_id must be known and non-null.", i))
			continue
		}

		workspaceID := strings.TrimSpace(workspace.WorkspaceID.ValueString())
		if workspaceID == "" {
			diags.AddAttributeError(path.Root("avd_workspaces"), "Invalid workspace assignment", fmt.Sprintf("avd_workspaces[%d].workspace_id cannot be empty.", i))
			continue
		}

		workspaces = append(workspaces, nmeapi.RbacWorkspaceScopeUpdate{WorkspaceId: workspaceID})
	}

	return &nmeapi.RbacAssignmentUpdate{AvdWorkspaces: workspaces}
}

func flattenUserAssignment(ctx context.Context, assignment nmeapi.RbacAssignment, diags *diag.Diagnostics) userAssignmentModel {
	scopes := append([]nmeapi.RbacWorkspaceScope(nil), assignment.AvdWorkspaces...)
	sort.SliceStable(scopes, func(i, j int) bool {
		left := strings.ToLower(strings.TrimSpace(scopes[i].WorkspaceId))
		right := strings.ToLower(strings.TrimSpace(scopes[j].WorkspaceId))
		return left < right
	})

	workspaceModels := make([]userAssignmentWorkspaceModel, 0, len(scopes))
	for _, scope := range scopes {
		hostPoolIDs := types.ListNull(types.StringType)
		if values := stringArrayFromOptNil(scope.HostPoolIds); values != nil {
			converted, listDiags := types.ListValueFrom(ctx, types.StringType, values)
			diags.Append(listDiags...)
			hostPoolIDs = converted
		}

		workspaceModels = append(workspaceModels, userAssignmentWorkspaceModel{
			WorkspaceID: types.StringValue(strings.TrimSpace(scope.WorkspaceId)),
			HostPoolIDs: hostPoolIDs,
		})
	}

	workspacesValue, listDiags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: userAssignmentWorkspaceAttrTypes()}, workspaceModels)
	diags.Append(listDiags...)

	objectID := canonicalUserAssignmentObjectID(assignment.ObjectId)
	return userAssignmentModel{
		ID:            types.StringValue(objectID),
		ObjectID:      types.StringValue(objectID),
		ObjectType:    types.StringValue(string(assignment.ObjectType)),
		Role:          types.StringValue(strings.TrimSpace(assignment.Role)),
		AVDWorkspaces: workspacesValue,
	}
}

func canonicalUserAssignmentObjectID(value string) string {
	parsedID, err := uuid.Parse(strings.TrimSpace(value))
	if err != nil {
		return strings.TrimSpace(value)
	}
	return parsedID.String()
}
