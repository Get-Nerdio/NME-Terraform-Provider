package provider

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	nmeapi "github.com/nerdio/terraform-provider-nme/internal/client/api"
)

func TestStaticHostPoolSchemaNameRequiresReplace(t *testing.T) {
	ctx := context.Background()

	r := NewStaticHostPoolResource()
	var resp resource.SchemaResponse
	r.Schema(ctx, resource.SchemaRequest{}, &resp)

	attr, ok := resp.Schema.Attributes["name"]
	if !ok {
		t.Fatalf("expected name attribute to be present")
	}
	nameAttr, ok := attr.(schema.StringAttribute)
	if !ok {
		t.Fatalf("expected name attribute to be StringAttribute, got %T", attr)
	}
	if !stringPlanRequiresReplace(ctx, nameAttr.PlanModifiers, "hp-old", "hp-new") {
		t.Fatalf("expected name to require replacement when changed")
	}
}

func TestDynamicHostPoolSchemaRequiresAutoScale(t *testing.T) {
	ctx := context.Background()

	r := NewDynamicHostPoolResource()
	var resp resource.SchemaResponse
	r.Schema(ctx, resource.SchemaRequest{}, &resp)

	attr, ok := resp.Schema.Attributes["auto_scale"]
	if !ok {
		t.Fatalf("expected auto_scale attribute to be present")
	}
	autoScaleAttr, ok := attr.(schema.SingleNestedAttribute)
	if !ok {
		t.Fatalf("expected auto_scale to be SingleNestedAttribute, got %T", attr)
	}
	if !autoScaleAttr.IsRequired() {
		t.Fatalf("expected auto_scale to be required")
	}
}

func TestDynamicHostPoolSchemaVMTemplateUsesLinkedNetworkID(t *testing.T) {
	ctx := context.Background()

	r := NewDynamicHostPoolResource()
	var resp resource.SchemaResponse
	r.Schema(ctx, resource.SchemaRequest{}, &resp)

	autoScaleAttr, ok := resp.Schema.Attributes["auto_scale"].(schema.SingleNestedAttribute)
	if !ok {
		t.Fatalf("expected auto_scale to be SingleNestedAttribute")
	}
	vmTemplateAttr, ok := autoScaleAttr.Attributes["vm_template"].(schema.SingleNestedAttribute)
	if !ok {
		t.Fatalf("expected vm_template to be SingleNestedAttribute")
	}

	linkedNetworkIDAttr, ok := vmTemplateAttr.Attributes["linked_network_id"].(schema.StringAttribute)
	if !ok || !linkedNetworkIDAttr.IsRequired() {
		t.Fatalf("expected vm_template.linked_network_id to be a required string attribute")
	}
	if _, exists := vmTemplateAttr.Attributes["network_id"]; exists {
		t.Fatalf("expected vm_template.network_id to be removed")
	}
	if _, exists := vmTemplateAttr.Attributes["subnet"]; exists {
		t.Fatalf("expected vm_template.subnet to be removed")
	}
}

func TestStaticHostPoolConfigValidatorsIncludeShapeValidator(t *testing.T) {
	ctx := context.Background()

	r := &staticHostPoolResource{}
	validators := r.ConfigValidators(ctx)
	if len(validators) != 2 {
		t.Fatalf("expected two config validators, got %d", len(validators))
	}
	for i, validator := range validators {
		if strings.TrimSpace(validator.Description(ctx)) == "" {
			t.Fatalf("expected validator %d description to be populated", i)
		}
		if strings.TrimSpace(validator.MarkdownDescription(ctx)) == "" {
			t.Fatalf("expected validator %d markdown description to be populated", i)
		}
	}
}

func TestDynamicHostPoolConfigValidatorsIncludeShapeValidator(t *testing.T) {
	ctx := context.Background()

	r := &dynamicHostPoolResource{}
	validators := r.ConfigValidators(ctx)
	if len(validators) != 2 {
		t.Fatalf("expected two config validators, got %d", len(validators))
	}
	for i, validator := range validators {
		if strings.TrimSpace(validator.Description(ctx)) == "" {
			t.Fatalf("expected validator %d description to be populated", i)
		}
		if strings.TrimSpace(validator.MarkdownDescription(ctx)) == "" {
			t.Fatalf("expected validator %d markdown description to be populated", i)
		}
	}
}

func TestStaticHostPoolSchemaShapeFieldsRequireReplace(t *testing.T) {
	ctx := context.Background()

	r := NewStaticHostPoolResource()
	var resp resource.SchemaResponse
	r.Schema(ctx, resource.SchemaRequest{}, &resp)

	for _, name := range []string{"host_pool_type", "app_group_type", "load_balancer_type"} {
		attr, ok := resp.Schema.Attributes[name].(schema.StringAttribute)
		if !ok {
			t.Fatalf("expected %s to be StringAttribute", name)
		}
		if !stringPlanRequiresReplace(ctx, attr.PlanModifiers, "old", "new") {
			t.Fatalf("expected %s to require replacement when changed", name)
		}
	}
	if _, exists := resp.Schema.Attributes["is_desktop"]; exists {
		t.Fatalf("expected is_desktop to be removed")
	}
	if _, exists := resp.Schema.Attributes["is_single_user"]; exists {
		t.Fatalf("expected is_single_user to be removed")
	}
	if _, exists := resp.Schema.Attributes["avd_properties"]; exists {
		t.Fatalf("expected avd_properties to be removed")
	}
}

func TestStaticHostPoolSchemaMaxSessionLimitOptionalComputed(t *testing.T) {
	ctx := context.Background()

	r := NewStaticHostPoolResource()
	var resp resource.SchemaResponse
	r.Schema(ctx, resource.SchemaRequest{}, &resp)

	attr, ok := resp.Schema.Attributes["max_session_limit"].(schema.Int64Attribute)
	if !ok {
		t.Fatalf("expected max_session_limit to be Int64Attribute")
	}
	if !attr.IsOptional() || !attr.IsComputed() || attr.IsRequired() {
		t.Fatalf("expected max_session_limit to be optional+computed, got optional=%t computed=%t required=%t", attr.IsOptional(), attr.IsComputed(), attr.IsRequired())
	}
	if len(attr.Validators) == 0 {
		t.Fatalf("expected max_session_limit to retain validators")
	}
	if len(attr.PlanModifiers) == 0 {
		t.Fatalf("expected max_session_limit to preserve state for unknown plans")
	}
}

func TestStaticHostPoolSchemaWorkspaceOnlyAllowsID(t *testing.T) {
	ctx := context.Background()

	r := NewStaticHostPoolResource()
	var resp resource.SchemaResponse
	r.Schema(ctx, resource.SchemaRequest{}, &resp)

	attr, ok := resp.Schema.Attributes["workspace"]
	if !ok {
		t.Fatalf("expected workspace attribute to be present")
	}
	workspaceAttr, ok := attr.(schema.SingleNestedAttribute)
	if !ok {
		t.Fatalf("expected workspace to be SingleNestedAttribute, got %T", attr)
	}
	if len(workspaceAttr.Attributes) != 1 {
		t.Fatalf("expected workspace to expose only id, got %#v", workspaceAttr.Attributes)
	}
	if idAttr, ok := workspaceAttr.Attributes["id"].(schema.StringAttribute); !ok || !idAttr.IsRequired() {
		t.Fatalf("expected workspace.id to be a required string attribute")
	}
}

func TestHostPoolSchemaExposesRootScriptedActionsProfileAssignment(t *testing.T) {
	ctx := context.Background()

	for name, resourceFactory := range map[string]func() resource.Resource{
		"static":  NewStaticHostPoolResource,
		"dynamic": NewDynamicHostPoolResource,
	} {
		t.Run(name, func(t *testing.T) {
			r := resourceFactory()
			var resp resource.SchemaResponse
			r.Schema(ctx, resource.SchemaRequest{}, &resp)

			attr, ok := resp.Schema.Attributes["scripted_actions"]
			if !ok {
				t.Fatalf("expected scripted_actions attribute to be present")
			}
			scriptedActionsAttr, ok := attr.(schema.SingleNestedAttribute)
			if !ok {
				t.Fatalf("expected scripted_actions to be SingleNestedAttribute, got %T", attr)
			}
			if !scriptedActionsAttr.IsOptional() || scriptedActionsAttr.IsRequired() {
				t.Fatalf("expected scripted_actions to be optional")
			}
			profileIDAttr, ok := scriptedActionsAttr.Attributes["profile_id"].(schema.StringAttribute)
			if !ok || !profileIDAttr.IsRequired() {
				t.Fatalf("expected scripted_actions.profile_id to be a required string attribute")
			}
			if _, exists := scriptedActionsAttr.Attributes["scripted_actions"]; exists {
				t.Fatalf("expected root scripted_actions assignment not to expose nested scripted_actions")
			}
		})
	}
}

func TestHostPoolSchemaExposesVMDeploymentWithoutScriptedActions(t *testing.T) {
	ctx := context.Background()

	for name, resourceFactory := range map[string]func() resource.Resource{
		"static":  NewStaticHostPoolResource,
		"dynamic": NewDynamicHostPoolResource,
	} {
		t.Run(name, func(t *testing.T) {
			r := resourceFactory()
			var resp resource.SchemaResponse
			r.Schema(ctx, resource.SchemaRequest{}, &resp)

			attr, ok := resp.Schema.Attributes["vm_deployment"]
			if !ok {
				t.Fatalf("expected vm_deployment attribute to be present")
			}
			vmDeploymentAttr, ok := attr.(schema.SingleNestedAttribute)
			if !ok {
				t.Fatalf("expected vm_deployment to be SingleNestedAttribute, got %T", attr)
			}
			if !vmDeploymentAttr.IsOptional() || vmDeploymentAttr.IsRequired() {
				t.Fatalf("expected vm_deployment to be optional")
			}
			for _, deprecatedName := range []string{"scripted_actions", "scriptedActions"} {
				if _, exists := vmDeploymentAttr.Attributes[deprecatedName]; exists {
					t.Fatalf("expected vm_deployment not to expose deprecated %s", deprecatedName)
				}
			}
			if _, ok := vmDeploymentAttr.Attributes["enable_hevc"].(schema.BoolAttribute); !ok {
				t.Fatalf("expected vm_deployment.enable_hevc to be a bool attribute")
			}
			if _, ok := vmDeploymentAttr.Attributes["rdp_shortpath"].(schema.StringAttribute); !ok {
				t.Fatalf("expected vm_deployment.rdp_shortpath to be a string attribute")
			}
		})
	}
}

