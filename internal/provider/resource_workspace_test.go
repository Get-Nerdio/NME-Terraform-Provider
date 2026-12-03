package provider

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"testing"

	"github.com/google/uuid"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	nmeapi "github.com/nerdio/terraform-provider-nme/internal/client/api"
)

func TestWorkspaceDeploymentScopeLifecycle(t *testing.T) {
	ctx := context.Background()
	for _, scope := range []types.String{types.StringValue("Geographical"), types.StringValue("Regional")} {
		t.Run(scope.String(), func(t *testing.T) {
			workspace := nmeapi.ArmWorkspace{
				ID: nmeapi.WvdObjectId{
					SubscriptionId: uuid.MustParse("11111111-2222-3333-4444-555555555555"),
					ResourceGroup:  "rg", Name: "workspace",
				},
				Location: "eastus2",
			}
			created := false
			client := newTestGeneratedClient(t, func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				var response any = []nmeapi.ArmWorkspace{workspace}
				if r.Method == http.MethodPost {
					created = true
					var input nmeapi.WorkspaceCreate
					if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
						t.Error(err)
					}
					if input.DeploymentScope != nmeapi.WorkspaceDeploymentScope(scope.ValueString()) {
						t.Errorf("unexpected deployment scope %q", input.DeploymentScope)
					}
					response = &nmeapi.ResponseWithJobAndArmWorkspace{
						Job:     nmeapi.JobShortInfo{ID: 1, Status: nmeapi.JobStatusEnumCompleted},
						Payload: nmeapi.NewOptNilArmWorkspace(workspace),
					}
				}
				if err := json.NewEncoder(w).Encode(response); err != nil {
					t.Error(err)
				}
			})
			r := &workspaceResource{client: client}
			var schemaResp resource.SchemaResponse
			r.Schema(ctx, resource.SchemaRequest{}, &schemaResp)
			model := flattenWorkspace(workspace)
			model.DeploymentScope = scope
			state := tfsdk.State{Schema: schemaResp.Schema}
			if diags := state.Set(ctx, &model); diags.HasError() {
				t.Fatal(diags)
			}
			var diags diag.Diagnostics
			input := expandWorkspaceCreate(model, &diags)
			if diags.HasError() || input.Validate() != nil {
				t.Fatalf("invalid create payload: %v, %v", diags, input.Validate())
			}
			resp := resource.CreateResponse{State: tfsdk.State{Schema: schemaResp.Schema}}
			r.Create(ctx, resource.CreateRequest{Plan: tfsdk.Plan{Schema: schemaResp.Schema, Raw: state.Raw}}, &resp)
			if resp.Diagnostics.HasError() || !created {
				t.Fatalf("create failed: %v", resp.Diagnostics)
			}
			state = resp.State
			readResp := resource.ReadResponse{State: state}
			r.Read(ctx, resource.ReadRequest{State: state}, &readResp)
			if readResp.Diagnostics.HasError() {
				t.Fatal(readResp.Diagnostics)
			}
			var got workspaceModel
			if diags := readResp.State.Get(ctx, &got); diags.HasError() {
				t.Fatal(diags)
			}
			if !got.DeploymentScope.Equal(scope) {
				t.Fatalf("refresh changed scope from %s to %s", scope, got.DeploymentScope)
			}

			d := &workspaceDataSource{client: client}
			var dsSchema datasource.SchemaResponse
			d.Schema(ctx, datasource.SchemaRequest{}, &dsSchema)
			config := tfsdk.Config{Schema: dsSchema.Schema}
			dsState := tfsdk.State{Schema: dsSchema.Schema}
			if diags := dsState.Set(ctx, &workspaceDataSourceModel{
				ResourceGroupID: model.ResourceGroupID, Name: model.Name,
			}); diags.HasError() {
				t.Fatal(diags)
			}
			config.Raw = dsState.Raw
			dsResp := datasource.ReadResponse{State: tfsdk.State{Schema: dsSchema.Schema}}
			d.Read(ctx, datasource.ReadRequest{Config: config}, &dsResp)
			if dsResp.Diagnostics.HasError() {
				t.Fatal(dsResp.Diagnostics)
			}
		})
	}
}

func TestWorkspaceDeploymentScopeRequiredAndImport(t *testing.T) {
	ctx := context.Background()
	r := &workspaceResource{}
	var schemaResp resource.SchemaResponse
	r.Schema(ctx, resource.SchemaRequest{}, &schemaResp)
	scopeAttr := schemaResp.Schema.Attributes["deployment_scope"].(schema.StringAttribute)
	if !scopeAttr.IsRequired() {
		t.Fatal("deployment scope must be required")
	}
	if !stringPlanRequiresReplace(ctx, scopeAttr.PlanModifiers, "Geographical", "Regional") {
		t.Fatal("changing deployment scope must require replacement")
	}
	model := workspaceModel{DeploymentScope: types.StringNull()}
	state := tfsdk.State{Schema: schemaResp.Schema}
	if diags := state.Set(ctx, &model); diags.HasError() {
		t.Fatal(diags)
	}
	importResp := resource.ImportStateResponse{State: state}
	r.ImportState(ctx, resource.ImportStateRequest{ID: "/subscriptions/11111111-2222-3333-4444-555555555555/resourceGroups/rg/providers/Microsoft.DesktopVirtualization/workspaces/workspace"}, &importResp)
	if importResp.Diagnostics.HasError() {
		t.Fatal(importResp.Diagnostics)
	}
	var imported workspaceModel
	if diags := importResp.State.Get(ctx, &imported); diags.HasError() {
		t.Fatal(diags)
	}
	if !imported.DeploymentScope.IsNull() {
		t.Fatal("import must not invent a deployment scope")
	}
}

func TestExpandWorkspaceCreateMapsTerraformModelToAPI(t *testing.T) {
	subscriptionID := "11111111-2222-3333-4444-555555555555"
	model := workspaceModel{
		ResourceGroupID: types.StringValue(azureResourceGroupID{SubscriptionID: subscriptionID, ResourceGroup: "rg-test"}.String()),
		Name:            types.StringValue("workspace-test"),
		Location:        types.StringValue("eastus2"),
		FriendlyName:    types.StringValue("Workspace Test"),
		Description:     types.StringValue("Workspace description"),
		DeploymentScope: types.StringValue("Geographical"),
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
