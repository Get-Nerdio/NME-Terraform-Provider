package provider

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	nmeapi "github.com/nerdio/terraform-provider-nme/internal/client/api"
)

func TestAutoScaleProfileSchemaModeRequiresReplace(t *testing.T) {
	ctx := context.Background()

	r := NewAutoScaleProfileResource()
	var resp resource.SchemaResponse
	r.Schema(ctx, resource.SchemaRequest{}, &resp)

	attr, ok := resp.Schema.Attributes["mode"]
	if !ok {
		t.Fatalf("expected mode attribute to be present in schema")
	}

	modeAttr, ok := attr.(schema.StringAttribute)
	if !ok {
		t.Fatalf("expected mode attribute to be StringAttribute, got %T", attr)
	}

	if len(modeAttr.PlanModifiers) == 0 {
		t.Fatalf("expected mode to have at least one plan modifier")
	}

	foundRequiresReplace := false
	for _, modifier := range modeAttr.PlanModifiers {
		resp := planmodifier.StringResponse{PlanValue: types.StringValue(string(nmeapi.ScalingModeEnumWorkingHours))}
		modifier.PlanModifyString(ctx, planmodifier.StringRequest{
			PlanValue:  types.StringValue(string(nmeapi.ScalingModeEnumWorkingHours)),
			StateValue: types.StringValue(string(nmeapi.ScalingModeEnumDefault)),
			Plan: tfsdk.Plan{
				Raw: tftypes.NewValue(tftypes.String, "working-hours"),
			},
			State: tfsdk.State{
				Raw: tftypes.NewValue(tftypes.String, "default"),
			},
		}, &resp)

		if resp.Diagnostics.HasError() {
			t.Fatalf("unexpected diagnostics from mode plan modifier: %#v", resp.Diagnostics)
		}

		if resp.RequiresReplace {
			foundRequiresReplace = true
			break
		}
	}

	if !foundRequiresReplace {
		t.Fatalf("expected mode to require replacement when changed")
	}
}

func TestExpandPreStageHostsConfigSkipsUnknownNestedConfig(t *testing.T) {
	ctx := context.Background()
	var diags diag.Diagnostics

	model := preStageHostsConfigModel{
		Enable:                  types.BoolValue(false),
		Config:                  types.ObjectUnknown(preStageHostsConfigItemAttrTypes()),
		IsMultipleConfigsMode:   types.BoolNull(),
		Configs:                 types.ListNull(types.ObjectType{AttrTypes: preStageHostsConfigItemAttrTypes()}),
		IntelligentPrestageMode: types.StringNull(),
	}

	result := expandPreStageHostsConfig(ctx, model, &diags)
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %#v", diags)
	}
	if result.Config.IsSet() {
		t.Fatalf("expected config to be unset when terraform object is unknown")
	}
	if result.Configs.IsSet() {
		t.Fatalf("expected configs to be unset when terraform list is null")
	}
}

func TestFlattenPreStageHostsConfigKeepsNullOptionalValues(t *testing.T) {
	ctx := context.Background()
	var diags diag.Diagnostics

	api := nmeapi.PreStageHostsConfiguration{Enable: false}
	state := flattenPreStageHostsConfig(ctx, api, &diags)

	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %#v", diags)
	}
	if !state.Config.IsNull() {
		t.Fatalf("expected config object to be null")
	}
	if !state.Configs.IsNull() {
		t.Fatalf("expected configs list to be null")
	}
	if !state.IsMultipleConfigsMode.IsNull() {
		t.Fatalf("expected is_multiple_configs_mode to be null")
	}
	if !state.IntelligentPrestageMode.IsNull() {
		t.Fatalf("expected intelligent_prestage_mode to be null")
	}
}

func TestFlattenAutoHealConfigKeepsNullOptionalValues(t *testing.T) {
	ctx := context.Background()
	var diags diag.Diagnostics

	api := nmeapi.AutoHealConfiguration{Enable: false}
	state := flattenAutoHealConfig(ctx, api, &diags)

	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %#v", diags)
	}
	if !state.Configs.IsNull() {
		t.Fatalf("expected auto_heal.configs list to be null")
	}
}

func TestExpandTriggerSkipsUnknownOptionalObjects(t *testing.T) {
	ctx := context.Background()
	var diags diag.Diagnostics

	model := dynamicPoolTriggerModel{
		TriggerType:        types.StringValue(string(nmeapi.AutoScaleCriteriaTypeAvgActiveSessions)),
		AverageSessions:    types.ObjectUnknown(activeSessionsConfigAttrTypes()),
		AvailableSessions:  types.ObjectNull(availableUserSessionsConfigAttrTypes()),
		CPU:                types.ObjectNull(hostUsageConfigAttrTypes()),
		RAM:                types.ObjectNull(hostUsageConfigAttrTypes()),
		UserDriven:         types.ObjectNull(userDrivenTriggerConfigAttrTypes()),
		PersonalAutoGrow:   types.ObjectNull(personalAutoGrowConfigAttrTypes()),
		PersonalAutoShrink: types.ObjectNull(personalAutoShrinkConfigAttrTypes()),
	}

	result := expandTrigger(ctx, model, &diags)
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %#v", diags)
	}
	if result.AverageSessions.IsSet() {
		t.Fatalf("expected average_sessions to be unset when terraform object is unknown")
	}
}

func TestFlattenScaleInTimeRestrictionKeepsNullTimeRange(t *testing.T) {
	ctx := context.Background()
	var diags diag.Diagnostics

	state := flattenScaleInTimeRestriction(ctx, nmeapi.ScaleInTimeRestrictionConfiguration{Enable: false, PutToDrainMode: false}, &diags)

	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %#v", diags)
	}
	if !state.TimeRange.IsNull() {
		t.Fatalf("expected restriction.time_range object to be null")
	}
}

func TestExpandAutoScaleUserDrivenConfigSkipsUnknownOptionalObjects(t *testing.T) {
	ctx := context.Background()
	var diags diag.Diagnostics

	model := autoScaleUserDrivenConfigModel{
		AvdProperties: persistentAvdPropertiesModel{StartVmOnConnect: types.BoolValue(false)},
		Triggers:      nil,
		AutoHeal: autoHealConfigModel{
			Enable:  types.BoolValue(false),
			Configs: types.ListNull(types.ObjectType{AttrTypes: autoHealConfigItemAttrTypes()}),
		},
		WorkingHours:   types.ObjectUnknown(workingHoursAttrTypes()),
		OsDiskPreStage: osDiskPreStageModel{Mode: types.StringValue(string(nmeapi.OsDiskPreStageModeNone)), Target: types.StringNull()},
		PreStageHosts:  types.ObjectNull(userDrivenPreStageHostsAttrTypes()),
	}

	result := expandAutoScaleUserDrivenConfigCreate(ctx, model, &diags)
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %#v", diags)
	}
	if result.WorkingHours.IsSet() {
		t.Fatalf("expected working_hours to be unset when terraform object is unknown")
	}
}