func TestHostPoolVMDeploymentSchemaHasServerSideRangeValidators(t *testing.T) {
	attr := hostPoolVMDeploymentSchema()

	complianceTimeout, ok := attr.Attributes["compliance_timeout"].(schema.Int64Attribute)
	if !ok || len(complianceTimeout.Validators) == 0 {
		t.Fatalf("expected vm_deployment.compliance_timeout to have int64 validators")
	}
	entraDeviceTimeout, ok := attr.Attributes["entra_device_timeout_in_minutes"].(schema.Int64Attribute)
	if !ok || len(entraDeviceTimeout.Validators) == 0 {
		t.Fatalf("expected vm_deployment.entra_device_timeout_in_minutes to have int64 validators")
	}
	applicationSecurityGroups, ok := attr.Attributes["application_security_group_ids"].(schema.ListAttribute)
	if !ok || len(applicationSecurityGroups.Validators) == 0 {
		t.Fatalf("expected vm_deployment.application_security_group_ids to have list validators")
	}
	userAssignedIdentities, ok := attr.Attributes["user_assigned_identity_ids"].(schema.ListAttribute)
	if !ok || len(userAssignedIdentities.Validators) == 0 {
		t.Fatalf("expected vm_deployment.user_assigned_identity_ids to have list validators")
	}

	watermarking, ok := attr.Attributes["watermarking"].(schema.SingleNestedAttribute)
	if !ok {
		t.Fatalf("expected vm_deployment.watermarking to be a SingleNestedAttribute")
	}
	for _, name := range []string{"scale", "opacity", "width_factor", "height_factor"} {
		watermarkingAttr, ok := watermarking.Attributes[name].(schema.Int64Attribute)
		if !ok || len(watermarkingAttr.Validators) == 0 {
			t.Fatalf("expected vm_deployment.watermarking.%s to have int64 validators", name)
		}
	}
}

func TestExpandHostPoolVMDeploymentUpdateOmitsDeprecatedScriptedActions(t *testing.T) {
	request := expandHostPoolVMDeploymentUpdate(&hostPoolVMDeploymentConfig{
		EnableHEVC:           ptr(true),
		RDPShortpath:         ptr(string(nmeapi.RdpShortpathOptionForceEnable)),
		RunAppPolicies:       ptr(false),
		DiskEncryptionSetIDs: []string{"/subscriptions/11111111-2222-3333-4444-555555555555/resourceGroups/rg/providers/Microsoft.Compute/diskEncryptionSets/des"},
	})

	if request.ScriptedActions.IsSet() {
		t.Fatalf("expected deprecated scriptedActions payload field to remain unset")
	}
	if value, ok := request.EnableHEVC.Get(); !ok || !value {
		t.Fatalf("expected enable_hevc to be set true")
	}
	if value, ok := request.RdpShortpath.Get(); !ok || value != nmeapi.RdpShortpathOptionForceEnable {
		t.Fatalf("expected rdp_shortpath to be ForceEnable, got %#v", value)
	}
	if value, ok := request.RunAppPolicies.Get(); !ok || value {
		t.Fatalf("expected run_app_policies to be set false")
	}
	if value, ok := request.DiskEncryptionSetsIds.Get(); !ok || len(value) != 1 {
		t.Fatalf("expected disk encryption set IDs to be set, got %#v", value)
	}
}

func TestValidateHostPoolVMDeploymentConfigRejectsInvalidCombinations(t *testing.T) {
	tests := []struct {
		name  string
		model hostPoolVMDeploymentTerraformModel
	}{
		{
			name: "dedicated hosts with availability zones",
			model: hostPoolVMDeploymentTerraformModel{
				UseDedicatedHosts:    types.BoolValue(true),
				UseAvailabilityZones: types.BoolValue(true),
				DedicatedHostGroupID: types.StringValue("/subscriptions/11111111-2222-3333-4444-555555555555/resourceGroups/rg/providers/Microsoft.Compute/hostGroups/group"),
			},
		},
		{
			name: "dedicated hosts with capacity reservations",
			model: hostPoolVMDeploymentTerraformModel{
				UseDedicatedHosts:           types.BoolValue(true),
				DedicatedHostGroupID:        types.StringValue("/subscriptions/11111111-2222-3333-4444-555555555555/resourceGroups/rg/providers/Microsoft.Compute/hostGroups/group"),
				CapacityReservationGroupIDs: testList(t, []string{"/subscriptions/11111111-2222-3333-4444-555555555555/resourceGroups/rg/providers/Microsoft.Compute/capacityReservationGroups/crg"}),
			},
		},
		{
			name: "dedicated hosts with proximity groups",
			model: hostPoolVMDeploymentTerraformModel{
				UseDedicatedHosts:          types.BoolValue(true),
				DedicatedHostGroupID:       types.StringValue("/subscriptions/11111111-2222-3333-4444-555555555555/resourceGroups/rg/providers/Microsoft.Compute/hostGroups/group"),
				ProximityPlacementGroupIDs: testList(t, []string{"/subscriptions/11111111-2222-3333-4444-555555555555/resourceGroups/rg/providers/Microsoft.Compute/proximityPlacementGroups/ppg"}),
			},
		},
		{
			name: "dedicated hosts missing host group",
			model: hostPoolVMDeploymentTerraformModel{
				UseDedicatedHosts:    types.BoolValue(true),
				DedicatedHostGroupID: types.StringValue("   "),
			},
		},
		{
			name: "dedicated hosts with confidential security",
			model: hostPoolVMDeploymentTerraformModel{
				UseDedicatedHosts:    types.BoolValue(true),
				DedicatedHostGroupID: types.StringValue("/subscriptions/11111111-2222-3333-4444-555555555555/resourceGroups/rg/providers/Microsoft.Compute/hostGroups/group"),
				SecurityType:         types.StringValue(string(nmeapi.SecurityTypeConfidential)),
			},
		},
		{
			name: "proximity groups with availability zones",
			model: hostPoolVMDeploymentTerraformModel{
				UseAvailabilityZones:       types.BoolValue(true),
				ProximityPlacementGroupIDs: testList(t, []string{"/subscriptions/11111111-2222-3333-4444-555555555555/resourceGroups/rg/providers/Microsoft.Compute/proximityPlacementGroups/ppg"}),
			},
		},
		{
			name: "confidential disk encryption without confidential security",
			model: hostPoolVMDeploymentTerraformModel{
				ConfidentialDiskEncryption: types.BoolValue(true),
				SecurityType:               types.StringValue(string(nmeapi.SecurityTypeTrustedLaunch)),
				SecureBootEnabled:          types.BoolValue(true),
				VTpmEnabled:                types.BoolValue(true),
			},
		},
		{
			name: "confidential disk encryption without secure boot",
			model: hostPoolVMDeploymentTerraformModel{
				ConfidentialDiskEncryption: types.BoolValue(true),
				SecurityType:               types.StringValue(string(nmeapi.SecurityTypeConfidential)),
				SecureBootEnabled:          types.BoolValue(false),
				VTpmEnabled:                types.BoolValue(true),
			},
		},
		{
			name: "confidential disk encryption without vtpm",
			model: hostPoolVMDeploymentTerraformModel{
				ConfidentialDiskEncryption: types.BoolValue(true),
				SecurityType:               types.StringValue(string(nmeapi.SecurityTypeConfidential)),
				SecureBootEnabled:          types.BoolValue(true),
				VTpmEnabled:                types.BoolValue(false),
			},
		},
		{
			name: "integrity monitoring without secure boot and vtpm",
			model: hostPoolVMDeploymentTerraformModel{
				IntegrityMonitoring: types.BoolValue(true),
				SecureBootEnabled:   types.BoolValue(false),
				VTpmEnabled:         types.BoolValue(false),
			},
		},
		{
			name: "confidential security without vtpm",
			model: hostPoolVMDeploymentTerraformModel{
				SecurityType: types.StringValue(string(nmeapi.SecurityTypeConfidential)),
				VTpmEnabled:  types.BoolValue(false),
			},
		},
		{
			name: "duplicate capacity reservation groups",
			model: hostPoolVMDeploymentTerraformModel{
				CapacityReservationGroupIDs: testList(t, []string{"/subscriptions/11111111-2222-3333-4444-555555555555/resourceGroups/rg/providers/Microsoft.Compute/capacityReservationGroups/crg", "/SUBSCRIPTIONS/11111111-2222-3333-4444-555555555555/RESOURCEGROUPS/rg/PROVIDERS/Microsoft.Compute/CAPACITYRESERVATIONGROUPS/crg"}),
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var diags diag.Diagnostics
			validateHostPoolVMDeploymentConfig(context.Background(), tt.model, &diags)
			if !diags.HasError() {
				t.Fatalf("expected diagnostics for invalid VM deployment config")
			}
		})
	}
}

func TestValidateHostPoolVMDeploymentConfigAcceptsValidAndUnknownCombinations(t *testing.T) {
	tests := []struct {
		name  string
		model hostPoolVMDeploymentTerraformModel
	}{
		{
			name: "dedicated hosts with host group",
			model: hostPoolVMDeploymentTerraformModel{
				UseDedicatedHosts:    types.BoolValue(true),
				DedicatedHostGroupID: types.StringValue("/subscriptions/11111111-2222-3333-4444-555555555555/resourceGroups/rg/providers/Microsoft.Compute/hostGroups/group"),
				SecurityType:         types.StringValue(string(nmeapi.SecurityTypeTrustedLaunch)),
			},
		},
		{
			name: "confidential disk encryption prerequisites",
			model: hostPoolVMDeploymentTerraformModel{
				ConfidentialDiskEncryption: types.BoolValue(true),
				SecurityType:               types.StringValue(string(nmeapi.SecurityTypeConfidential)),
				SecureBootEnabled:          types.BoolValue(true),
				VTpmEnabled:                types.BoolValue(true),
			},
		},
		{
			name: "unknown dependent values defer validation",
			model: hostPoolVMDeploymentTerraformModel{
				UseDedicatedHosts:           types.BoolValue(true),
				UseAvailabilityZones:        types.BoolUnknown(),
				DedicatedHostGroupID:        types.StringUnknown(),
				CapacityReservationGroupIDs: types.ListUnknown(types.StringType),
				SecurityType:                types.StringUnknown(),
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var diags diag.Diagnostics
			validateHostPoolVMDeploymentConfig(context.Background(), tt.model, &diags)
			if diags.HasError() {
				t.Fatalf("expected no diagnostics for valid VM deployment config, got %#v", diags)
			}
		})
	}
}

