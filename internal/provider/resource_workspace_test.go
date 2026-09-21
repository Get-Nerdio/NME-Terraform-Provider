package provider

import (
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	nmeapi "github.com/nerdio/terraform-provider-nme/internal/client/api"
)

func TestExpandWorkspaceCreateMapsTerraformModelToAPI(t *testing.T) {
	subscriptionID := "11111111-2222-3333-4444-555555555555"
	model := workspaceModel{
		ResourceGroupID: types.StringValue(azureResourceGroupID{SubscriptionID: subscriptionID, ResourceGroup: "rg-test"}.String()),
		Name:            types.StringValue("workspace-test"),
		Location:        types.StringValue("eastus2"),
		FriendlyName:    types.StringValue("Workspace Test"),
		Description:     types.StringValue("Workspace description"),
	}

	var diags diag.Diagnostics
	request := expandWorkspaceCreate(model, &diags)
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %#v", diags)
	}

	if got := request.ID.SubscriptionId.String(); got != subscriptionID {
		t.Fatalf("expected subscription_id %q, got %q", subscriptionID, got)
	}
	if request.ID.ResourceGroup != "rg-test" {
		t.Fatalf("expected resource_group to map to id.resourceGroup")
	}
	if request.ID.Name != "workspace-test" {
		t.Fatalf("expected name to map to id.name")
	}
	if request.Location != "eastus2" {
		t.Fatalf("expected location to map")
	}

	friendlyName, ok := request.FriendlyName.Get()
	if !ok || friendlyName != "Workspace Test" {
		t.Fatalf("expected friendly_name to map into WorkspaceCreate.friendlyName")
	}
	description, ok := request.Description.Get()
	if !ok || description != "Workspace description" {
		t.Fatalf("expected description to map into WorkspaceCreate.description")
	}
}

func TestExpandWorkspaceCreateInvalidResourceGroupID(t *testing.T) {
	model := workspaceModel{
		ResourceGroupID: types.StringValue("not-a-resource-group-id"),
		Name:            types.StringValue("workspace-test"),
		Location:        types.StringValue("eastus2"),
	}

	var diags diag.Diagnostics
	_ = expandWorkspaceCreate(model, &diags)

	if !diags.HasError() {
		t.Fatalf("expected diagnostics for invalid resource_group_id")
	}
}

func TestFlattenWorkspaceMapsAPIResponseToTerraformModel(t *testing.T) {
	subscriptionID := uuid.MustParse("aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee")
	workspace := nmeapi.ArmWorkspace{
		ID: nmeapi.WvdObjectId{
			SubscriptionId: subscriptionID,
			ResourceGroup:  "rg-app",
			Name:           "workspace-app",
		},
		Location:     "westeurope",
		FriendlyName: nmeapi.NewOptNilString("Workspace App"),
		Description:  nmeapi.NewOptNilString("Workspace description"),
	}

	state := flattenWorkspace(workspace)

	if state.ID.ValueString() != "/subscriptions/aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee/resourceGroups/rg-app/providers/Microsoft.DesktopVirtualization/workspaces/workspace-app" {
		t.Fatalf("unexpected flattened id: %q", state.ID.ValueString())
	}
	if state.ResourceGroupID.ValueString() != "/subscriptions/aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee/resourceGroups/rg-app" || state.Name.ValueString() != "workspace-app" {
		t.Fatalf("unexpected flattened identity fields")
	}
	if state.Location.ValueString() != "westeurope" {
		t.Fatalf("unexpected flattened location")
	}
	if state.FriendlyName.ValueString() != "Workspace App" {
		t.Fatalf("unexpected flattened friendly_name")
	}
	if state.Description.ValueString() != "Workspace description" {
		t.Fatalf("unexpected flattened description")
	}
}

func TestFlattenWorkspaceKeepsNullOptionalValues(t *testing.T) {
	workspace := nmeapi.ArmWorkspace{
		ID: nmeapi.WvdObjectId{
			SubscriptionId: uuid.MustParse("aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee"),
			ResourceGroup:  "rg-app",
			Name:           "workspace-app",
		},
		Location: "westeurope",
	}

	state := flattenWorkspace(workspace)
	if !state.FriendlyName.IsNull() {
		t.Fatalf("expected friendly_name to be null when API optional value is unset")
	}
	if !state.Description.IsNull() {
		t.Fatalf("expected description to be null when API optional value is unset")
	}
}

func TestWorkspaceIDRoundTrip(t *testing.T) {
	id := azureWorkspaceID{SubscriptionID: "11111111-2222-3333-4444-555555555555", ResourceGroup: "rg-import", Name: "ws-import"}.String()
	parsed, err := parseARMWorkspaceID(id)
	if err != nil {
		t.Fatalf("expected valid workspace import id: %v", err)
	}
	if parsed.SubscriptionID != "11111111-2222-3333-4444-555555555555" || parsed.ResourceGroup != "rg-import" || parsed.Name != "ws-import" {
		t.Fatalf("unexpected parsed import id: %#v", parsed)
	}
}

func TestParseWorkspaceIDRejectsInvalidValues(t *testing.T) {
	if _, err := parseARMWorkspaceID("a/b"); err == nil {
		t.Fatalf("expected parse error for incomplete workspace import id")
	}
	if _, err := parseARMWorkspaceID("/subscriptions/not-a-uuid/resourceGroups/rg/providers/Microsoft.DesktopVirtualization/workspaces/ws"); err == nil {
		t.Fatalf("expected parse error for invalid subscription id")
	}
}

func TestFindGeneratedWorkspaceByCompositeID(t *testing.T) {
	targetSub := "aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee"
	workspaces := []nmeapi.ArmWorkspace{
		{
			ID: nmeapi.WvdObjectId{
				SubscriptionId: uuid.MustParse(targetSub),
				ResourceGroup:  "rg-one",
				Name:           "workspace-one",
			},
			Location: "eastus",
		},
		{
			ID: nmeapi.WvdObjectId{
				SubscriptionId: uuid.MustParse("11111111-2222-3333-4444-555555555555"),
				ResourceGroup:  "rg-two",
				Name:           "workspace-two",
			},
			Location: "westeurope",
		},
	}

	workspace, err := findGeneratedWorkspaceByCompositeID(workspaces, targetSub, "RG-ONE", "WORKSPACE-ONE")
	if err != nil {
		t.Fatalf("expected workspace match: %v", err)
	}
	if workspace.ID.Name != "workspace-one" {
		t.Fatalf("unexpected workspace matched: %#v", workspace.ID)
	}
}

func TestFindGeneratedWorkspaceByCompositeIDNotFound(t *testing.T) {
	workspaces := []nmeapi.ArmWorkspace{}
	_, err := findGeneratedWorkspaceByCompositeID(workspaces, "aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee", "rg", "name")
	if !errors.Is(err, errNMEObjectNotFound) {
		t.Fatalf("expected errNMEObjectNotFound, got %v", err)
	}
}
