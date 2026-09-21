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

func TestScriptedActionGroupSchemaIDsAreComputedOnly(t *testing.T) {
	ctx := context.Background()
	r := NewScriptedActionGroupResource()
	var resp resource.SchemaResponse
	r.Schema(ctx, resource.SchemaRequest{}, &resp)

	idAttr, ok := resp.Schema.Attributes["id"].(schema.StringAttribute)
	if !ok {
		t.Fatalf("expected id to be StringAttribute")
	}
	if !idAttr.IsComputed() || idAttr.IsOptional() || idAttr.IsRequired() {
		t.Fatalf("expected top-level id to be computed only")
	}

	itemsAttr, ok := resp.Schema.Attributes["scripted_actions"].(schema.ListNestedAttribute)
	if !ok {
		t.Fatalf("expected scripted_actions to be ListNestedAttribute")
	}
	itemIDAttr, ok := itemsAttr.NestedObject.Attributes["id"].(schema.Int64Attribute)
	if !ok {
		t.Fatalf("expected item id to be Int64Attribute")
	}
	if !itemIDAttr.IsComputed() || itemIDAttr.IsOptional() || itemIDAttr.IsRequired() {
		t.Fatalf("expected item id to be computed only")
	}
	actionIDAttr, ok := itemsAttr.NestedObject.Attributes["scripted_action_id"].(schema.Int64Attribute)
	if !ok {
		t.Fatalf("expected scripted_action_id to be Int64Attribute")
	}
	if !actionIDAttr.IsRequired() || actionIDAttr.IsComputed() || actionIDAttr.IsOptional() {
		t.Fatalf("expected scripted_action_id to be required only")
	}
}

func TestValidateScriptedActionGroupConfig(t *testing.T) {
	tests := []struct {
		name        string
		model       scriptedActionGroupModel
		expectError bool
	}{
		{
			name: "one scripted action",
			model: scriptedActionGroupModel{
				Name:            types.StringValue("group-a"),
				ScriptedActions: scriptedActionGroupItemsList(t, []scriptedActionGroupItemModel{sampleScriptedActionGroupItem(t, 0, 101)}),
			},
		},
		{
			name: "empty scripted actions",
			model: scriptedActionGroupModel{
				Name:            types.StringValue("group-a"),
				ScriptedActions: scriptedActionGroupItemsList(t, []scriptedActionGroupItemModel{}),
			},
			expectError: true,
		},
		{
			name: "blank name",
			model: scriptedActionGroupModel{
				Name:            types.StringValue("  "),
				ScriptedActions: scriptedActionGroupItemsList(t, []scriptedActionGroupItemModel{sampleScriptedActionGroupItem(t, 0, 101)}),
			},
			expectError: true,
		},
		{
			name: "unknown scripted actions",
			model: scriptedActionGroupModel{
				Name:            types.StringValue("group-a"),
				ScriptedActions: types.ListUnknown(types.ObjectType{AttrTypes: scriptedActionGroupItemAttrTypes()}),
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var diags diag.Diagnostics
			validateScriptedActionGroupConfig(tt.model, &diags)
			if tt.expectError != diags.HasError() {
				t.Fatalf("expected error=%t, got diagnostics: %#v", tt.expectError, diags)
			}
		})
	}
}

func TestExpandScriptedActionsGroupCreateMapsNestedItems(t *testing.T) {
	ctx := context.Background()
	var diags diag.Diagnostics
	model := scriptedActionGroupModel{
		Name:            types.StringValue("group-a"),
		Description:     types.StringValue("description-a"),
		Tags:            testList(t, []string{"terraform"}),
		ScriptedActions: scriptedActionGroupItemsList(t, []scriptedActionGroupItemModel{sampleScriptedActionGroupItem(t, 0, 101)}),
	}

	request := expandScriptedActionsGroupCreate(ctx, model, &diags)
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %#v", diags)
	}

	if request.Name != "group-a" {
		t.Fatalf("unexpected name: %q", request.Name)
	}
	if len(request.ScriptedActions) != 1 {
		t.Fatalf("expected one scripted action item")
	}
	item := request.ScriptedActions[0]
	if item.ScriptedActionId != 101 {
		t.Fatalf("expected scripted action id 101, got %d", item.ScriptedActionId)
	}
	params, ok := item.DefaultParams.Get()
	if !ok {
		t.Fatalf("expected default params to be populated")
	}
	message, ok := params["Message"]
	if !ok {
		t.Fatalf("expected Message default param")
	}
	value, ok := message.Value.Get()
	if !ok || value != "hello" {
		t.Fatalf("expected Message.value to be hello")
	}
	array, ok := message.Array.Get()
	if !ok || len(array) != 2 || array[0] != "one" || array[1] != "two" {
		t.Fatalf("unexpected Message.array: %#v", array)
	}
}