func TestHostPoolIDRoundTrip(t *testing.T) {
	id := azureHostPoolID{SubscriptionID: "11111111-2222-3333-4444-555555555555", ResourceGroup: "rg-host", Name: "hp-static"}.String()
	parsed, err := parseARMHostPoolID(id)
	if err != nil {
		t.Fatalf("expected valid host pool id: %v", err)
	}
	if parsed.SubscriptionID != "11111111-2222-3333-4444-555555555555" || parsed.ResourceGroup != "rg-host" || parsed.Name != "hp-static" {
		t.Fatalf("unexpected parsed host pool id: %#v", parsed)
	}
}

func TestParseHostPoolIDRejectsInvalidValues(t *testing.T) {
	if _, err := parseARMHostPoolID("subscription/resource-group"); err == nil {
		t.Fatalf("expected parse error for incomplete host pool id")
	}
	if _, err := parseARMHostPoolID("/rg/name"); err == nil {
		t.Fatalf("expected parse error for empty subscription id")
	}
}

func TestExpandStaticHostPoolSpecMapsTerraformModel(t *testing.T) {
	ctx := context.Background()
	model := staticHostPoolModel{
		ResourceGroupID: types.StringValue("/subscriptions/11111111-2222-3333-4444-555555555555/resourceGroups/rg-host"),
		Name:            types.StringValue("hp-static"),
		Workspace: hostPoolWorkspaceTerraformModel{
			ID: types.StringValue("/subscriptions/aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee/resourceGroups/rg-workspace/providers/Microsoft.DesktopVirtualization/workspaces/workspace-main"),
		},
		Description:      types.StringValue("Static host pool"),
		FriendlyName:     types.StringValue("Friendly static"),
		HostPoolType:     types.StringValue("Pooled"),
		AppGroupType:     types.StringValue("Desktop"),
		LoadBalancerType: types.StringValue("BreadthFirst"),
		AssignmentType:   types.StringNull(),
		MaxSessionLimit:  types.Int64Value(10),
		ValidationEnv:    types.BoolValue(false),
		Tags:             mustStringMap(t, ctx, map[string]string{"env": "test"}),
		AppGroupName:     types.StringValue("desktop-app-group"),
		ActiveDirectory:  mustObject(t, ctx, hostPoolADAttrTypes(), hostPoolADTerraformModel{ID: types.Int64Value(12)}),
		FSLogix: mustObject(t, ctx, hostPoolFSLogixAttrTypes(), hostPoolFSLogixTerraformModel{
			Enabled: types.BoolValue(true),
			ID:      types.StringValue("34"),
		}),
		ScriptedActions: mustObject(t, ctx, hostPoolScriptedActionsAttrTypes(), hostPoolScriptedActionsTerraformModel{ProfileID: types.StringValue("78")}),
	}

	var diags diag.Diagnostics
	spec := expandStaticHostPoolSpec(ctx, model, &diags)
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %#v", diags)
	}

	if spec.Base.ID.Name != "hp-static" || spec.Base.WorkspaceID.Name != "workspace-main" {
		t.Fatalf("unexpected identity mapping: %#v", spec.Base)
	}
	if spec.Base.Description != "Static host pool" || spec.Base.AppGroupName != "desktop-app-group" {
		t.Fatalf("expected create-time string fields to map")
	}
	if spec.Base.Tags["env"] != "test" {
		t.Fatalf("expected tags to map")
	}
	if spec.Base.AD.PredefinedProfileID == nil || *spec.Base.AD.PredefinedProfileID != 12 {
		t.Fatalf("expected AD profile ID to map")
	}
	if !spec.Base.FSLogix.Enabled || spec.Base.FSLogix.PredefinedProfileID == nil || *spec.Base.FSLogix.PredefinedProfileID != 34 {
		t.Fatalf("expected FSLogix config to map")
	}
	if spec.Base.HostPoolType != hostPoolTypePooled || spec.Base.AppGroupType != hostPoolAppGroupTypeDesktop {
		t.Fatalf("expected host pool shape to map")
	}
	if spec.Base.ScriptedActions == nil || spec.Base.ScriptedActions.ProfileID != 78 {
		t.Fatalf("expected scripted actions profile assignment to map: %#v", spec.Base.ScriptedActions)
	}
	if spec.Base.FriendlyName != "Friendly static" || spec.Base.MaxSessionLimit == nil || *spec.Base.MaxSessionLimit != 10 || spec.Base.ValidationEnv {
		t.Fatalf("expected root AVD fields to map: %#v", spec.Base)
	}
}

func TestExpandHostPoolScriptedActionsRejectsInvalidProfileID(t *testing.T) {
	ctx := context.Background()
	input := mustObject(t, ctx, hostPoolScriptedActionsAttrTypes(), hostPoolScriptedActionsTerraformModel{ProfileID: types.StringValue("not-a-number")})

	var diags diag.Diagnostics
	_ = expandHostPoolScriptedActionsTerraform(ctx, input, &diags)
	if !diags.HasError() {
		t.Fatalf("expected diagnostics for invalid scripted_actions.profile_id")
	}
}

func TestExpandDynamicHostPoolSpecMapsAutoScale(t *testing.T) {
	ctx := context.Background()
	model := dynamicHostPoolModel{
		ResourceGroupID: types.StringValue("/subscriptions/11111111-2222-3333-4444-555555555555/resourceGroups/rg-host"),
		Name:            types.StringValue("hp-dynamic"),
		Workspace: hostPoolWorkspaceTerraformModel{
			ID: types.StringValue("/subscriptions/aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee/resourceGroups/rg-workspace/providers/Microsoft.DesktopVirtualization/workspaces/workspace-main"),
		},
		Description:      types.StringValue("Dynamic host pool"),
		FriendlyName:     types.StringValue("Friendly dynamic"),
		HostPoolType:     types.StringValue("Pooled"),
		AppGroupType:     types.StringValue("Desktop"),
		LoadBalancerType: types.StringValue("DepthFirst"),
		AssignmentType:   types.StringNull(),
		MaxSessionLimit:  types.Int64Value(16),
		ValidationEnv:    types.BoolValue(false),
		ActiveDirectory:  types.ObjectNull(hostPoolADAttrTypes()),
		FSLogix:          types.ObjectNull(hostPoolFSLogixAttrTypes()),
		AutoScale: hostPoolAutoScaleTerraformModel{
			Enabled:    types.BoolValue(true),
			ProfileID:  types.StringValue("56"),
			TimezoneID: types.StringValue("Pacific Standard Time"),
			VMTemplate: hostPoolVMTemplateTerraformModel{
				Prefix:             types.StringValue("hp"),
				Size:               types.StringValue("Standard_D4s_v5"),
				Image:              types.StringValue("MicrosoftWindowsDesktop/windows-11/win11-23h2-avd/latest"),
				StorageType:        types.StringValue("Premium_LRS"),
				ResourceGroupID:    types.StringValue("/subscriptions/11111111-2222-3333-4444-555555555555/resourceGroups/rg-session-hosts"),
				LinkedNetworkID:    types.StringValue("/subscriptions/11111111-2222-3333-4444-555555555555/resourceGroups/rg-network/providers/Microsoft.Network/virtualNetworks/vnet/subnets/default"),
				DiskSize:           types.Int64Value(128),
				HasEphemeralOSDisk: types.BoolValue(false),
			},
		},
	}

	var diags diag.Diagnostics
	spec := expandDynamicHostPoolSpec(ctx, model, &diags)
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %#v", diags)
	}

	if spec.AutoScale.ProfileID != 56 || !spec.AutoScale.Enabled || spec.AutoScale.TimezoneID != "Pacific Standard Time" {
		t.Fatalf("unexpected auto-scale mapping: %#v", spec.AutoScale)
	}
	if spec.Base.WorkspaceID.SubscriptionID != "aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee" || spec.Base.WorkspaceID.ResourceGroup != "rg-workspace" || spec.Base.WorkspaceID.Name != "workspace-main" {
		t.Fatalf("unexpected workspace ID mapping: %#v", spec.Base.WorkspaceID)
	}
	if spec.AutoScale.VMTemplate.Prefix != "hp" || spec.AutoScale.VMTemplate.DiskSize == nil || *spec.AutoScale.VMTemplate.DiskSize != 128 {
		t.Fatalf("unexpected VM template mapping: %#v", spec.AutoScale.VMTemplate)
	}
	if spec.AutoScale.VMTemplate.NetworkID != "/subscriptions/11111111-2222-3333-4444-555555555555/resourceGroups/rg-network/providers/Microsoft.Network/virtualNetworks/vnet" {
		t.Fatalf("expected VM template network ID to be derived from linked network ID")
	}
	if spec.AutoScale.VMTemplate.Subnet != "default" {
		t.Fatalf("expected VM template subnet to be derived from linked network ID")
	}
}

func TestExpandHostPoolVMTemplateRejectsInvalidLinkedNetworkID(t *testing.T) {
	model := hostPoolVMTemplateTerraformModel{
		ResourceGroupID: types.StringValue("/subscriptions/11111111-2222-3333-4444-555555555555/resourceGroups/rg-session-hosts"),
		LinkedNetworkID: types.StringValue("not-a-subnet-id"),
	}

	var diags diag.Diagnostics
	_ = expandHostPoolVMTemplateTerraform(model, &diags)
	if !diags.HasError() {
		t.Fatalf("expected diagnostics for invalid linked_network_id")
	}
}

