package provider

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	nmeapi "github.com/nerdio/terraform-provider-nme/internal/client/api"
)

func TestVMDeploymentProfileSchemaConfigurationIsRequired(t *testing.T) {
	ctx := context.Background()
	r := NewVMDeploymentProfileResource()
	var resp resource.SchemaResponse
	r.Schema(ctx, resource.SchemaRequest{}, &resp)

	idAttr, ok := resp.Schema.Attributes["id"].(schema.StringAttribute)
	if !ok {
		t.Fatalf("expected id to be StringAttribute")
	}
	if !idAttr.IsComputed() || idAttr.IsOptional() || idAttr.IsRequired() {
		t.Fatalf("expected id to be computed only")
	}

	configurationAttr, ok := resp.Schema.Attributes["configuration"].(schema.SingleNestedAttribute)
	if !ok {
		t.Fatalf("expected configuration to be SingleNestedAttribute")
	}
	if !configurationAttr.IsRequired() || configurationAttr.IsOptional() || configurationAttr.IsComputed() {
		t.Fatalf("expected configuration to be required only")
	}

	if _, ok := configurationAttr.Attributes["rdp_shortpath"]; ok {
		t.Fatalf("expected VM deployment profile configuration to omit hostpool-only rdp_shortpath")
	}

	for _, name := range []string{"hci_gpu_allocation_mode", "hibernation_mode", "compliance_enforcement", "preferred_disk_controller_type", "patch_orchestration"} {
		attr, ok := configurationAttr.Attributes[name].(schema.StringAttribute)
		if !ok || len(attr.Validators) == 0 {
			t.Fatalf("expected configuration.%s to be a string attribute with validators", name)
		}
	}

	watermarking, ok := configurationAttr.Attributes["watermarking"].(schema.SingleNestedAttribute)
	if !ok || !watermarking.IsRequired() {
		t.Fatalf("expected configuration.watermarking to be required")
	}
}

func TestExpandVMDeploymentProfileCreateMapsTerraformModelToAPI(t *testing.T) {
	ctx := context.Background()
	var diags diag.Diagnostics
	model := sampleVMDeploymentProfileModel(t)

	request := expandVMDeploymentProfileCreate(ctx, model, &diags)
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %#v", diags)
	}

	if request.Name != "profile-a" {
		t.Fatalf("unexpected name: %q", request.Name)
	}
	if request.Description != "deployment profile" {
		t.Fatalf("unexpected description: %q", request.Description)
	}
	if !request.Configuration.ApplyVirtualDesktopOptimizations {
		t.Fatalf("expected apply virtual desktop optimizations")
	}
	if request.Configuration.HciGpuAllocationMode != nmeapi.HciGpuAllocationModeGpup {
		t.Fatalf("unexpected HCI GPU allocation mode: %#v", request.Configuration.HciGpuAllocationMode)
	}
	if request.Configuration.HibernationMode != nmeapi.HostPoolHibernationModeEnabled {
		t.Fatalf("unexpected hibernation mode: %#v", request.Configuration.HibernationMode)
	}
	if request.Configuration.SecurityType != nmeapi.SecurityTypeTrustedLaunch {
		t.Fatalf("unexpected security type: %#v", request.Configuration.SecurityType)
	}
	if request.Configuration.Watermarking.Scale != 4 || request.Configuration.Watermarking.Opacity != 80 {
		t.Fatalf("unexpected watermarking: %#v", request.Configuration.Watermarking)
	}
	if len(request.Configuration.ShadowUserAssignments) != 1 || request.Configuration.ShadowUserAssignments[0].ObjectId != "user-1" {
		t.Fatalf("unexpected shadow assignments: %#v", request.Configuration.ShadowUserAssignments)
	}
	if len(request.Configuration.EntraIdGroups) != 1 || request.Configuration.EntraIdGroups[0].String() != "11111111-2222-3333-4444-555555555555" {
		t.Fatalf("unexpected Entra groups: %#v", request.Configuration.EntraIdGroups)
	}
	if len(request.Configuration.ApplicationSecurityGroupIds) != 1 || request.Configuration.ApplicationSecurityGroupIds[0] != "/subscriptions/sub/resourceGroups/rg/providers/Microsoft.Network/applicationSecurityGroups/asg" {
		t.Fatalf("unexpected application security groups: %#v", request.Configuration.ApplicationSecurityGroupIds)
	}
}

