package provider

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	nmeapi "github.com/nerdio/terraform-provider-nme/internal/client/api"
)

func TestUserAssignmentSchemaObjectIDRequiresReplace(t *testing.T) {
	ctx := context.Background()

	r := NewUserAssignmentResource()
	var resp resource.SchemaResponse
	r.Schema(ctx, resource.SchemaRequest{}, &resp)

	attr, ok := resp.Schema.Attributes["object_id"]
	if !ok {
		t.Fatalf("expected object_id attribute to be present")
	}
	objectIDAttr, ok := attr.(schema.StringAttribute)
	if !ok {
		t.Fatalf("expected object_id to be StringAttribute, got %T", attr)
	}
	if !stringPlanRequiresReplace(ctx, objectIDAttr.PlanModifiers, "11111111-2222-3333-4444-555555555555", "aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee") {
		t.Fatalf("expected object_id to require replacement when changed")
	}

	workspacesAttr, ok := resp.Schema.Attributes["avd_workspaces"].(schema.ListNestedAttribute)
	if !ok {
		t.Fatalf("expected avd_workspaces to be ListNestedAttribute")
	}
	if !workspacesAttr.IsRequired() {
		t.Fatalf("expected avd_workspaces to be required")
	}

	workspaceIDAttr, ok := workspacesAttr.NestedObject.Attributes["workspace_id"].(schema.StringAttribute)
	if !ok || !workspaceIDAttr.IsRequired() {
		t.Fatalf("expected avd_workspaces.workspace_id to be a required string attribute")
	}

	hostPoolIDsAttr, ok := workspacesAttr.NestedObject.Attributes["host_pool_ids"].(schema.ListAttribute)
	if !ok || !hostPoolIDsAttr.IsComputed() {
		t.Fatalf("expected avd_workspaces.host_pool_ids to be a computed list attribute")
	}
}

func TestExpandUserAssignmentUpdateMapsWorkspacesToAPI(t *testing.T) {
	ctx := context.Background()

	workspaceValues, workspaceDiags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: userAssignmentWorkspaceAttrTypes()}, []userAssignmentWorkspaceModel{
		{
			WorkspaceID: types.StringValue(" /subscriptions/11111111-2222-3333-4444-555555555555/resourceGroups/rg-avd/providers/Microsoft.DesktopVirtualization/workspaces/workspace-one "),
			HostPoolIDs: types.ListNull(types.StringType),
		},
		{
			WorkspaceID: types.StringValue("/subscriptions/11111111-2222-3333-4444-555555555555/resourceGroups/rg-avd/providers/Microsoft.DesktopVirtualization/workspaces/workspace-two"),
			HostPoolIDs: types.ListNull(types.StringType),
		},
	})
	if workspaceDiags.HasError() {
		t.Fatalf("unexpected workspace list diagnostics: %#v", workspaceDiags)
	}

	model := userAssignmentModel{
		ObjectID:      types.StringValue("11111111-2222-3333-4444-555555555555"),
		AVDWorkspaces: workspaceValues,
	}

	var diags diag.Diagnostics
	request := expandUserAssignmentUpdate(ctx, model, &diags)
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %#v", diags)
	}
	if len(request.AvdWorkspaces) != 2 {
		t.Fatalf("expected two workspaces in API request, got %d", len(request.AvdWorkspaces))
	}
	if request.AvdWorkspaces[0].WorkspaceId != "/subscriptions/11111111-2222-3333-4444-555555555555/resourceGroups/rg-avd/providers/Microsoft.DesktopVirtualization/workspaces/workspace-one" {
		t.Fatalf("expected first workspace_id to be trimmed")
	}
	if request.AvdWorkspaces[1].WorkspaceId != "/subscriptions/11111111-2222-3333-4444-555555555555/resourceGroups/rg-avd/providers/Microsoft.DesktopVirtualization/workspaces/workspace-two" {
		t.Fatalf("expected second workspace_id to map")
	}
}

func TestExpandUserAssignmentUpdateRejectsEmptyWorkspaceID(t *testing.T) {
	ctx := context.Background()

	workspaceValues, workspaceDiags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: userAssignmentWorkspaceAttrTypes()}, []userAssignmentWorkspaceModel{
		{
			WorkspaceID: types.StringValue("   "),
			HostPoolIDs: types.ListNull(types.StringType),
		},
	})
	if workspaceDiags.HasError() {
		t.Fatalf("unexpected workspace list diagnostics: %#v", workspaceDiags)
	}

	model := userAssignmentModel{AVDWorkspaces: workspaceValues}
	var diags diag.Diagnostics
	_ = expandUserAssignmentUpdate(ctx, model, &diags)
	if !diags.HasError() {
		t.Fatalf("expected diagnostics for empty workspace_id")
	}
}

func TestFlattenUserAssignmentMapsAPIResponseToTerraformModel(t *testing.T) {
	ctx := context.Background()
	assignment := nmeapi.RbacAssignment{
		ObjectId:   "AAAAAAAA-BBBB-CCCC-DDDD-EEEEEEEEEEEE",
		ObjectType: nmeapi.RbacAssignmentAdObjectTypeGroup,
		Role:       "DesktopAdmin",
		AvdWorkspaces: []nmeapi.RbacWorkspaceScope{
			{
				WorkspaceId: "/subscriptions/11111111-2222-3333-4444-555555555555/resourceGroups/rg-avd/providers/Microsoft.DesktopVirtualization/workspaces/workspace-b",
				HostPoolIds: nmeapi.NewOptNilStringArray([]string{"hp-b", "hp-c"}),
			},
			{
				WorkspaceId: "/subscriptions/11111111-2222-3333-4444-555555555555/resourceGroups/rg-avd/providers/Microsoft.DesktopVirtualization/workspaces/workspace-a",
			},
		},
	}

	var diags diag.Diagnostics
	state := flattenUserAssignment(ctx, assignment, &diags)
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %#v", diags)
	}
	if state.ID.ValueString() != "aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee" {
		t.Fatalf("expected canonical lowercase id, got %q", state.ID.ValueString())
	}
	if state.ObjectID.ValueString() != "aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee" {
		t.Fatalf("expected canonical lowercase object_id, got %q", state.ObjectID.ValueString())
	}
	if state.ObjectType.ValueString() != "Group" || state.Role.ValueString() != "DesktopAdmin" {
		t.Fatalf("expected object_type and role to map")
	}

	var workspaces []userAssignmentWorkspaceModel
	diags = diag.Diagnostics{}
	diags.Append(state.AVDWorkspaces.ElementsAs(ctx, &workspaces, false)...)
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics reading avd_workspaces: %#v", diags)
	}
	if len(workspaces) != 2 {
		t.Fatalf("expected two flattened workspaces, got %d", len(workspaces))
	}
	if workspaces[0].WorkspaceID.ValueString() != "/subscriptions/11111111-2222-3333-4444-555555555555/resourceGroups/rg-avd/providers/Microsoft.DesktopVirtualization/workspaces/workspace-a" {
		t.Fatalf("expected flatten to sort by workspace_id")
	}
	if !workspaces[0].HostPoolIDs.IsNull() {
		t.Fatalf("expected first host_pool_ids to be null when API omits host pools")
	}
	if workspaces[1].HostPoolIDs.IsNull() {
		t.Fatalf("expected second host_pool_ids to be populated")
	}
}

func TestCanonicalUserAssignmentObjectIDFallsBackToTrimmedInput(t *testing.T) {
	value := canonicalUserAssignmentObjectID(" not-a-uuid ")
	if value != "not-a-uuid" {
		t.Fatalf("expected fallback value to be trimmed input, got %q", value)
	}
}