func TestExpandHostPoolVMTemplateRejectsInvalidResourceGroupID(t *testing.T) {
	model := hostPoolVMTemplateTerraformModel{
		ResourceGroupID: types.StringValue("not-a-resource-group-id"),
		LinkedNetworkID: types.StringValue("/subscriptions/11111111-2222-3333-4444-555555555555/resourceGroups/rg-network/providers/Microsoft.Network/virtualNetworks/vnet/subnets/default"),
	}

	var diags diag.Diagnostics
	_ = expandHostPoolVMTemplateTerraform(model, &diags)
	if !diags.HasError() {
		t.Fatalf("expected diagnostics for invalid vm_template.resource_group_id")
	}
}

func TestExpandHostPoolWorkspaceRequiresIdentity(t *testing.T) {
	var diags diag.Diagnostics
	_ = expandHostPoolWorkspaceTerraform(hostPoolWorkspaceTerraformModel{}, &diags)
	if !diags.HasError() {
		t.Fatalf("expected diagnostics when workspace identity is missing")
	}
}

func TestExpandHostPoolFSLogixRequiresProfileWhenEnabled(t *testing.T) {
	ctx := context.Background()
	input := mustObject(t, ctx, hostPoolFSLogixAttrTypes(), hostPoolFSLogixTerraformModel{
		Enabled: types.BoolValue(true),
		ID:      types.StringNull(),
	})

	var diags diag.Diagnostics
	_ = expandHostPoolFSLogixTerraform(ctx, input, &diags)
	if !diags.HasError() {
		t.Fatalf("expected diagnostics when FSLogix is enabled without id")
	}
}

func TestExpandHostPoolFSLogixMapsExplicitDisable(t *testing.T) {
	ctx := context.Background()
	input := mustObject(t, ctx, hostPoolFSLogixAttrTypes(), hostPoolFSLogixTerraformModel{
		Enabled: types.BoolValue(false),
		ID:      types.StringNull(),
	})

	var diags diag.Diagnostics
	cfg := expandHostPoolFSLogixTerraform(ctx, input, &diags)
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %#v", diags)
	}
	if !cfg.Configured || cfg.Enabled || cfg.PredefinedProfileID != nil {
		t.Fatalf("expected explicit disabled FSLogix config, got %#v", cfg)
	}

	update := expandHostPoolFSLogixUpdate(cfg)
	if update.Enable {
		t.Fatalf("expected FSLogix update request to disable FSLogix")
	}
	if _, ok := update.Type.Get(); ok {
		t.Fatalf("expected disabled FSLogix update to omit type")
	}
	if _, ok := update.PredefinedConfigId.Get(); ok {
		t.Fatalf("expected disabled FSLogix update to omit predefined config ID")
	}
}

func TestExpandHostPoolCreateIncludesExplicitFSLogixDisable(t *testing.T) {
	request, err := expandHostPoolCreate(hostPoolBaseSpec{
		ID: azureHostPoolID{
			SubscriptionID: "11111111-2222-3333-4444-555555555555",
			ResourceGroup:  "rg-host",
			Name:           "hp-static",
		},
		WorkspaceID: azureWorkspaceID{
			SubscriptionID: "aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee",
			ResourceGroup:  "rg-workspace",
			Name:           "workspace-main",
		},
		Description:      "Host pool",
		FriendlyName:     "Friendly",
		HostPoolType:     hostPoolTypePooled,
		AppGroupType:     hostPoolAppGroupTypeDesktop,
		LoadBalancerType: string(nmeapi.HostLoadBalancingEnumBreadthFirst),
		MaxSessionLimit:  ptr[int32](10),
		ValidationEnv:    false,
		FSLogix:          hostPoolFSLogixConfig{Configured: true, Enabled: false},
	})
	if err != nil {
		t.Fatalf("unexpected create expansion error: %v", err)
	}

	fslogix, ok := request.FsLogix.Get()
	if !ok {
		t.Fatalf("expected create request to include explicit disabled FSLogix config")
	}
	if fslogix.Enable {
		t.Fatalf("expected create request FSLogix config to disable FSLogix")
	}
}

func TestExpandHostPoolCreateBuildsPooledParams(t *testing.T) {
	request, err := expandHostPoolCreate(validHostPoolBaseSpec(hostPoolTypePooled, nil, string(nmeapi.HostLoadBalancingEnumBreadthFirst), 1))
	if err != nil {
		t.Fatalf("unexpected create expansion error: %v", err)
	}
	pooled, ok := request.PooledParams.Get()
	if !ok {
		t.Fatalf("expected pooled params")
	}
	if !pooled.IsSingleUser {
		t.Fatalf("expected max_session_limit 1 to set pooled is_single_user")
	}
	if isDesktop, ok := pooled.IsDesktop.Get(); !ok || !isDesktop {
		t.Fatalf("expected Desktop app group to set pooled is_desktop")
	}
	if _, ok := request.PersonalParams.Get(); ok {
		t.Fatalf("expected personal params to be omitted for pooled host pool")
	}
}

func TestExpandHostPoolCreateBuildsPersonalParams(t *testing.T) {
	assignmentType := string(nmeapi.PersonalHostPoolAssignmentTypeDirect)
	request, err := expandHostPoolCreate(validHostPoolBaseSpec(hostPoolTypePersonal, &assignmentType, string(nmeapi.HostLoadBalancingEnumMultiplePersistent), 1))
	if err != nil {
		t.Fatalf("unexpected create expansion error: %v", err)
	}
	personal, ok := request.PersonalParams.Get()
	if !ok {
		t.Fatalf("expected personal params")
	}
	if personal.AssignmentType != nmeapi.PersonalHostPoolAssignmentTypeDirect {
		t.Fatalf("expected assignment type to map")
	}
	if multiple, ok := personal.MultiplePersistent.Get(); !ok || !multiple {
		t.Fatalf("expected MultiplePersistent load balancing to set multiplePersistent")
	}
	if _, ok := request.PooledParams.Get(); ok {
		t.Fatalf("expected pooled params to be omitted for personal host pool")
	}
}

func TestFlattenHostPoolFSLogixUsesAPIEnableFlag(t *testing.T) {
	cfg := flattenHostPoolFSLogix(&nmeapi.HostPoolFsLogixConfig{
		Enable: true,
		Type:   nmeapi.FsLogixConfigTypeDefault,
	})

	if !cfg.Configured || !cfg.Enabled {
		t.Fatalf("expected API enable flag to mark FSLogix enabled, got %#v", cfg)
	}
	if cfg.PredefinedProfileID != nil {
		t.Fatalf("expected non-predefined FSLogix config to omit predefined profile ID")
	}
	if sameFSLogixConfig(cfg, hostPoolFSLogixConfig{Configured: true, Enabled: false}) {
		t.Fatalf("expected enabled remote FSLogix config to differ from explicit disabled desired config")
	}
}

func TestValidateHostPoolFSLogixConfig(t *testing.T) {
	ctx := context.Background()

	disabledWithID := mustObject(t, ctx, hostPoolFSLogixAttrTypes(), hostPoolFSLogixTerraformModel{
		Enabled: types.BoolValue(false),
		ID:      types.StringValue("173"),
	})
	disabledWithUnknownID := mustObject(t, ctx, hostPoolFSLogixAttrTypes(), hostPoolFSLogixTerraformModel{
		Enabled: types.BoolValue(false),
		ID:      types.StringUnknown(),
	})
	disabledWithoutID := mustObject(t, ctx, hostPoolFSLogixAttrTypes(), hostPoolFSLogixTerraformModel{
		Enabled: types.BoolValue(false),
		ID:      types.StringNull(),
	})
	enabledWithID := mustObject(t, ctx, hostPoolFSLogixAttrTypes(), hostPoolFSLogixTerraformModel{
		Enabled: types.BoolValue(true),
		ID:      types.StringValue("173"),
	})
	enabledWithoutID := mustObject(t, ctx, hostPoolFSLogixAttrTypes(), hostPoolFSLogixTerraformModel{
		Enabled: types.BoolValue(true),
		ID:      types.StringNull(),
	})

	cases := []struct {
		name      string
		fslogix   types.Object
		wantError bool
	}{
		{name: "disabled with id is rejected", fslogix: disabledWithID, wantError: true},
		{name: "disabled with unknown id is rejected", fslogix: disabledWithUnknownID, wantError: true},
		{name: "disabled without id is allowed", fslogix: disabledWithoutID, wantError: false},
		{name: "enabled with id is allowed", fslogix: enabledWithID, wantError: false},
		{name: "enabled without id is rejected", fslogix: enabledWithoutID, wantError: true},
		{name: "null block is allowed", fslogix: types.ObjectNull(hostPoolFSLogixAttrTypes()), wantError: false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var diags diag.Diagnostics
			validateHostPoolFSLogixConfig(ctx, tc.fslogix, &diags)
			if tc.wantError && !diags.HasError() {
				t.Fatalf("expected a validation error, got none")
			}
			if !tc.wantError && diags.HasError() {
				t.Fatalf("expected no validation error, got %#v", diags)
			}
		})
	}
}

func TestFlattenHostPoolVMDeploymentMapsDedicatedHostStrings(t *testing.T) {
	groupID := "/subscriptions/11111111-2222-3333-4444-555555555555/resourceGroups/rg/providers/Microsoft.Compute/hostGroups/group"
	hostID := groupID + "/hosts/host"

	cfg := flattenHostPoolVMDeployment(&nmeapi.HostPoolVmDeployment{
		DedicatedHostGroupId: nmeapi.NewOptNilString(groupID),
		DedicatedHostId:      nmeapi.NewOptNilString(hostID),
	})

	if cfg.DedicatedHostGroupID == nil || *cfg.DedicatedHostGroupID != groupID {
		t.Fatalf("expected dedicated host group ID to flatten, got %#v", cfg.DedicatedHostGroupID)
	}
	if cfg.DedicatedHostID == nil || *cfg.DedicatedHostID != hostID {
		t.Fatalf("expected dedicated host ID to flatten, got %#v", cfg.DedicatedHostID)
	}
}

