package provider

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	nmeapi "github.com/nerdio/terraform-provider-nme/internal/client/api"
)

func TestScriptedActionProfileSchemaIDsAreComputedOnly(t *testing.T) {
	ctx := context.Background()
	r := NewScriptedActionProfileResource()
	var resp resource.SchemaResponse
	r.Schema(ctx, resource.SchemaRequest{}, &resp)

	idAttr, ok := resp.Schema.Attributes["id"].(schema.StringAttribute)
	if !ok {
		t.Fatalf("expected id to be StringAttribute")
	}
	if !idAttr.IsComputed() || idAttr.IsOptional() || idAttr.IsRequired() {
		t.Fatalf("expected top-level id to be computed only")
	}

	configsAttr, ok := resp.Schema.Attributes["configurations"].(schema.SingleNestedAttribute)
	if !ok {
		t.Fatalf("expected configurations to be SingleNestedAttribute")
	}
	triggerAttr, ok := configsAttr.Attributes["on_start"].(schema.SingleNestedAttribute)
	if !ok {
		t.Fatalf("expected on_start to be SingleNestedAttribute")
	}
	configIDAttr, ok := triggerAttr.Attributes["id"].(schema.Int64Attribute)
	if !ok {
		t.Fatalf("expected trigger id to be Int64Attribute")
	}
	if !configIDAttr.IsComputed() || configIDAttr.IsOptional() || configIDAttr.IsRequired() {
		t.Fatalf("expected trigger id to be computed only")
	}

	optionsAttr, ok := triggerAttr.Attributes["scripted_actions"].(schema.ListNestedAttribute)
	if !ok {
		t.Fatalf("expected scripted_actions to be ListNestedAttribute")
	}
	optionIDAttr, ok := optionsAttr.NestedObject.Attributes["id"].(schema.Int64Attribute)
	if !ok {
		t.Fatalf("expected scripted action option id to be Int64Attribute")
	}
	if !optionIDAttr.IsRequired() || optionIDAttr.IsComputed() || optionIDAttr.IsOptional() {
		t.Fatalf("expected referenced scripted action option id to be required only")
	}
}

func TestValidateScriptedActionProfileConfig(t *testing.T) {
	tests := []struct {
		name        string
		model       scriptedActionProfileModel
		expectError bool
	}{
		{
			name: "valid disabled empty triggers",
			model: scriptedActionProfileModel{
				Name:           types.StringValue("profile-a"),
				Configurations: scriptedActionProfileConfigurationsObject(t, false, []scriptedActionProfileOptionModel{}),
			},
		},
		{
			name: "enabled trigger with action",
			model: scriptedActionProfileModel{
				Name:           types.StringValue("profile-a"),
				Configurations: scriptedActionProfileConfigurationsObject(t, true, []scriptedActionProfileOptionModel{sampleScriptedActionProfileOptionWithParams(t, nmeapi.ScriptedActionOptionTypeAction, 101)}),
			},
		},
		{
			name: "enabled trigger with group",
			model: scriptedActionProfileModel{
				Name:           types.StringValue("profile-a"),
				Configurations: scriptedActionProfileConfigurationsObject(t, true, []scriptedActionProfileOptionModel{sampleScriptedActionProfileOptionWithGroupParams(t, nmeapi.ScriptedActionOptionTypeGroup, 202)}),
			},
		},
		{
			name: "blank name",
			model: scriptedActionProfileModel{
				Name:           types.StringValue("  "),
				Configurations: scriptedActionProfileConfigurationsObject(t, false, []scriptedActionProfileOptionModel{}),
			},
			expectError: true,
		},
		{
			name: "enabled empty trigger",
			model: scriptedActionProfileModel{
				Name:           types.StringValue("profile-a"),
				Configurations: scriptedActionProfileConfigurationsObject(t, true, []scriptedActionProfileOptionModel{}),
			},
			expectError: true,
		},
		{
			name: "action option rejects group params",
			model: scriptedActionProfileModel{
				Name:           types.StringValue("profile-a"),
				Configurations: scriptedActionProfileConfigurationsObject(t, true, []scriptedActionProfileOptionModel{sampleScriptedActionProfileOptionWithGroupParams(t, nmeapi.ScriptedActionOptionTypeAction, 101)}),
			},
			expectError: true,
		},
		{
			name: "group option rejects params",
			model: scriptedActionProfileModel{
				Name:           types.StringValue("profile-a"),
				Configurations: scriptedActionProfileConfigurationsObject(t, true, []scriptedActionProfileOptionModel{sampleScriptedActionProfileOptionWithParams(t, nmeapi.ScriptedActionOptionTypeGroup, 202)}),
			},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var diags diag.Diagnostics
			validateScriptedActionProfileConfig(context.Background(), tt.model, &diags)
			if tt.expectError != diags.HasError() {
				t.Fatalf("expected error=%t, got diagnostics: %#v", tt.expectError, diags)
			}
		})
	}
}

