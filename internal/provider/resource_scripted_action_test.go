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

func TestScriptedActionSchemaIDComputedOnly(t *testing.T) {
	ctx := context.Background()
	r := NewScriptedActionResource()
	var resp resource.SchemaResponse
	r.Schema(ctx, resource.SchemaRequest{}, &resp)

	idAttr, ok := resp.Schema.Attributes["id"].(schema.StringAttribute)
	if !ok {
		t.Fatalf("expected id to be StringAttribute")
	}
	if !idAttr.IsComputed() || idAttr.IsOptional() || idAttr.IsRequired() {
		t.Fatalf("expected id to be computed only")
	}
}

func TestValidateScriptedActionConfig(t *testing.T) {
	tests := []struct {
		name        string
		model       scriptedActionModel
		expectError bool
	}{
		{
			name: "valid azure runbook individual timeout",
			model: testScriptedActionValidationModel(
				types.StringValue(string(nmeapi.ScriptExecutionModeIndividual)),
				types.StringValue(string(nmeapi.ExecutionEnvironmentEnumAzureAutomation)),
				types.Int64Value(30),
			),
		},
		{
			name: "azure runbook individual with restart",
			model: testScriptedActionValidationModel(
				types.StringValue(string(nmeapi.ScriptExecutionModeIndividualWithRestart)),
				types.StringValue(string(nmeapi.ExecutionEnvironmentEnumAzureAutomation)),
				types.Int64Null(),
			),
			expectError: true,
		},
		{
			name: "timeout for custom script",
			model: testScriptedActionValidationModel(
				types.StringValue(string(nmeapi.ScriptExecutionModeIndividual)),
				types.StringValue(string(nmeapi.ExecutionEnvironmentEnumCustomScript)),
				types.Int64Value(30),
			),
			expectError: true,
		},
		{
			name: "timeout for combined runbook",
			model: testScriptedActionValidationModel(
				types.StringValue(string(nmeapi.ScriptExecutionModeCombined)),
				types.StringValue(string(nmeapi.ExecutionEnvironmentEnumAzureAutomation)),
				types.Int64Value(30),
			),
			expectError: true,
		},
		{
			name: "timeout at minimum",
			model: testScriptedActionValidationModel(
				types.StringValue(string(nmeapi.ScriptExecutionModeIndividual)),
				types.StringValue(string(nmeapi.ExecutionEnvironmentEnumAzureAutomation)),
				types.Int64Value(10),
			),
		},
		{
			name: "timeout at maximum",
			model: testScriptedActionValidationModel(
				types.StringValue(string(nmeapi.ScriptExecutionModeIndividual)),
				types.StringValue(string(nmeapi.ExecutionEnvironmentEnumAzureAutomation)),
				types.Int64Value(180),
			),
		},
		{
			name: "timeout below minimum",
			model: testScriptedActionValidationModel(
				types.StringValue(string(nmeapi.ScriptExecutionModeIndividual)),
				types.StringValue(string(nmeapi.ExecutionEnvironmentEnumAzureAutomation)),
				types.Int64Value(9),
			),
			expectError: true,
		},
		{
			name: "timeout above maximum",
			model: testScriptedActionValidationModel(
				types.StringValue(string(nmeapi.ScriptExecutionModeIndividual)),
				types.StringValue(string(nmeapi.ExecutionEnvironmentEnumAzureAutomation)),
				types.Int64Value(181),
			),
			expectError: true,
		},
		{
			name: "unknown timeout",
			model: testScriptedActionValidationModel(
				types.StringValue(string(nmeapi.ScriptExecutionModeIndividual)),
				types.StringValue(string(nmeapi.ExecutionEnvironmentEnumAzureAutomation)),
				types.Int64Unknown(),
			),
		},
		{
			name: "blank name",
			model: scriptedActionModel{
				Name:                 types.StringValue("  "),
				Script:               types.StringValue("Write-Output 'hello'"),
				ExecutionMode:        types.StringValue(string(nmeapi.ScriptExecutionModeCombined)),
				ExecutionEnvironment: types.StringValue(string(nmeapi.ExecutionEnvironmentEnumCustomScript)),
				ExecutionTimeout:     types.Int64Null(),
			},
			expectError: true,
		},
		{
			name: "blank script",
			model: scriptedActionModel{
				Name:                 types.StringValue("action-a"),
				Script:               types.StringValue("  "),
				ExecutionMode:        types.StringValue(string(nmeapi.ScriptExecutionModeCombined)),
				ExecutionEnvironment: types.StringValue(string(nmeapi.ExecutionEnvironmentEnumCustomScript)),
				ExecutionTimeout:     types.Int64Null(),
			},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var diags diag.Diagnostics
			validateScriptedActionConfig(tt.model, &diags)
			if tt.expectError != diags.HasError() {
				t.Fatalf("expected error=%t, got diagnostics: %#v", tt.expectError, diags)
			}
		})
	}
}