func TestHostPoolAutoScaleAssignmentsIgnoreOtherTargets(t *testing.T) {
	id := azureHostPoolID{SubscriptionID: "11111111-2222-3333-4444-555555555555", ResourceGroup: "rg", Name: "pool"}
	client := newTestGeneratedClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/v1/auto-scale-profile":
			fmt.Fprint(w, `[{"id":7,"name":"profile","mode":"Default"}]`)
		case "/api/v1/auto-scale-profile/7/assignments":
			fmt.Fprintf(w, `[
					{"id":1,"profileId":7,"type":"Primary"},
					{"id":2,"profileId":7,"type":"Primary","hostPoolId":null},
					{"id":3,"profileId":7,"type":"Primary","globalPoolId":50},
					{"id":4,"profileId":7,"type":"Primary","globalPoolGroupId":60},
					{"id":5,"profileId":7,"type":"Primary","hostPoolId":"unrelated"},
					{"id":6,"profileId":7,"type":"Secondary","hostPoolId":%q},
					{"id":7,"profileId":7,"type":"Primary","hostPoolId":%q}
				]`, id.String(), strings.ToUpper(id.String()))
		default:
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
			http.Error(w, "unexpected request", http.StatusBadRequest)
		}
	})
	assignments, err := newHostPoolAPI(client).autoScaleAssignmentsForHostPool(context.Background(), id)
	if err != nil {
		t.Fatal(err)
	}
	if len(assignments) != 1 || assignments[0].ID != 7 {
		t.Fatalf("expected only the matching primary ARM target, got %#v", assignments)
	}
}

const hostPoolVMDeploymentResponseJSON = `{
	"alwaysPromptForPassword":false,"securityType":"TrustedLaunch","secureBootEnabled":true,
	"vTpmEnabled":true,"integrityMonitoring":false,"useDedicatedHosts":false,
	"dedicatedHostGroupId":null,"dedicatedHostId":null,"encryptionAtHost":false,
	"confidentialDiskEncryption":false,"diskEncryptionSetsIds":[],"bootDiagEnabled":true,
	"bootDiagStorageAccountsIds":[],"watermarking":{"enabled":false,"scale":0,"opacity":0,"widthFactor":0,"heightFactor":0},
	"runAppPolicies":false,"capacityReservationGroupsIds":[],"patchOrchestration":"Default",
	"enableHEVC":true,"enableAppvClientService":false,"isAcceleratedNetworkingEnabled":true,
	"forceVMRestart":false,"enableTimezoneRedirection":true,"vmTimezone":"Pacific Standard Time",
	"installGPUDrivers":true,"useAvailabilityZones":false,"shadowUserAssignments":[],
	"isShadowUsersEnabled":false,"enableVmDeallocation":true,"installCertificates":false,
	"scriptedActions":{"onCreate":{"enabled":false,"scriptedActions":[],"activeDirectoryId":null,"onFailure":null},
	"onStart":{"enabled":false,"scriptedActions":[],"activeDirectoryId":null,"onFailure":"None"},
	"onStop":{"enabled":false,"scriptedActions":[],"activeDirectoryId":null,"onFailure":null},
	"onRemove":{"enabled":false,"scriptedActions":[],"activeDirectoryId":null,"onFailure":null},
	"onHostCreate":{"enabled":false,"scriptedActions":[],"activeDirectoryId":null,"onFailure":null}},
	"rdpShortpath":"DoNothing","complianceEnforcement":"None","complianceTimeout":null,
	"entraIdGroups":[],"entraDeviceTimeoutInMinutes":30,"preferredDiskControllerType":"NVMe",
	"proximityPlacementGroupIds":[],"applicationSecurityGroupIds":[],"userAssignedIdentityIds":[]
}`

func TestHostPoolVMDeploymentNullableResponses(t *testing.T) {
	id := azureHostPoolID{SubscriptionID: "11111111-2222-3333-4444-555555555555", ResourceGroup: "rg", Name: "pool"}
	for _, method := range []string{http.MethodGet, http.MethodPatch} {
		t.Run(method, func(t *testing.T) {
			client := newTestGeneratedClient(t, func(w http.ResponseWriter, r *http.Request) {
				if r.Method != method {
					t.Errorf("expected %s, got %s", method, r.Method)
				}
				w.Header().Set("Content-Type", "application/json")
				fmt.Fprint(w, hostPoolVMDeploymentResponseJSON)
			})
			var resp *nmeapi.HostPoolVmDeployment
			var err error
			if method == http.MethodGet {
				resp, err = client.NmeHostPoolVmDeploymentPropertiesGet(context.Background(), hostPoolVMDeploymentGetParams(id))
			} else {
				resp, err = client.NmeHostPoolVmDeploymentPropertiesUpdate(context.Background(),
					expandHostPoolVMDeploymentUpdate(&hostPoolVMDeploymentConfig{UseDedicatedHosts: ptr(false)}),
					hostPoolVMDeploymentUpdateParams(id))
			}
			if err != nil {
				t.Fatalf("expected nullable response to decode, got %v", err)
			}
			cfg := flattenHostPoolVMDeployment(resp)
			if cfg.UseDedicatedHosts == nil || *cfg.UseDedicatedHosts || cfg.DedicatedHostGroupID != nil || cfg.DedicatedHostID != nil {
				t.Fatalf("expected disabled dedicated hosts with null IDs, got %#v", cfg)
			}
		})
	}
}

func TestFlattenHostPoolVMDeploymentNullableFields(t *testing.T) {
	tests := []struct {
		name     string
		fields   string
		wantBool *bool
		wantID   *string
		wantList []string
		wantMark *hostPoolWatermarkingConfig
	}{
		{name: "omitted", fields: `{}`},
		{name: "null", fields: `{
			"alwaysPromptForPassword":null,"secureBootEnabled":null,"vTpmEnabled":null,
			"integrityMonitoring":null,"useDedicatedHosts":null,"runAppPolicies":null,"enableHEVC":null,
			"dedicatedHostGroupId":null,"dedicatedHostId":null,"diskEncryptionSetsIds":null,
			"bootDiagStorageAccountsIds":null,"capacityReservationGroupsIds":null,"watermarking":null
		}`},
		{name: "false and empty", fields: `{
			"alwaysPromptForPassword":false,"secureBootEnabled":false,"vTpmEnabled":false,
			"integrityMonitoring":false,"useDedicatedHosts":false,"runAppPolicies":false,"enableHEVC":false,
			"dedicatedHostGroupId":"","dedicatedHostId":"","diskEncryptionSetsIds":[],
			"bootDiagStorageAccountsIds":[],"capacityReservationGroupsIds":[],
			"watermarking":{"enabled":false,"scale":0,"opacity":0,"widthFactor":0,"heightFactor":0}
		}`, wantBool: ptr(false), wantID: ptr(""), wantList: []string{},
			wantMark: &hostPoolWatermarkingConfig{Enabled: ptr(false), Scale: ptr(int32(0)), Opacity: ptr(int32(0)), WidthFactor: ptr(int32(0)), HeightFactor: ptr(int32(0))}},
		{name: "populated", fields: `{
			"alwaysPromptForPassword":true,"secureBootEnabled":true,"vTpmEnabled":true,
			"integrityMonitoring":true,"useDedicatedHosts":true,"runAppPolicies":true,"enableHEVC":true,
			"dedicatedHostGroupId":"id","dedicatedHostId":"id","diskEncryptionSetsIds":["id"],
			"bootDiagStorageAccountsIds":["id"],"capacityReservationGroupsIds":["id"],
			"watermarking":{"enabled":true,"scale":1,"opacity":20,"widthFactor":30,"heightFactor":40}
		}`, wantBool: ptr(true), wantID: ptr("id"), wantList: []string{"id"},
			wantMark: &hostPoolWatermarkingConfig{Enabled: ptr(true), Scale: ptr(int32(1)), Opacity: ptr(int32(20)), WidthFactor: ptr(int32(30)), HeightFactor: ptr(int32(40))}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var payload, fields map[string]json.RawMessage
			if err := json.Unmarshal([]byte(hostPoolVMDeploymentResponseJSON), &payload); err != nil {
				t.Fatal(err)
			}
			for _, field := range []string{
				"alwaysPromptForPassword", "secureBootEnabled", "vTpmEnabled", "integrityMonitoring",
				"useDedicatedHosts", "runAppPolicies", "enableHEVC", "dedicatedHostGroupId", "dedicatedHostId",
				"diskEncryptionSetsIds", "bootDiagStorageAccountsIds", "capacityReservationGroupsIds", "watermarking",
			} {
				delete(payload, field)
			}
			if err := json.Unmarshal([]byte(tc.fields), &fields); err != nil {
				t.Fatal(err)
			}
			for field, value := range fields {
				payload[field] = value
			}
			data, err := json.Marshal(payload)
			if err != nil {
				t.Fatal(err)
			}
			var resp nmeapi.HostPoolVmDeployment
			if err := json.Unmarshal(data, &resp); err != nil {
				t.Fatal(err)
			}
			cfg := flattenHostPoolVMDeployment(&resp)
			for name, value := range map[string]*bool{
				"alwaysPromptForPassword": cfg.AlwaysPromptForPassword, "secureBootEnabled": cfg.SecureBootEnabled,
				"vTpmEnabled": cfg.VTpmEnabled, "integrityMonitoring": cfg.IntegrityMonitoring,
				"useDedicatedHosts": cfg.UseDedicatedHosts, "runAppPolicies": cfg.RunAppPolicies, "enableHEVC": cfg.EnableHEVC,
			} {
				if !reflect.DeepEqual(value, tc.wantBool) {
					t.Errorf("%s: got %v, want %v", name, value, tc.wantBool)
				}
			}
			if !reflect.DeepEqual(cfg.DedicatedHostGroupID, tc.wantID) || !reflect.DeepEqual(cfg.DedicatedHostID, tc.wantID) {
				t.Errorf("unexpected dedicated-host IDs: %v, %v", cfg.DedicatedHostGroupID, cfg.DedicatedHostID)
			}
			for name, value := range map[string][]string{
				"diskEncryptionSetsIds": cfg.DiskEncryptionSetIDs, "bootDiagStorageAccountsIds": cfg.BootDiagnosticsStorageIDs,
				"capacityReservationGroupsIds": cfg.CapacityReservationGroupIDs,
			} {
				if !reflect.DeepEqual(value, tc.wantList) {
					t.Errorf("%s: got %#v, want %#v", name, value, tc.wantList)
				}
			}
			if !reflect.DeepEqual(cfg.Watermarking, tc.wantMark) {
				t.Errorf("unexpected watermarking: got %#v, want %#v", cfg.Watermarking, tc.wantMark)
			}
		})
	}
}