func TestExpandScriptedActionsGroupUpdatePreservesReturnedItemID(t *testing.T) {
	ctx := context.Background()
	var diags diag.Diagnostics
	model := scriptedActionGroupModel{
		Name:            types.StringValue("group-b"),
		Description:     types.StringNull(),
		Tags:            types.ListNull(types.StringType),
		ScriptedActions: scriptedActionGroupItemsList(t, []scriptedActionGroupItemModel{sampleScriptedActionGroupItem(t, 55, 202)}),
	}

	request := expandScriptedActionsGroupUpdate(ctx, model, &diags)
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %#v", diags)
	}

	items, ok := request.ScriptedActions.Get()
	if !ok || len(items) != 1 {
		t.Fatalf("expected one update item")
	}
	id, ok := items[0].ID.Get()
	if !ok || id != 55 {
		t.Fatalf("expected returned group item id to be preserved")
	}
	if items[0].ScriptedActionId != 202 {
		t.Fatalf("expected scripted action id 202, got %d", items[0].ScriptedActionId)
	}
}

func TestFlattenScriptedActionsGroupMapsAPIResponseToTerraformModel(t *testing.T) {
	ctx := context.Background()
	var diags diag.Diagnostics
	group := nmeapi.ScriptedActionsGroup{
		ID:          7,
		Name:        "group-c",
		Description: "description-c",
		Tags:        []string{"one", "two"},
		ScriptedActions: []nmeapi.ScriptedActionsGroupItem{
			{
				ID:               8,
				ScriptedActionId: 303,
				DefaultParams: nmeapi.ScriptedActionsGroupItemDefaultParams{
					"Message": nmeapi.ScriptedActionParamValue{
						Value: nmeapi.NewOptNilString("flattened"),
						Array: nmeapi.NewOptNilStringArray([]string{"a", "b"}),
					},
				},
			},
		},
	}

	state := flattenScriptedActionsGroup(ctx, group, &diags)
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %#v", diags)
	}

	if state.ID.ValueString() != "7" || state.Name.ValueString() != "group-c" {
		t.Fatalf("unexpected identity: id=%q name=%q", state.ID.ValueString(), state.Name.ValueString())
	}
	var items []scriptedActionGroupItemModel
	if listDiags := state.ScriptedActions.ElementsAs(ctx, &items, false); listDiags.HasError() {
		t.Fatalf("unexpected item decode diagnostics: %#v", listDiags)
	}
	if len(items) != 1 || items[0].ID.ValueInt64() != 8 || items[0].ScriptedActionID.ValueInt64() != 303 {
		t.Fatalf("unexpected flattened item: %#v", items)
	}
	var params map[string]scriptedActionParamValueModel
	if mapDiags := items[0].DefaultParams.ElementsAs(ctx, &params, false); mapDiags.HasError() {
		t.Fatalf("unexpected params decode diagnostics: %#v", mapDiags)
	}
	message := params["Message"]
	if message.Value.ValueString() != "flattened" {
		t.Fatalf("unexpected message value: %q", message.Value.ValueString())
	}
	if got := listStrings(t, message.Array); len(got) != 2 || got[0] != "a" || got[1] != "b" {
		t.Fatalf("unexpected message array: %#v", got)
	}
}

func sampleScriptedActionGroupItem(t *testing.T, itemID int64, scriptedActionID int64) scriptedActionGroupItemModel {
	t.Helper()
	id := types.Int64Null()
	if itemID != 0 {
		id = types.Int64Value(itemID)
	}
	return scriptedActionGroupItemModel{
		ID:               id,
		ScriptedActionID: types.Int64Value(scriptedActionID),
		DefaultParams:    scriptedActionParamValueMap(t),
	}
}

func scriptedActionGroupItemsList(t *testing.T, items []scriptedActionGroupItemModel) types.List {
	t.Helper()
	value, diags := types.ListValueFrom(context.Background(), types.ObjectType{AttrTypes: scriptedActionGroupItemAttrTypes()}, items)
	if diags.HasError() {
		t.Fatalf("create scripted action group items diagnostics: %#v", diags)
	}
	return value
}

func scriptedActionParamValueMap(t *testing.T) types.Map {
	t.Helper()
	value, diags := types.MapValueFrom(context.Background(), types.ObjectType{AttrTypes: scriptedActionParamValueAttrTypes()}, map[string]scriptedActionParamValueModel{
		"Message": {
			Value: types.StringValue("hello"),
			Array: testList(t, []string{"one", "two"}),
		},
	})
	if diags.HasError() {
		t.Fatalf("create scripted action param value map diagnostics: %#v", diags)
	}
	return value
}