func TestExpandVMDeploymentProfileUpdateSendsFullDesiredState(t *testing.T) {
	ctx := context.Background()
	var diags diag.Diagnostics
	model := sampleVMDeploymentProfileModel(t)

	request := expandVMDeploymentProfileUpdate(ctx, model, &diags)
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %#v", diags)
	}

	name, ok := request.Name.Get()
	if !ok || name != "profile-a" {
		t.Fatalf("expected name to be populated, got %#v", request.Name)
	}
	configuration, ok := request.Configuration.Get()
	if !ok {
		t.Fatalf("expected configuration to be populated")
	}
	if value, ok := configuration.EnableHEVC.Get(); !ok || !value {
		t.Fatalf("expected enable_hevc to be set true")
	}
	if value, ok := configuration.HciGpuAllocationMode.Get(); !ok || value != nmeapi.HciGpuAllocationModeGpup {
		t.Fatalf("expected hci_gpu_allocation_mode to be set, got %#v", configuration.HciGpuAllocationMode)
	}
	if value, ok := configuration.Certificates.Get(); !ok {
		t.Fatalf("expected certificates to be set")
	} else if certificateID, ok := value.ScriptSigningCertificateId.Get(); !ok || certificateID != 42 {
		t.Fatalf("expected script signing certificate id 42, got %#v", value.ScriptSigningCertificateId)
	}
}

func TestFlattenVMDeploymentProfileMapsAPIResponseToTerraformModel(t *testing.T) {
	ctx := context.Background()
	var diags diag.Diagnostics
	profile := nmeapi.HostPoolVmDeploymentProfile{
		ID:          17,
		Name:        " profile-a ",
		Description: " deployment profile ",
		Configuration: nmeapi.HostPoolVmDeploymentProfileConfiguration{
			ApplyVirtualDesktopOptimizations: true,
			IsAcceleratedNetworkingEnabled:   true,
			ForceVMRestart:                   true,
			EnableTimezoneRedirection:        true,
			VmTimezone:                       nmeapi.NewOptNilString("UTC"),
			InstallGPUDrivers:                true,
			HciGpuAllocationMode:             nmeapi.HciGpuAllocationModeDda,
			UseAvailabilityZones:             true,
			AvailabilityZones:                nmeapi.NewOptNilStringArray([]string{"1", "2"}),
			ShadowUserAssignments:            []nmeapi.HostPoolAssignment{{ObjectId: "group-1", ObjectType: nmeapi.HostPoolAdObjectTypeGroup}},
			IsShadowUsersEnabled:             true,
			EnableVmDeallocation:             true,
			InstallCertificates:              true,
			Certificates:                     nmeapi.HostPoolVmDeploymentProfileCertificates{ScriptSigningCertificateId: nmeapi.NewOptNilInt32(24)},
			EnableAppvClientService:          true,
			RunAppPolicies:                   true,
			AlwaysPromptForPassword:          true,
			SecurityType:                     nmeapi.SecurityTypeConfidential,
			SecureBootEnabled:                true,
			VTpmEnabled:                      true,
			IntegrityMonitoring:              true,
			EncryptionAtHost:                 true,
			ConfidentialDiskEncryption:       true,
			DiskEncryptionSetsIds:            []string{"des-1"},
			UseDedicatedHosts:                true,
			DedicatedHostGroupId:             nmeapi.NewOptNilString("dhg-1"),
			DedicatedHostId:                  nmeapi.NewOptNilString("dh-1"),
			HibernationMode:                  nmeapi.HostPoolHibernationModeDisabled,
			BootDiagEnabled:                  true,
			BootDiagStorageAccountsIds:       []string{"storage-1"},
			Watermarking:                     nmeapi.WatermarkingProperties{Enabled: true, Scale: 3, Opacity: 75, WidthFactor: 20, HeightFactor: 25},
			EntraIdGroups:                    []uuid.UUID{uuid.MustParse("aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee")},
			ComplianceEnforcement:            nmeapi.ComplianceEnforcementAllIntunePolicies,
			ComplianceTimeout:                nmeapi.NewOptNilInt32(8),
			EntraDeviceTimeoutInMinutes:      60,
			CapacityReservationGroupsIds:     []string{"crg-1"},
			PreferredDiskControllerType:      nmeapi.DiskControllerTypeNVMe,
			ProximityPlacementGroupIds:       []string{"ppg-1"},
			PatchOrchestration:               nmeapi.PatchOrchestrationAutomaticByPlatform,
			ApplicationSecurityGroupIds:      []string{"asg-1"},
			UserAssignedIdentityIds:          []string{"uai-1"},
			EnableHEVC:                       true,
		},
	}

	state := flattenVMDeploymentProfile(ctx, profile, &diags)
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %#v", diags)
	}
	if state.ID.ValueString() != "17" {
		t.Fatalf("unexpected id: %q", state.ID.ValueString())
	}
	if state.Name.ValueString() != "profile-a" {
		t.Fatalf("unexpected name: %q", state.Name.ValueString())
	}

	var configuration vmDeploymentProfileConfigurationModel
	diags.Append(state.Configuration.As(ctx, &configuration, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics decoding configuration: %#v", diags)
	}
	if configuration.HciGPUAllocationMode.ValueString() != string(nmeapi.HciGpuAllocationModeDda) {
		t.Fatalf("unexpected HCI GPU allocation mode: %q", configuration.HciGPUAllocationMode.ValueString())
	}
	if configuration.SecurityType.ValueString() != string(nmeapi.SecurityTypeConfidential) {
		t.Fatalf("unexpected security type: %q", configuration.SecurityType.ValueString())
	}
	if configuration.EnableHEVC.ValueBool() != true {
		t.Fatalf("expected enable_hevc")
	}
}