func TestHostPoolVMDeploymentResponseErrorsAreSurfaced(t *testing.T) {
	client := newTestGeneratedClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, strings.Replace(hostPoolVMDeploymentResponseJSON, `"dedicatedHostGroupId":null`, `"dedicatedHostGroupId":123`, 1))
	})
	_, err := client.NmeHostPoolVmDeploymentPropertiesGet(context.Background(), nmeapi.NmeHostPoolVmDeploymentPropertiesGetParams{
		SubscriptionId: "11111111-2222-3333-4444-555555555555", ResourceGroup: "rg", HostPoolName: "pool",
	})
	if err == nil || !strings.Contains(err.Error(), "dedicatedHostGroupId") {
		t.Fatalf("expected an explicit malformed response error, got %v", err)
	}
}

func TestExpandHostPoolAutoScaleRejectsInvalidProfileID(t *testing.T) {
	model := hostPoolAutoScaleTerraformModel{
		Enabled:    types.BoolValue(true),
		ProfileID:  types.StringValue("not-a-number"),
		TimezoneID: types.StringValue("Pacific Standard Time"),
	}

	var diags diag.Diagnostics
	_ = expandHostPoolAutoScaleTerraform(model, &diags)
	if !diags.HasError() {
		t.Fatalf("expected diagnostics for invalid auto-scale profile_id")
	}
}

func TestDynamicPoolConfigurationDefaultsReImageUsedHostsMode(t *testing.T) {
	config, err := dynamicPoolConfigurationFromProfile(nmeapi.AutoScaleProfile{
		ID:      56,
		Mode:    nmeapi.ScalingModeEnumDefault,
		Default: nmeapi.NewOptNilAutoScaleDefaultConfiguration(nmeapi.AutoScaleDefaultConfiguration{}),
	}, hostPoolAutoScaleConfig{}, true)
	if err != nil {
		t.Fatalf("unexpected error building dynamic pool configuration: %v", err)
	}

	if config.ReImageUsedHostsMode != nmeapi.ReImageUsedHostsModeDisabled {
		t.Fatalf("expected reImageUsedHostsMode to default to Disabled, got %q", config.ReImageUsedHostsMode)
	}
	if err := config.ReImageUsedHostsMode.Validate(); err != nil {
		t.Fatalf("expected reImageUsedHostsMode to be valid: %v", err)
	}
}

func TestHostPoolCreateCleanupErrorReportsCleanedUpHostPool(t *testing.T) {
	createErr := errors.New("auto-scale set failed")
	id := azureHostPoolID{SubscriptionID: "11111111-2222-3333-4444-555555555555", ResourceGroup: "rg-host", Name: "hp-dynamic"}

	err := hostPoolCreateCleanupError(id, "set dynamic host pool auto-scale configuration", createErr, nil)
	if !errors.Is(err, createErr) {
		t.Fatalf("expected cleanup error to wrap original create error")
	}
	if !strings.Contains(err.Error(), "cleaned up partially created host pool") {
		t.Fatalf("expected cleanup success message, got %q", err.Error())
	}
	if !strings.Contains(err.Error(), id.String()) {
		t.Fatalf("expected error to include host pool ID, got %q", err.Error())
	}
}

func TestHostPoolCreateCleanupErrorReportsManualRecoveryID(t *testing.T) {
	createErr := errors.New("auto-scale set failed")
	cleanupErr := errors.New("delete failed")
	id := azureHostPoolID{SubscriptionID: "11111111-2222-3333-4444-555555555555", ResourceGroup: "rg-host", Name: "hp-dynamic"}

	err := hostPoolCreateCleanupError(id, "set dynamic host pool auto-scale configuration", createErr, cleanupErr)
	if !errors.Is(err, createErr) {
		t.Fatalf("expected cleanup error to wrap original create error")
	}
	if !strings.Contains(err.Error(), "failed to clean up partially created host pool") {
		t.Fatalf("expected cleanup failure message, got %q", err.Error())
	}
	if !strings.Contains(err.Error(), "Import ID for manual recovery: "+id.String()) {
		t.Fatalf("expected error to include import ID, got %q", err.Error())
	}
}

func TestFlattenStaticHostPoolPreservesCreateOnlyFields(t *testing.T) {
	ctx := context.Background()
	prior := staticHostPoolModel{
		Workspace: hostPoolWorkspaceTerraformModel{
			ID: types.StringValue("/subscriptions/aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee/resourceGroups/rg-workspace/providers/Microsoft.DesktopVirtualization/workspaces/workspace-main"),
		},
		Description:      types.StringValue("keep me"),
		FriendlyName:     types.StringValue("keep friendly"),
		HostPoolType:     types.StringValue("Pooled"),
		AppGroupType:     types.StringValue("Desktop"),
		LoadBalancerType: types.StringValue("BreadthFirst"),
		AssignmentType:   types.StringNull(),
		MaxSessionLimit:  types.Int64Value(10),
		ValidationEnv:    types.BoolValue(false),
		Tags:             mustStringMap(t, ctx, map[string]string{"env": "test"}),
		AppGroupName:     types.StringValue("desktop-app-group"),
	}
	profileID := int32(12)
	apiState := &hostPoolState{
		ID: azureHostPoolID{
			SubscriptionID: "11111111-2222-3333-4444-555555555555",
			ResourceGroup:  "rg-host",
			Name:           "hp-static",
		},
		AD: hostPoolADConfig{PredefinedProfileID: &profileID},
	}

	var diags diag.Diagnostics
	state := flattenStaticHostPoolModel(ctx, apiState, prior, &diags)
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %#v", diags)
	}
	if state.Description.ValueString() != "keep me" || state.AppGroupName.ValueString() != "desktop-app-group" {
		t.Fatalf("expected create-only strings to be preserved")
	}
	if state.HostPoolType.ValueString() != "Pooled" || state.AppGroupType.ValueString() != "Desktop" || state.LoadBalancerType.ValueString() != "BreadthFirst" {
		t.Fatalf("expected preserved host pool shape fields")
	}
	if state.Workspace.ID.ValueString() != "/subscriptions/aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee/resourceGroups/rg-workspace/providers/Microsoft.DesktopVirtualization/workspaces/workspace-main" {
		t.Fatalf("expected workspace to be preserved")
	}
	if state.ActiveDirectory.IsNull() {
		t.Fatalf("expected AD object to be flattened")
	}
}

func TestFlattenHostPoolVMTemplateMapsLinkedNetworkID(t *testing.T) {
	prior := hostPoolVMTemplateTerraformModel{}
	flattened := flattenHostPoolVMTemplateTerraform(hostPoolVMTemplate{
		NetworkID: "/subscriptions/11111111-2222-3333-4444-555555555555/resourceGroups/rg-network/providers/Microsoft.Network/virtualNetworks/vnet",
		Subnet:    "default",
	}, prior)

	if flattened.LinkedNetworkID.ValueString() != "/subscriptions/11111111-2222-3333-4444-555555555555/resourceGroups/rg-network/providers/Microsoft.Network/virtualNetworks/vnet/subnets/default" {
		t.Fatalf("expected linked_network_id to be derived from API vm template state")
	}
}

func TestFlattenHostPoolVMTemplatePreservesPriorLinkedNetworkIDOnInvalidNetworkID(t *testing.T) {
	prior := hostPoolVMTemplateTerraformModel{
		LinkedNetworkID: types.StringValue("/subscriptions/11111111-2222-3333-4444-555555555555/resourceGroups/rg-network/providers/Microsoft.Network/virtualNetworks/vnet/subnets/default"),
	}
	flattened := flattenHostPoolVMTemplateTerraform(hostPoolVMTemplate{
		NetworkID: "invalid-network-id",
		Subnet:    "default",
	}, prior)

	if flattened.LinkedNetworkID.ValueString() != prior.LinkedNetworkID.ValueString() {
		t.Fatalf("expected linked_network_id to preserve prior value when API network ID is invalid")
	}
}

func TestStaticHostPoolSchemaDescriptionAndTagsUpdatable(t *testing.T) {
	ctx := context.Background()

	r := NewStaticHostPoolResource()
	var resp resource.SchemaResponse
	r.Schema(ctx, resource.SchemaRequest{}, &resp)

	descAttr, ok := resp.Schema.Attributes["description"].(schema.StringAttribute)
	if !ok {
		t.Fatalf("expected description to be StringAttribute")
	}
	if stringPlanRequiresReplace(ctx, descAttr.PlanModifiers, "old", "new") {
		t.Fatalf("expected description to be updatable in place (no RequiresReplace)")
	}

	tagsAttr, ok := resp.Schema.Attributes["tags"].(schema.MapAttribute)
	if !ok {
		t.Fatalf("expected tags to be MapAttribute")
	}
	if len(tagsAttr.PlanModifiers) != 0 {
		t.Fatalf("expected tags to be updatable in place (no plan modifiers), got %d", len(tagsAttr.PlanModifiers))
	}
}