func TestExpandScriptedActionProfileCreateMapsReferencedIDs(t *testing.T) {
	ctx := context.Background()
	var diags diag.Diagnostics
	model := scriptedActionProfileModel{
		Name:           types.StringValue("profile-a"),
		Description:    types.StringValue("description-a"),
		Configurations: scriptedActionProfileConfigurationsObject(t, true, []scriptedActionProfileOptionModel{sampleScriptedActionProfileOption(t, nmeapi.ScriptedActionOptionTypeAction, 101)}),
	}

	request := expandScriptedActionProfileCreate(ctx, model, &diags)
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %#v", diags)
	}

	if request.Name != "profile-a" {
		t.Fatalf("unexpected name: %q", request.Name)
	}
	if request.Configurations.OnStart.Enabled != true {
		t.Fatalf("expected on_start enabled")
	}
	if len(request.Configurations.OnStart.ScriptedActions) != 1 {
		t.Fatalf("expected one scripted action option")
	}
	option := request.Configurations.OnStart.ScriptedActions[0]
	if option.ID != 101 || option.Type != nmeapi.ScriptedActionOptionTypeAction {
		t.Fatalf("unexpected referenced option: %#v", option)
	}
	message, ok := option.Params["Message"]
	if !ok {
		t.Fatalf("expected Message param")
	}
	value, ok := message.Value.Get()
	if !ok || value != "hello" {
		t.Fatalf("expected Message value to be hello")
	}
}

func TestExpandScriptedActionProfileUpdateSendsExistingReferencedIDs(t *testing.T) {
	ctx := context.Background()
	var diags diag.Diagnostics
	model := scriptedActionProfileModel{
		Name:           types.StringValue("profile-b"),
		Description:    types.StringNull(),
		Configurations: scriptedActionProfileConfigurationsObject(t, true, []scriptedActionProfileOptionModel{sampleScriptedActionProfileOption(t, nmeapi.ScriptedActionOptionTypeGroup, 202)}),
	}

	request := expandScriptedActionProfileUpdate(ctx, model, &diags)
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %#v", diags)
	}

	configs, ok := request.Configurations.Get()
	if !ok {
		t.Fatalf("expected configurations to be populated")
	}
	onStart, ok := configs.OnStart.Get()
	if !ok {
		t.Fatalf("expected on_start update to be populated")
	}
	options, ok := onStart.ScriptedActions.Get()
	if !ok || len(options) != 1 {
		t.Fatalf("expected one scripted action option")
	}
	if options[0].ID != 202 || options[0].Type != nmeapi.ScriptedActionOptionTypeGroup {
		t.Fatalf("expected referenced group id/type to be sent, got %#v", options[0])
	}
	params, ok := options[0].GroupParams["GroupItem"]
	if !ok {
		t.Fatalf("expected GroupItem group params")
	}
	message, ok := params["Message"]
	if !ok {
		t.Fatalf("expected Message group param")
	}
	value, ok := message.Value.Get()
	if !ok || value != "hello" {
		t.Fatalf("expected group param Message value to be hello")
	}
}

func TestFlattenScriptedActionProfileMapsAPIResponseToTerraformModel(t *testing.T) {
	ctx := context.Background()
	var diags diag.Diagnostics
	profile := nmeapi.HostPoolScriptedActionProfile{
		ID:          7,
		Name:        "profile-c",
		Description: nmeapi.NewOptNilString("description-c"),
		Configurations: nmeapi.HostPoolScriptedActionProfileConfigurations{
			OnVmCreate:   sampleAPIProfileConfig(11, false, nil),
			OnHostCreate: sampleAPIProfileConfig(12, false, nil),
			OnStart:      sampleAPIProfileConfig(13, true, []nmeapi.ScriptedActionOption{{Type: nmeapi.ScriptedActionOptionTypeAction, ID: 303}}),
			OnStop:       sampleAPIProfileConfig(14, false, nil),
			OnRemove:     sampleAPIProfileConfig(15, false, nil),
		},
	}

	state := flattenScriptedActionProfile(ctx, profile, &diags)
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %#v", diags)
	}
	if state.ID.ValueString() != "7" || state.Name.ValueString() != "profile-c" {
		t.Fatalf("unexpected identity: id=%q name=%q", state.ID.ValueString(), state.Name.ValueString())
	}

	var configs scriptedActionProfileConfigurationsModel
	if objectDiags := state.Configurations.As(ctx, &configs, basetypes.ObjectAsOptions{}); objectDiags.HasError() {
		t.Fatalf("unexpected configurations decode diagnostics: %#v", objectDiags)
	}
	var onStart scriptedActionProfileConfigurationModel
	if objectDiags := configs.OnStart.As(ctx, &onStart, basetypes.ObjectAsOptions{}); objectDiags.HasError() {
		t.Fatalf("unexpected on_start decode diagnostics: %#v", objectDiags)
	}
	if onStart.ID.ValueInt64() != 13 || !onStart.Enabled.ValueBool() {
		t.Fatalf("unexpected on_start config: %#v", onStart)
	}
	var options []scriptedActionProfileOptionModel
	if listDiags := onStart.ScriptedActions.ElementsAs(ctx, &options, false); listDiags.HasError() {
		t.Fatalf("unexpected options decode diagnostics: %#v", listDiags)
	}
	if len(options) != 1 || options[0].ID.ValueInt64() != 303 || options[0].Type.ValueString() != string(nmeapi.ScriptedActionOptionTypeAction) {
		t.Fatalf("unexpected flattened option: %#v", options)
	}
}