func TestExpandScriptedActionCreateMapsTerraformModelToAPI(t *testing.T) {
	ctx := context.Background()
	var diags diag.Diagnostics
	model := scriptedActionModel{
		Name:                 types.StringValue("action-a"),
		Description:          types.StringValue("description-a"),
		Script:               types.StringValue("Write-Output 'hello'"),
		ExecutionMode:        types.StringValue(string(nmeapi.ScriptExecutionModeCombined)),
		ExecutionEnvironment: types.StringValue(string(nmeapi.ExecutionEnvironmentEnumCustomScript)),
		ExecutionTimeout:     types.Int64Value(30),
		Tags:                 testList(t, []string{"terraform", "script"}),
	}

	request := expandScriptedActionCreate(ctx, model, &diags)
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %#v", diags)
	}

	if request.Name != "action-a" || request.Script != "Write-Output 'hello'" {
		t.Fatalf("unexpected scalar mapping: %#v", request)
	}
	if request.ExecutionMode != nmeapi.ScriptExecutionModeCombined {
		t.Fatalf("unexpected execution mode: %q", request.ExecutionMode)
	}
	if request.ExecutionEnvironment != nmeapi.ExecutionEnvironmentEnumCustomScript {
		t.Fatalf("unexpected execution environment: %q", request.ExecutionEnvironment)
	}
	timeout, ok := request.ExecutionTimeout.Get()
	if !ok || timeout != 30 {
		t.Fatalf("expected execution timeout to be set to 30")
	}
	description, ok := request.Description.Get()
	if !ok || description != "description-a" {
		t.Fatalf("expected description to be set")
	}
	tags, ok := request.Tags.Get()
	if !ok || len(tags) != 2 || tags[0] != "terraform" || tags[1] != "script" {
		t.Fatalf("unexpected tags: %#v", tags)
	}
}

func TestExpandScriptedActionUpdateMapsOptionalFields(t *testing.T) {
	ctx := context.Background()
	var diags diag.Diagnostics
	model := scriptedActionModel{
		Name:                 types.StringValue("action-b"),
		Description:          types.StringNull(),
		Script:               types.StringValue("Write-Output 'updated'"),
		ExecutionMode:        types.StringValue(string(nmeapi.ScriptExecutionModeIndividual)),
		ExecutionEnvironment: types.StringValue(string(nmeapi.ExecutionEnvironmentEnumAzureAutomation)),
		ExecutionTimeout:     types.Int64Value(45),
		Tags:                 types.ListNull(types.StringType),
	}

	request := expandScriptedActionUpdate(ctx, model, &diags)
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %#v", diags)
	}

	name, ok := request.Name.Get()
	if !ok || name != "action-b" {
		t.Fatalf("expected name to be populated")
	}
	if request.Description.IsSet() {
		t.Fatalf("expected null description to remain unset")
	}
	mode, ok := request.ExecutionMode.Get()
	if !ok || mode != nmeapi.ScriptExecutionModeIndividual {
		t.Fatalf("expected execution mode to be populated")
	}
	environment, ok := request.ExecutionEnvironment.Get()
	if !ok || environment != nmeapi.ExecutionEnvironmentEnumAzureAutomation {
		t.Fatalf("expected execution environment to be populated")
	}
	if request.Tags.IsSet() {
		t.Fatalf("expected null tags to remain unset")
	}
}

func TestFlattenScriptedActionMapsAPIResponseToTerraformModel(t *testing.T) {
	ctx := context.Background()
	var diags diag.Diagnostics
	action := nmeapi.ScriptedAction{
		ID:                   42,
		Name:                 "action-c",
		Description:          "description-c",
		Script:               "Write-Output 'flatten'",
		ExecutionMode:        nmeapi.ScriptExecutionModeIndividualWithRestart,
		ExecutionEnvironment: nmeapi.ExecutionEnvironmentEnumCustomScript,
		ExecutionTimeout:     60,
		Tags:                 []string{"one", "two"},
	}

	state := flattenScriptedAction(ctx, action, &diags)
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %#v", diags)
	}

	if state.ID.ValueString() != "42" || state.Name.ValueString() != "action-c" {
		t.Fatalf("unexpected identity: id=%q name=%q", state.ID.ValueString(), state.Name.ValueString())
	}
	if state.ExecutionMode.ValueString() != string(nmeapi.ScriptExecutionModeIndividualWithRestart) {
		t.Fatalf("unexpected execution mode: %q", state.ExecutionMode.ValueString())
	}
	if got := listStrings(t, state.Tags); len(got) != 2 || got[0] != "one" || got[1] != "two" {
		t.Fatalf("unexpected tags: %#v", got)
	}
}

func testScriptedActionValidationModel(executionMode types.String, executionEnvironment types.String, executionTimeout types.Int64) scriptedActionModel {
	return scriptedActionModel{
		Name:                 types.StringValue("action-a"),
		Script:               types.StringValue("Write-Output 'hello'"),
		ExecutionMode:        executionMode,
		ExecutionEnvironment: executionEnvironment,
		ExecutionTimeout:     executionTimeout,
	}
}