func TestExpandStaticHostPoolSpecMapsExtendedProperties(t *testing.T) {
	ctx := context.Background()
	model := staticHostPoolModel{
		ResourceGroupID: types.StringValue("/subscriptions/11111111-2222-3333-4444-555555555555/resourceGroups/rg-host"),
		Name:            types.StringValue("hp-static"),
		Workspace: hostPoolWorkspaceTerraformModel{
			ID: types.StringValue("/subscriptions/aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee/resourceGroups/rg-workspace/providers/Microsoft.DesktopVirtualization/workspaces/workspace-main"),
		},
		Description:      types.StringValue("Static host pool"),
		FriendlyName:     types.StringValue("Friendly"),
		HostPoolType:     types.StringValue("Pooled"),
		AppGroupType:     types.StringValue("Desktop"),
		LoadBalancerType: types.StringValue("BreadthFirst"),
		AssignmentType:   types.StringNull(),
		MaxSessionLimit:  types.Int64Value(10),
		ValidationEnv:    types.BoolValue(false),
		StartVMOnConnect: types.BoolValue(true),
		AgentUpdate: mustObject(t, ctx, hostPoolAgentUpdateAttrTypes(), hostPoolAgentUpdateTerraformModel{
			TimeZone:                        types.StringValue("Pacific Standard Time"),
			Type:                            types.StringValue("Scheduled"),
			UseSessionHostLocalTime:         types.BoolValue(true),
			PowerOnHostsInMaintenanceWindow: types.BoolValue(false),
			ExcludeDrainModeHosts:           types.BoolValue(false),
			PrimaryWindow: mustObject(t, ctx, hostPoolAgentWindowAttrTypes(), hostPoolAgentWindowTerraformModel{
				DayOfWeek: types.Int64Value(0),
				Hour:      types.Int64Value(2),
			}),
			SecondaryWindow: types.ObjectNull(hostPoolAgentWindowAttrTypes()),
		}),
		ActiveDirectory: types.ObjectNull(hostPoolADAttrTypes()),
		FSLogix:         types.ObjectNull(hostPoolFSLogixAttrTypes()),
		SessionTimeout: mustObject(t, ctx, hostPoolSessionTimeoutAttrTypes(), hostPoolSessionTimeoutTerraformModel{
			Enabled:                  types.BoolValue(true),
			MaxIdleTime:              types.Int64Value(30),
			MaxConnectionTime:        types.Int64Value(0),
			MaxDisconnectionTime:     types.Int64Value(-1),
			FresetBroken:             types.Int64Null(),
			RemoteAppLogoffTimeLimit: types.Int64Null(),
		}),
		Tracking: mustObject(t, ctx, hostPoolTrackingAttrTypes(), hostPoolTrackingTerraformModel{
			CPUUsage:              types.BoolValue(true),
			RAMUsage:              types.BoolValue(false),
			AverageActiveSessions: types.BoolNull(),
			UsageViaLogAnalytics:  types.BoolNull(),
		}),
		Backup: mustObject(t, ctx, hostPoolBackupAttrTypes(), hostPoolBackupTerraformModel{
			Mode:     types.StringValue("TurnOn"),
			PolicyID: types.StringValue("policy-1"),
		}),
		ConsoleConnect: mustObject(t, ctx, hostPoolConsoleConnectAttrTypes(), hostPoolConsoleConnectTerraformModel{
			Enabled: types.BoolValue(true),
			Region:  types.StringValue("US"),
		}),
	}

	var diags diag.Diagnostics
	spec := expandStaticHostPoolSpec(ctx, model, &diags)
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %#v", diags)
	}

	if spec.Base.SessionTimeout == nil || !spec.Base.SessionTimeout.Enabled {
		t.Fatalf("expected session timeout to map")
	}
	if spec.Base.SessionTimeout.MaxConnectionTime == nil || *spec.Base.SessionTimeout.MaxConnectionTime != 0 {
		t.Fatalf("expected max_connection_time 0 to map (never)")
	}
	if spec.Base.SessionTimeout.MaxDisconnectionTime == nil || *spec.Base.SessionTimeout.MaxDisconnectionTime != -1 {
		t.Fatalf("expected max_disconnection_time -1 to map (disabled)")
	}
	if spec.Base.SessionTimeout.FresetBroken != nil {
		t.Fatalf("expected unset freset_broken to stay nil")
	}
	if spec.Base.Tracking == nil || spec.Base.Tracking.CPUUsage == nil || !*spec.Base.Tracking.CPUUsage {
		t.Fatalf("expected tracking cpu_usage to map")
	}
	if spec.Base.Tracking.AverageActiveSessions != nil {
		t.Fatalf("expected unset average_active_sessions to stay nil")
	}
	if spec.Base.Backup == nil || spec.Base.Backup.Mode != "TurnOn" || spec.Base.Backup.PolicyID != "policy-1" {
		t.Fatalf("expected backup to map: %#v", spec.Base.Backup)
	}
	if spec.Base.ConsoleConnect == nil || !spec.Base.ConsoleConnect.Enabled || spec.Base.ConsoleConnect.Region != "US" {
		t.Fatalf("expected console connect to map")
	}
	if spec.Base.FriendlyName != "Friendly" || spec.Base.MaxSessionLimit == nil || *spec.Base.MaxSessionLimit != 10 || spec.Base.LoadBalancerType != "BreadthFirst" {
		t.Fatalf("expected root avd properties to map: %#v", spec.Base)
	}
	if spec.Base.AssignmentType != nil {
		t.Fatalf("expected unset assignment_type to stay nil")
	}
	if spec.Base.AgentUpdate == nil || spec.Base.AgentUpdate.Type != "Scheduled" {
		t.Fatalf("expected agent update to map")
	}
	if spec.Base.AgentUpdate.UseSessionHostLocalTime == nil || !*spec.Base.AgentUpdate.UseSessionHostLocalTime {
		t.Fatalf("expected agent update use_session_host_local_time to map true")
	}
	if spec.Base.AgentUpdate.PrimaryWindow == nil || spec.Base.AgentUpdate.PrimaryWindow.Hour != 2 {
		t.Fatalf("expected primary maintenance window to map")
	}
	if spec.Base.AgentUpdate.SecondaryWindow != nil {
		t.Fatalf("expected unset secondary window to stay nil")
	}
}

func TestValidateHostPoolShapeRejectsInvalidCombinations(t *testing.T) {
	var personalDiags diag.Diagnostics
	validateHostPoolShape(hostPoolBaseTerraformModel{
		HostPoolType:     types.StringValue("Personal"),
		AppGroupType:     types.StringValue("RemoteApp"),
		LoadBalancerType: types.StringValue("BreadthFirst"),
		AssignmentType:   types.StringNull(),
	}, &personalDiags)
	if !personalDiags.HasError() {
		t.Fatalf("expected diagnostics for invalid personal host pool shape")
	}

	var pooledDiags diag.Diagnostics
	validateHostPoolShape(hostPoolBaseTerraformModel{
		HostPoolType:     types.StringValue("Pooled"),
		AppGroupType:     types.StringValue("Desktop"),
		LoadBalancerType: types.StringValue("Persistent"),
		AssignmentType:   types.StringValue("Direct"),
	}, &pooledDiags)
	if !pooledDiags.HasError() {
		t.Fatalf("expected diagnostics for invalid pooled host pool shape")
	}

	var multiPersistDiags diag.Diagnostics
	validateHostPoolShape(hostPoolBaseTerraformModel{
		HostPoolType:     types.StringValue("Personal"),
		AppGroupType:     types.StringValue("Desktop"),
		LoadBalancerType: types.StringValue("MultiplePersistent"),
		AssignmentType:   types.StringValue("Automatic"),
	}, &multiPersistDiags)
	if !multiPersistDiags.HasError() {
		t.Fatalf("expected error for MultiplePersistent + Automatic combination")
	}
}

func TestValidateHostPoolMaxSessionLimitConfigRejectsPersonalValue(t *testing.T) {
	var diags diag.Diagnostics
	validateHostPoolMaxSessionLimitConfig(hostPoolBaseTerraformModel{
		HostPoolType:    types.StringValue("Personal"),
		MaxSessionLimit: types.Int64Value(10),
	}, &diags)
	if !diags.HasError() {
		t.Fatalf("expected personal host pool max_session_limit config to be rejected")
	}
}

func TestValidateHostPoolMaxSessionLimitConfigAllowsOmittedPersonalValue(t *testing.T) {
	testCases := []types.Int64{types.Int64Null(), types.Int64Unknown()}
	for _, maxSessionLimit := range testCases {
		var diags diag.Diagnostics
		validateHostPoolMaxSessionLimitConfig(hostPoolBaseTerraformModel{
			HostPoolType:    types.StringValue("Personal"),
			MaxSessionLimit: maxSessionLimit,
		}, &diags)
		if diags.HasError() {
			t.Fatalf("expected omitted or computed max_session_limit to be accepted, got %#v", diags)
		}
	}
}

func TestValidateHostPoolShapeAcceptsValidCombinations(t *testing.T) {
	testCases := []hostPoolBaseTerraformModel{
		{
			HostPoolType:     types.StringValue("Personal"),
			AppGroupType:     types.StringValue("Desktop"),
			LoadBalancerType: types.StringValue("Persistent"),
			AssignmentType:   types.StringValue("Direct"),
		},
		{
			HostPoolType:     types.StringValue("Pooled"),
			AppGroupType:     types.StringValue("RemoteApp"),
			LoadBalancerType: types.StringValue("BreadthFirst"),
			AssignmentType:   types.StringNull(),
		},
	}

	for _, testCase := range testCases {
		var diags diag.Diagnostics
		validateHostPoolShape(testCase, &diags)
		if diags.HasError() {
			t.Fatalf("expected no diagnostics for valid host pool shape, got %#v", diags)
		}
	}
}

func TestValidateHostPoolShapeSkipsUnknownDependentValues(t *testing.T) {
	var diags diag.Diagnostics
	validateHostPoolShape(hostPoolBaseTerraformModel{
		HostPoolType:     types.StringValue("Personal"),
		AppGroupType:     types.StringUnknown(),
		LoadBalancerType: types.StringUnknown(),
		AssignmentType:   types.StringUnknown(),
	}, &diags)

	if diags.HasError() {
		t.Fatalf("expected unknown values to defer cross-field validation, got %#v", diags)
	}
}

func TestValidateHostPoolShapeRequiresPersonalAssignmentWhenKnownMissing(t *testing.T) {
	var diags diag.Diagnostics
	validateHostPoolShape(hostPoolBaseTerraformModel{
		HostPoolType:     types.StringValue("Personal"),
		AppGroupType:     types.StringValue("Desktop"),
		LoadBalancerType: types.StringValue("Persistent"),
		AssignmentType:   types.StringNull(),
	}, &diags)

	if !diags.HasError() {
		t.Fatalf("expected missing assignment_type to be rejected for personal host pool")
	}
}