func sampleVMDeploymentProfileModel(t *testing.T) vmDeploymentProfileModel {
	t.Helper()
	configuration := vmDeploymentProfileConfigurationModel{
		ApplyVirtualDesktopOptimizations: types.BoolValue(true),
		AcceleratedNetworkingEnabled:     types.BoolValue(true),
		ForceVMRestart:                   types.BoolValue(true),
		EnableTimezoneRedirection:        types.BoolValue(true),
		VMTimezone:                       types.StringValue("UTC"),
		InstallGPUDrivers:                types.BoolValue(false),
		HciGPUAllocationMode:             types.StringValue(string(nmeapi.HciGpuAllocationModeGpup)),
		UseAvailabilityZones:             types.BoolValue(true),
		AvailabilityZones:                stringListValueForTest(t, []string{"1", "2"}),
		ShadowUserAssignments:            shadowAssignmentsListValueForTest(t),
		IsShadowUsersEnabled:             types.BoolValue(true),
		EnableVMDeallocation:             types.BoolValue(true),
		InstallCertificates:              types.BoolValue(true),
		Certificates:                     objectValueForTest(t, vmDeploymentProfileCertificatesAttrTypes(), vmDeploymentProfileCertificatesModel{ScriptSigningCertificateID: types.Int64Value(42)}),
		EnableAppVClientService:          types.BoolValue(true),
		RunAppPolicies:                   types.BoolValue(false),
		AlwaysPromptForPassword:          types.BoolValue(true),
		SecurityType:                     types.StringValue(string(nmeapi.SecurityTypeTrustedLaunch)),
		SecureBootEnabled:                types.BoolValue(true),
		VTpmEnabled:                      types.BoolValue(true),
		IntegrityMonitoring:              types.BoolValue(false),
		EncryptionAtHost:                 types.BoolValue(true),
		ConfidentialDiskEncryption:       types.BoolValue(false),
		DiskEncryptionSetIDs:             stringListValueForTest(t, []string{"/subscriptions/sub/resourceGroups/rg/providers/Microsoft.Compute/diskEncryptionSets/des"}),
		UseDedicatedHosts:                types.BoolValue(false),
		DedicatedHostGroupID:             types.StringNull(),
		DedicatedHostID:                  types.StringNull(),
		HibernationMode:                  types.StringValue(string(nmeapi.HostPoolHibernationModeEnabled)),
		BootDiagnosticsEnabled:           types.BoolValue(true),
		BootDiagnosticsStorageIDs:        stringListValueForTest(t, []string{"/subscriptions/sub/resourceGroups/rg/providers/Microsoft.Storage/storageAccounts/diag"}),
		Watermarking:                     objectValueForTest(t, vmDeploymentProfileWatermarkingAttrTypes(), hostPoolWatermarkingTerraformModel{Enabled: types.BoolValue(true), Scale: types.Int64Value(4), Opacity: types.Int64Value(80), WidthFactor: types.Int64Value(20), HeightFactor: types.Int64Value(25)}),
		EntraIDGroups:                    stringListValueForTest(t, []string{"11111111-2222-3333-4444-555555555555"}),
		ComplianceEnforcement:            types.StringValue(string(nmeapi.ComplianceEnforcementCompliancePoliciesOnly)),
		ComplianceTimeout:                types.Int64Value(6),
		EntraDeviceTimeoutInMinutes:      types.Int64Value(30),
		CapacityReservationGroupIDs:      stringListValueForTest(t, []string{"/subscriptions/sub/resourceGroups/rg/providers/Microsoft.Compute/capacityReservationGroups/crg"}),
		PreferredDiskControllerType:      types.StringValue(string(nmeapi.DiskControllerTypeNVMe)),
		ProximityPlacementGroupIDs:       stringListValueForTest(t, []string{"/subscriptions/sub/resourceGroups/rg/providers/Microsoft.Compute/proximityPlacementGroups/ppg"}),
		PatchOrchestration:               types.StringValue(string(nmeapi.PatchOrchestrationAutomaticByPlatform)),
		ApplicationSecurityGroupIDs:      stringListValueForTest(t, []string{"/subscriptions/sub/resourceGroups/rg/providers/Microsoft.Network/applicationSecurityGroups/asg"}),
		UserAssignedIdentityIDs:          stringListValueForTest(t, []string{"/subscriptions/sub/resourceGroups/rg/providers/Microsoft.ManagedIdentity/userAssignedIdentities/uai"}),
		EnableHEVC:                       types.BoolValue(true),
	}

	return vmDeploymentProfileModel{
		Name:          types.StringValue("profile-a"),
		Description:   types.StringValue("deployment profile"),
		Configuration: objectValueForTest(t, vmDeploymentProfileConfigurationAttrTypes(), configuration),
	}
}

func stringListValueForTest(t *testing.T, values []string) types.List {
	t.Helper()
	ctx := context.Background()
	var diags diag.Diagnostics
	value := stringListValue(ctx, values, &diags)
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics creating string list: %#v", diags)
	}
	return value
}

func shadowAssignmentsListValueForTest(t *testing.T) types.List {
	t.Helper()
	ctx := context.Background()
	models := []vmDeploymentProfileShadowUserAssignmentModel{{ObjectID: types.StringValue("user-1"), ObjectType: types.StringValue(string(nmeapi.HostPoolAdObjectTypeUser))}}
	value, diags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: vmDeploymentProfileShadowUserAssignmentAttrTypes()}, models)
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics creating shadow assignment list: %#v", diags)
	}
	return value
}

func objectValueForTest[T any](t *testing.T, attrTypes map[string]attr.Type, model T) types.Object {
	t.Helper()
	ctx := context.Background()
	value, diags := types.ObjectValueFrom(ctx, attrTypes, model)
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics creating object: %#v", diags)
	}
	return value
}