func sampleAPIProfileConfig(id int32, enabled bool, options []nmeapi.ScriptedActionOption) nmeapi.HostPoolScriptedActionProfileConfiguration {
	return nmeapi.HostPoolScriptedActionProfileConfiguration{
		ID:              id,
		Enabled:         enabled,
		ScriptedActions: options,
	}
}

func sampleScriptedActionProfileOption(t *testing.T, optionType nmeapi.ScriptedActionOptionType, id int64) scriptedActionProfileOptionModel {
	t.Helper()
	return scriptedActionProfileOptionModel{
		Type:        types.StringValue(string(optionType)),
		ID:          types.Int64Value(id),
		Params:      scriptedActionParamValueMap(t),
		GroupParams: scriptedActionProfileGroupParamsMap(t),
	}
}

func sampleScriptedActionProfileOptionWithParams(t *testing.T, optionType nmeapi.ScriptedActionOptionType, id int64) scriptedActionProfileOptionModel {
	t.Helper()
	return scriptedActionProfileOptionModel{
		Type:        types.StringValue(string(optionType)),
		ID:          types.Int64Value(id),
		Params:      scriptedActionParamValueMap(t),
		GroupParams: types.MapNull(scriptedActionProfileGroupParamsElemType()),
	}
}

func sampleScriptedActionProfileOptionWithGroupParams(t *testing.T, optionType nmeapi.ScriptedActionOptionType, id int64) scriptedActionProfileOptionModel {
	t.Helper()
	return scriptedActionProfileOptionModel{
		Type:        types.StringValue(string(optionType)),
		ID:          types.Int64Value(id),
		Params:      types.MapNull(types.ObjectType{AttrTypes: scriptedActionParamValueAttrTypes()}),
		GroupParams: scriptedActionProfileGroupParamsMap(t),
	}
}

func scriptedActionProfileConfigurationsObject(t *testing.T, onStartEnabled bool, onStartOptions []scriptedActionProfileOptionModel) types.Object {
	t.Helper()
	return testObjectValue(t, scriptedActionProfileConfigurationsAttrTypes(), scriptedActionProfileConfigurationsModel{
		OnVMCreate:   scriptedActionProfileConfigurationObject(t, false, []scriptedActionProfileOptionModel{}),
		OnHostCreate: scriptedActionProfileConfigurationObject(t, false, []scriptedActionProfileOptionModel{}),
		OnStart:      scriptedActionProfileConfigurationObject(t, onStartEnabled, onStartOptions),
		OnStop:       scriptedActionProfileConfigurationObject(t, false, []scriptedActionProfileOptionModel{}),
		OnRemove:     scriptedActionProfileConfigurationObject(t, false, []scriptedActionProfileOptionModel{}),
	})
}

func scriptedActionProfileConfigurationObject(t *testing.T, enabled bool, options []scriptedActionProfileOptionModel) types.Object {
	t.Helper()
	return testObjectValue(t, scriptedActionProfileConfigurationAttrTypes(), scriptedActionProfileConfigurationModel{
		ID:                types.Int64Null(),
		Enabled:           types.BoolValue(enabled),
		ScriptedActions:   scriptedActionProfileOptionsList(t, options),
		ActiveDirectoryID: types.Int64Null(),
	})
}

func scriptedActionProfileOptionsList(t *testing.T, options []scriptedActionProfileOptionModel) types.List {
	t.Helper()
	value, diags := types.ListValueFrom(context.Background(), types.ObjectType{AttrTypes: scriptedActionProfileOptionAttrTypes()}, options)
	if diags.HasError() {
		t.Fatalf("create scripted action profile options diagnostics: %#v", diags)
	}
	return value
}

func scriptedActionProfileGroupParamsMap(t *testing.T) types.Map {
	t.Helper()
	value, diags := types.MapValueFrom(context.Background(), scriptedActionProfileGroupParamsElemType(), map[string]types.Map{
		"GroupItem": scriptedActionParamValueMap(t),
	})
	if diags.HasError() {
		t.Fatalf("create scripted action profile group params diagnostics: %#v", diags)
	}
	return value
}