func TestHostPoolSessionTimeoutAPIRoundTrip(t *testing.T) {
	fresetBroken := int32(1)
	maxIdle := int32(0)
	maxDisconnect := int32(-1)
	cfg := &hostPoolSessionTimeoutConfig{
		Enabled:              true,
		FresetBroken:         &fresetBroken,
		MaxIdleTime:          &maxIdle,
		MaxDisconnectionTime: &maxDisconnect,
	}

	got := flattenHostPoolSessionTimeout(expandHostPoolSessionTimeout(cfg))
	if got == nil || !got.Enabled {
		t.Fatalf("expected enabled session timeout")
	}
	if got.FresetBroken == nil || *got.FresetBroken != 1 {
		t.Fatalf("expected freset_broken 1 to round-trip")
	}
	if got.MaxIdleTime == nil || *got.MaxIdleTime != 0 {
		t.Fatalf("expected max_idle_time 0 to round-trip")
	}
	if got.MaxDisconnectionTime == nil || *got.MaxDisconnectionTime != -1 {
		t.Fatalf("expected max_disconnection_time -1 to round-trip")
	}
	if got.MaxConnectionTime != nil || got.RemoteAppLogoffTimeLimit != nil {
		t.Fatalf("expected unset timers to stay nil")
	}
}

func TestHostPoolAVDPropertiesAPIRoundTrip(t *testing.T) {
	startVM := true
	spec := hostPoolBaseSpec{
		Description:      "host pool description",
		FriendlyName:     "Friendly",
		HostPoolType:     hostPoolTypePooled,
		AppGroupType:     hostPoolAppGroupTypeDesktop,
		LoadBalancerType: string(nmeapi.HostLoadBalancingEnumBreadthFirst),
		MaxSessionLimit:  ptr[int32](8),
		ValidationEnv:    true,
		StartVMOnConnect: &startVM,
		AgentUpdate: &hostPoolAgentUpdateConfig{
			TimeZone:                "UTC",
			Type:                    "Scheduled",
			UseSessionHostLocalTime: ptr(true),
			PrimaryWindow:           &hostPoolAgentWindow{DayOfWeek: 3, Hour: 5},
		},
	}

	request := expandHostPoolAVDProperties(spec)
	state := &hostPoolState{}
	flattenHostPoolAVDPropertiesIntoState(state, request)
	if state.FriendlyName != "Friendly" || state.LoadBalancerType != "BreadthFirst" {
		t.Fatalf("expected avd scalars to round-trip: %#v", state)
	}
	if state.MaxSessionLimit == nil || *state.MaxSessionLimit != 8 {
		t.Fatalf("expected max_session_limit to round-trip")
	}
	if state.AgentUpdate == nil || state.AgentUpdate.Type != "Scheduled" || state.AgentUpdate.TimeZone != "UTC" {
		t.Fatalf("expected agent update to round-trip: %#v", state.AgentUpdate)
	}
	if state.AgentUpdate.UseSessionHostLocalTime == nil || !*state.AgentUpdate.UseSessionHostLocalTime {
		t.Fatalf("expected agent update use_session_host_local_time to round-trip")
	}
	if state.AgentUpdate.PrimaryWindow == nil || state.AgentUpdate.PrimaryWindow.DayOfWeek != 3 || state.AgentUpdate.PrimaryWindow.Hour != 5 {
		t.Fatalf("expected primary window to round-trip")
	}
	if state.AgentUpdate.SecondaryWindow != nil {
		t.Fatalf("expected unset secondary window to stay nil")
	}
	if v, ok := request.Description.Get(); !ok || v != "host pool description" {
		t.Fatalf("expected description to be folded into the AVD properties request")
	}
}

func TestHostPoolAVDPropertiesOmitsMaxSessionLimitForPersonal(t *testing.T) {
	assignmentType := "Direct"
	spec := hostPoolBaseSpec{
		Description:      "host pool description",
		FriendlyName:     "Friendly",
		HostPoolType:     hostPoolTypePersonal,
		AppGroupType:     hostPoolAppGroupTypeDesktop,
		LoadBalancerType: string(nmeapi.HostLoadBalancingEnumPersistent),
		AssignmentType:   &assignmentType,
		MaxSessionLimit:  ptr[int32](8),
		ValidationEnv:    true,
	}

	request := expandHostPoolAVDProperties(spec)
	if _, ok := request.MaxSessionLimit.Get(); ok {
		t.Fatalf("expected personal host pool AVD properties request to omit max_session_limit")
	}
	if assignment, ok := request.AssignmentType.Get(); !ok || assignment != nmeapi.PersonalHostPoolAssignmentTypeDirect {
		t.Fatalf("expected personal assignment type to be included")
	}
}

func TestHostPoolScriptedActionsAssignmentAPIRoundTrip(t *testing.T) {
	request := expandHostPoolScriptedActionsAssignment(&hostPoolScriptedActionsConfig{ProfileID: 78})
	profileID, ok := request.ProfileId.Get()
	if !ok || profileID != 78 {
		t.Fatalf("expected profile_id to expand into assignment request")
	}
	if _, ok := request.Custom.Get(); ok {
		t.Fatalf("expected custom scripted actions to be omitted")
	}

	state := flattenHostPoolScriptedActions(request)
	if state == nil || state.ProfileID != 78 {
		t.Fatalf("expected profile_id to flatten from assignment response")
	}

	if got := flattenHostPoolScriptedActions(&nmeapi.HostPoolScriptedActionsAssignment{}); got != nil {
		t.Fatalf("expected assignment without profile_id to flatten to nil")
	}
}

func TestFlattenHostPoolScriptedActionsTerraformMapsProfileID(t *testing.T) {
	ctx := context.Background()
	var diags diag.Diagnostics

	value := flattenHostPoolScriptedActionsTerraform(ctx, &hostPoolScriptedActionsConfig{ProfileID: 78}, types.ObjectNull(hostPoolScriptedActionsAttrTypes()), &diags)
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %#v", diags)
	}
	if value.IsNull() {
		t.Fatalf("expected scripted_actions object")
	}
	var model hostPoolScriptedActionsTerraformModel
	if objectDiags := value.As(ctx, &model, basetypes.ObjectAsOptions{}); objectDiags.HasError() {
		t.Fatalf("unexpected object diagnostics: %#v", objectDiags)
	}
	if model.ProfileID.ValueString() != "78" {
		t.Fatalf("expected profile_id to flatten, got %q", model.ProfileID.ValueString())
	}
}

func TestFlattenSessionTimeoutNullWhenPriorNull(t *testing.T) {
	ctx := context.Background()
	var diags diag.Diagnostics
	result := flattenHostPoolSessionTimeoutTerraform(ctx, &hostPoolSessionTimeoutConfig{Enabled: true}, types.ObjectNull(hostPoolSessionTimeoutAttrTypes()), &diags)
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %#v", diags)
	}
	if !result.IsNull() {
		t.Fatalf("expected session timeout to stay null when not configured (prior null)")
	}
}

func TestHostPoolScalarFallbackConvertsUnknownToNull(t *testing.T) {
	if got := hostPoolStringFromPtr(nil, types.StringUnknown()); got.IsUnknown() || !got.IsNull() {
		t.Fatalf("expected unknown string fallback to become null, got %#v", got)
	}
	if got := hostPoolStringFromValue("", types.StringUnknown()); got.IsUnknown() || !got.IsNull() {
		t.Fatalf("expected unknown string fallback from value helper to become null, got %#v", got)
	}
	if got := hostPoolBoolFromPtr(nil, types.BoolUnknown()); got.IsUnknown() || !got.IsNull() {
		t.Fatalf("expected unknown bool fallback to become null, got %#v", got)
	}
	if got := hostPoolInt64FromPtr(nil, types.Int64Unknown()); got.IsUnknown() || !got.IsNull() {
		t.Fatalf("expected unknown int64 fallback to become null, got %#v", got)
	}
}

func stringPlanRequiresReplace(ctx context.Context, modifiers []planmodifier.String, stateValue, planValue string) bool {
	for _, modifier := range modifiers {
		resp := planmodifier.StringResponse{PlanValue: types.StringValue(planValue)}
		modifier.PlanModifyString(ctx, planmodifier.StringRequest{
			PlanValue:  types.StringValue(planValue),
			StateValue: types.StringValue(stateValue),
			Plan: tfsdk.Plan{
				Raw: tftypes.NewValue(tftypes.String, planValue),
			},
			State: tfsdk.State{
				Raw: tftypes.NewValue(tftypes.String, stateValue),
			},
		}, &resp)
		if resp.RequiresReplace {
			return true
		}
	}
	return false
}

func mustObject(t *testing.T, ctx context.Context, attrTypes map[string]attr.Type, value any) types.Object {
	t.Helper()
	objectValue, diags := types.ObjectValueFrom(ctx, attrTypes, value)
	if diags.HasError() {
		t.Fatalf("unexpected object diagnostics: %#v", diags)
	}
	return objectValue
}

func validHostPoolBaseSpec(hostPoolTypeValue hostPoolType, assignmentType *string, loadBalancerType string, maxSessionLimit int32) hostPoolBaseSpec {
	return hostPoolBaseSpec{
		ID: azureHostPoolID{
			SubscriptionID: "11111111-2222-3333-4444-555555555555",
			ResourceGroup:  "rg-host",
			Name:           "hp-static",
		},
		WorkspaceID: azureWorkspaceID{
			SubscriptionID: "aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee",
			ResourceGroup:  "rg-workspace",
			Name:           "workspace-main",
		},
		Description:      "Host pool",
		FriendlyName:     "Friendly",
		HostPoolType:     hostPoolTypeValue,
		AppGroupType:     hostPoolAppGroupTypeDesktop,
		LoadBalancerType: loadBalancerType,
		AssignmentType:   assignmentType,
		MaxSessionLimit:  ptr(maxSessionLimit),
		ValidationEnv:    false,
	}
}

func mustStringMap(t *testing.T, ctx context.Context, values map[string]string) types.Map {
	t.Helper()
	mapValue, diags := types.MapValueFrom(ctx, types.StringType, values)
	if diags.HasError() {
		t.Fatalf("unexpected map diagnostics: %#v", diags)
	}
	return mapValue
}
