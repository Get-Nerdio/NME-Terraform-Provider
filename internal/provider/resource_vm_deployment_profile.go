package provider

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	nmeapi "github.com/nerdio/terraform-provider-nme/internal/client/api"
)

var _ resource.Resource = (*vmDeploymentProfileResource)(nil)
var _ resource.ResourceWithConfigure = (*vmDeploymentProfileResource)(nil)
var _ resource.ResourceWithConfigValidators = (*vmDeploymentProfileResource)(nil)
var _ resource.ResourceWithImportState = (*vmDeploymentProfileResource)(nil)

type vmDeploymentProfileResource struct {
	client *nmeapi.Client
}

type vmDeploymentProfileModel struct {
	ID            types.String `tfsdk:"id"`
	Name          types.String `tfsdk:"name"`
	Description   types.String `tfsdk:"description"`
	Configuration types.Object `tfsdk:"configuration"`
}

type vmDeploymentProfileConfigurationModel struct {
	ApplyVirtualDesktopOptimizations types.Bool   `tfsdk:"apply_virtual_desktop_optimizations"`
	AcceleratedNetworkingEnabled     types.Bool   `tfsdk:"accelerated_networking_enabled"`
	ForceVMRestart                   types.Bool   `tfsdk:"force_vm_restart"`
	EnableTimezoneRedirection        types.Bool   `tfsdk:"enable_timezone_redirection"`
	VMTimezone                       types.String `tfsdk:"vm_timezone"`
	InstallGPUDrivers                types.Bool   `tfsdk:"install_gpu_drivers"`
	HciGPUAllocationMode             types.String `tfsdk:"hci_gpu_allocation_mode"`
	UseAvailabilityZones             types.Bool   `tfsdk:"use_availability_zones"`
	AvailabilityZones                types.List   `tfsdk:"availability_zones"`
	ShadowUserAssignments            types.List   `tfsdk:"shadow_user_assignments"`
	IsShadowUsersEnabled             types.Bool   `tfsdk:"is_shadow_users_enabled"`
	EnableVMDeallocation             types.Bool   `tfsdk:"enable_vm_deallocation"`
	InstallCertificates              types.Bool   `tfsdk:"install_certificates"`
	Certificates                     types.Object `tfsdk:"certificates"`
	EnableAppVClientService          types.Bool   `tfsdk:"enable_appv_client_service"`
	RunAppPolicies                   types.Bool   `tfsdk:"run_app_policies"`
	AlwaysPromptForPassword          types.Bool   `tfsdk:"always_prompt_for_password"`
	SecurityType                     types.String `tfsdk:"security_type"`
	SecureBootEnabled                types.Bool   `tfsdk:"secure_boot_enabled"`
	VTpmEnabled                      types.Bool   `tfsdk:"vtpm_enabled"`
	IntegrityMonitoring              types.Bool   `tfsdk:"integrity_monitoring"`
	EncryptionAtHost                 types.Bool   `tfsdk:"encryption_at_host"`
	ConfidentialDiskEncryption       types.Bool   `tfsdk:"confidential_disk_encryption"`
	DiskEncryptionSetIDs             types.List   `tfsdk:"disk_encryption_set_ids"`
	UseDedicatedHosts                types.Bool   `tfsdk:"use_dedicated_hosts"`
	DedicatedHostGroupID             types.String `tfsdk:"dedicated_host_group_id"`
	DedicatedHostID                  types.String `tfsdk:"dedicated_host_id"`
	HibernationMode                  types.String `tfsdk:"hibernation_mode"`
	BootDiagnosticsEnabled           types.Bool   `tfsdk:"boot_diagnostics_enabled"`
	BootDiagnosticsStorageIDs        types.List   `tfsdk:"boot_diagnostics_storage_ids"`
	Watermarking                     types.Object `tfsdk:"watermarking"`
	EntraIDGroups                    types.List   `tfsdk:"entra_id_groups"`
	ComplianceEnforcement            types.String `tfsdk:"compliance_enforcement"`
	ComplianceTimeout                types.Int64  `tfsdk:"compliance_timeout"`
	EntraDeviceTimeoutInMinutes      types.Int64  `tfsdk:"entra_device_timeout_in_minutes"`
	CapacityReservationGroupIDs      types.List   `tfsdk:"capacity_reservation_group_ids"`
	PreferredDiskControllerType      types.String `tfsdk:"preferred_disk_controller_type"`
	ProximityPlacementGroupIDs       types.List   `tfsdk:"proximity_placement_group_ids"`
	PatchOrchestration               types.String `tfsdk:"patch_orchestration"`
	ApplicationSecurityGroupIDs      types.List   `tfsdk:"application_security_group_ids"`
	UserAssignedIdentityIDs          types.List   `tfsdk:"user_assigned_identity_ids"`
	EnableHEVC                       types.Bool   `tfsdk:"enable_hevc"`
}

type vmDeploymentProfileCertificatesModel struct {
	ScriptSigningCertificateID types.Int64 `tfsdk:"script_signing_certificate_id"`
}

type vmDeploymentProfileShadowUserAssignmentModel struct {
	ObjectID   types.String `tfsdk:"object_id"`
	ObjectType types.String `tfsdk:"object_type"`
}

func NewVMDeploymentProfileResource() resource.Resource {
	return &vmDeploymentProfileResource{}
}

func (r *vmDeploymentProfileResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_vm_deployment_profile"
}

func (r *vmDeploymentProfileResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages an NME hostpool VM deployment profile.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "NME hostpool VM deployment profile ID. This is a database-generated identity and cannot be configured.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Hostpool VM deployment profile name.",
			},
			"description": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Hostpool VM deployment profile description.",
			},
			"configuration": vmDeploymentProfileConfigurationSchema(),
		},
	}
}

func (r *vmDeploymentProfileResource) ConfigValidators(context.Context) []resource.ConfigValidator {
	return []resource.ConfigValidator{vmDeploymentProfileConfigValidator{}}
}

type vmDeploymentProfileConfigValidator struct{}

func (v vmDeploymentProfileConfigValidator) Description(context.Context) string {
	return "Validates hostpool VM deployment profile business rules."
}

func (v vmDeploymentProfileConfigValidator) MarkdownDescription(context.Context) string {
	return "Validates hostpool VM deployment profile business rules."
}

func (v vmDeploymentProfileConfigValidator) ValidateResource(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var model vmDeploymentProfileModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &model)...)
	if resp.Diagnostics.HasError() {
		return
	}

	validateVMDeploymentProfileConfig(ctx, model, &resp.Diagnostics)
}

func (r *vmDeploymentProfileResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *vmDeploymentProfileResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan vmDeploymentProfileModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	input := expandVMDeploymentProfileCreate(ctx, plan, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	created, err := r.client.NmeHostPoolVmDeploymentProfileNew(ctx, input)
	if err != nil {
		resp.Diagnostics.AddError("Unable to create hostpool VM deployment profile", generatedClientErrorDetail(err))
		return
	}
	if err := waitGeneratedHostPoolVmDeploymentProfileJob(ctx, r.client, created); err != nil {
		resp.Diagnostics.AddError("Unable to wait for hostpool VM deployment profile creation", err.Error())
		return
	}

	profile, err := vmDeploymentProfileFromResponseOrLookup(ctx, r.client, created, plan.Name.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Unable to read hostpool VM deployment profile after creation", generatedClientErrorDetail(err))
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, flattenVMDeploymentProfile(ctx, *profile, &resp.Diagnostics))...)
}

func (r *vmDeploymentProfileResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state vmDeploymentProfileModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id, err := parseGeneratedInt32ID(state.ID, "hostpool VM deployment profile")
	if err != nil {
		resp.Diagnostics.AddError("Invalid hostpool VM deployment profile ID", err.Error())
		return
	}

	profile, err := getGeneratedHostPoolVmDeploymentProfileByID(ctx, r.client, id)
	if errors.Is(err, errNMEObjectNotFound) || isGeneratedNotFoundError(err) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Unable to read hostpool VM deployment profile", generatedClientErrorDetail(err))
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, flattenVMDeploymentProfile(ctx, *profile, &resp.Diagnostics))...)
}

func (r *vmDeploymentProfileResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan vmDeploymentProfileModel
	var state vmDeploymentProfileModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id, err := parseGeneratedInt32ID(state.ID, "hostpool VM deployment profile")
	if err != nil {
		resp.Diagnostics.AddError("Invalid hostpool VM deployment profile ID", err.Error())
		return
	}

	input := expandVMDeploymentProfileUpdate(ctx, plan, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	updated, err := r.client.NmeHostPoolVmDeploymentProfileUpdate(ctx, input, nmeapi.NmeHostPoolVmDeploymentProfileUpdateParams{ID: id})
	if err != nil {
		resp.Diagnostics.AddError("Unable to update hostpool VM deployment profile", generatedClientErrorDetail(err))
		return
	}
	if err := waitGeneratedHostPoolVmDeploymentProfileJob(ctx, r.client, updated); err != nil {
		resp.Diagnostics.AddError("Unable to wait for hostpool VM deployment profile update", err.Error())
		return
	}

	profile, err := getGeneratedHostPoolVmDeploymentProfileByID(ctx, r.client, id)
	if err != nil {
		resp.Diagnostics.AddError("Unable to read hostpool VM deployment profile after update", generatedClientErrorDetail(err))
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, flattenVMDeploymentProfile(ctx, *profile, &resp.Diagnostics))...)
}

func (r *vmDeploymentProfileResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state vmDeploymentProfileModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id, err := parseGeneratedInt32ID(state.ID, "hostpool VM deployment profile")
	if err != nil {
		resp.Diagnostics.AddError("Invalid hostpool VM deployment profile ID", err.Error())
		return
	}

	deleted, err := r.client.NmeHostPoolVmDeploymentProfileRemove(ctx, nmeapi.NmeHostPoolVmDeploymentProfileRemoveParams{ID: id})
	if isGeneratedNotFoundError(err) {
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Unable to delete hostpool VM deployment profile", generatedClientErrorDetail(err))
		return
	}
	if err := waitGeneratedJob(ctx, r.client, deleted); err != nil {
		resp.Diagnostics.AddError("Unable to wait for hostpool VM deployment profile deletion", err.Error())
	}
}

func (r *vmDeploymentProfileResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
}

func vmDeploymentProfileConfigurationSchema() schema.SingleNestedAttribute {
	return schema.SingleNestedAttribute{
		Required:            true,
		MarkdownDescription: "VM deployment configuration for session hosts created from this profile.",
		Attributes:          vmDeploymentProfileConfigurationSchemaAttributes(),
	}
}

func vmDeploymentProfileConfigurationSchemaAttributes() map[string]schema.Attribute {
	boolAttr := func(desc string) schema.BoolAttribute {
		return schema.BoolAttribute{Required: true, MarkdownDescription: desc}
	}
	stringAttr := func(desc string) schema.StringAttribute {
		return schema.StringAttribute{Optional: true, MarkdownDescription: desc}
	}
	stringListAttr := func(desc string) schema.ListAttribute {
		return schema.ListAttribute{Optional: true, ElementType: types.StringType, MarkdownDescription: desc}
	}
	stringListAttrAtMost := func(desc string, max int) schema.ListAttribute {
		return schema.ListAttribute{Optional: true, ElementType: types.StringType, MarkdownDescription: desc, Validators: []validator.List{listvalidator.SizeAtMost(max)}}
	}

	return map[string]schema.Attribute{
		"apply_virtual_desktop_optimizations": boolAttr("Apply Virtual Desktop optimizations to created VMs."),
		"accelerated_networking_enabled":      boolAttr("Use accelerated networking when possible."),
		"force_vm_restart":                    boolAttr("Restart VMs at the end of creation."),
		"enable_timezone_redirection":         boolAttr("Enable time zone redirection."),
		"vm_timezone":                         stringAttr("Windows time zone to set on created VMs."),
		"install_gpu_drivers":                 boolAttr("Install GPU drivers for VMs with discrete GPU cards."),
		"hci_gpu_allocation_mode":             schema.StringAttribute{Required: true, MarkdownDescription: "HCI GPU allocation mode.", Validators: []validator.String{stringvalidator.OneOf(string(nmeapi.HciGpuAllocationModeNone), string(nmeapi.HciGpuAllocationModeDda), string(nmeapi.HciGpuAllocationModeGpup))}},
		"use_availability_zones":              boolAttr("Distribute VMs across availability zones in the Azure region."),
		"availability_zones":                  stringListAttr("Azure availability zones to use for created VMs."),
		"shadow_user_assignments":             vmDeploymentProfileShadowUserAssignmentsSchema(),
		"is_shadow_users_enabled":             boolAttr("Allow session shadowing for non-admin users."),
		"enable_vm_deallocation":              boolAttr("Enable automatic deallocation of stopped VMs."),
		"install_certificates":                boolAttr("Install App Attach certificates when available."),
		"certificates":                        vmDeploymentProfileCertificatesSchema(),
		"enable_appv_client_service":          boolAttr("Enable the App-V client service."),
		"run_app_policies":                    boolAttr("Install applications."),
		"always_prompt_for_password":          boolAttr("Prompt users for passwords when logging on to Remote Desktop Services."),
		"security_type":                       schema.StringAttribute{Required: true, MarkdownDescription: "Trusted launch or Confidential security type.", Validators: []validator.String{stringvalidator.OneOf(string(nmeapi.SecurityTypeNone), string(nmeapi.SecurityTypeTrustedLaunch), string(nmeapi.SecurityTypeConfidential))}},
		"secure_boot_enabled":                 boolAttr("Enable secure boot when supported by the security type."),
		"vtpm_enabled":                        boolAttr("Enable vTPM when supported by the security type."),
		"integrity_monitoring":                boolAttr("Enable integrity monitoring when supported by the security type."),
		"encryption_at_host":                  boolAttr("Enable encryption at host."),
		"confidential_disk_encryption":        boolAttr("Enable confidential disk encryption."),
		"disk_encryption_set_ids":             stringListAttr("Disk encryption set IDs for customer-managed keys."),
		"use_dedicated_hosts":                 boolAttr("Place VMs on Dedicated Hosts."),
		"dedicated_host_group_id":             stringAttr("Dedicated Host Group resource ID."),
		"dedicated_host_id":                   stringAttr("Dedicated Host resource ID."),
		"hibernation_mode":                    schema.StringAttribute{Required: true, MarkdownDescription: "Session host hibernation mode.", Validators: []validator.String{stringvalidator.OneOf(string(nmeapi.HostPoolHibernationModeDisabled), string(nmeapi.HostPoolHibernationModeEnabled))}},
		"boot_diagnostics_enabled":            boolAttr("Enable boot diagnostics."),
		"boot_diagnostics_storage_ids":        stringListAttr("Storage account IDs for boot diagnostics."),
		"watermarking":                        vmDeploymentProfileWatermarkingSchema(),
		"entra_id_groups":                     stringListAttr("Default Entra group IDs assigned to new session hosts."),
		"compliance_enforcement":              schema.StringAttribute{Required: true, MarkdownDescription: "Intune compliance enforcement mode.", Validators: []validator.String{stringvalidator.OneOf(string(nmeapi.ComplianceEnforcementNone), string(nmeapi.ComplianceEnforcementCompliancePoliciesOnly), string(nmeapi.ComplianceEnforcementAllIntunePolicies))}},
		"compliance_timeout":                  schema.Int64Attribute{Optional: true, MarkdownDescription: "Compliance timeout in hours.", Validators: []validator.Int64{int64validator.Between(1, 24)}},
		"entra_device_timeout_in_minutes":     schema.Int64Attribute{Required: true, MarkdownDescription: "Entra device timeout in minutes.", Validators: []validator.Int64{int64validator.Between(1, 120)}},
		"capacity_reservation_group_ids":      stringListAttr("On-demand Capacity Reservation Group IDs."),
		"preferred_disk_controller_type":      schema.StringAttribute{Required: true, MarkdownDescription: "Preferred disk controller type.", Validators: []validator.String{stringvalidator.OneOf(string(nmeapi.DiskControllerTypeSCSI), string(nmeapi.DiskControllerTypeNVMe))}},
		"proximity_placement_group_ids":       stringListAttr("Proximity Placement Group IDs where newly created VMs can be placed."),
		"patch_orchestration":                 schema.StringAttribute{Required: true, MarkdownDescription: "Patch orchestration mode.", Validators: []validator.String{stringvalidator.OneOf(string(nmeapi.PatchOrchestrationDefault), string(nmeapi.PatchOrchestrationManual), string(nmeapi.PatchOrchestrationAutomaticByOS), string(nmeapi.PatchOrchestrationAutomaticByPlatform))}},
		"application_security_group_ids":      stringListAttrAtMost("Application Security Group IDs to associate with session host NICs.", 10),
		"user_assigned_identity_ids":          stringListAttrAtMost("User-assigned managed identity ARM IDs to attach to session host VMs.", 10),
		"enable_hevc":                         boolAttr("Enable H.265 encoding on supported VM sizes."),
	}
}

func vmDeploymentProfileShadowUserAssignmentsSchema() schema.ListNestedAttribute {
	return schema.ListNestedAttribute{
		Optional:            true,
		MarkdownDescription: "Non-admin users or groups allowed to shadow sessions.",
		NestedObject: schema.NestedAttributeObject{Attributes: map[string]schema.Attribute{
			"object_id": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "User or group object ID.",
			},
			"object_type": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Assignment object type.",
				Validators: []validator.String{
					stringvalidator.OneOf(string(nmeapi.HostPoolAdObjectTypeUser), string(nmeapi.HostPoolAdObjectTypeGroup)),
				},
			},
		}},
	}
}

func vmDeploymentProfileCertificatesSchema() schema.SingleNestedAttribute {
	return schema.SingleNestedAttribute{
		Optional:            true,
		MarkdownDescription: "Certificate settings for VM deployment.",
		Attributes: map[string]schema.Attribute{
			"script_signing_certificate_id": schema.Int64Attribute{Optional: true, MarkdownDescription: "Script signing certificate ID."},
		},
	}
}

func vmDeploymentProfileWatermarkingSchema() schema.SingleNestedAttribute {
	return schema.SingleNestedAttribute{
		Required:            true,
		MarkdownDescription: "Watermarking settings for remote desktops.",
		Attributes: map[string]schema.Attribute{
			"enabled":       schema.BoolAttribute{Required: true, MarkdownDescription: "Enable watermarking."},
			"scale":         schema.Int64Attribute{Required: true, MarkdownDescription: "QR code dot size in pixels.", Validators: []validator.Int64{int64validator.Between(1, 10)}},
			"opacity":       schema.Int64Attribute{Required: true, MarkdownDescription: "QR code opacity.", Validators: []validator.Int64{int64validator.Between(0, 100)}},
			"width_factor":  schema.Int64Attribute{Required: true, MarkdownDescription: "Horizontal QR code spacing factor.", Validators: []validator.Int64{int64validator.Between(0, 100)}},
			"height_factor": schema.Int64Attribute{Required: true, MarkdownDescription: "Vertical QR code spacing factor.", Validators: []validator.Int64{int64validator.Between(0, 100)}},
		},
	}
}

func validateVMDeploymentProfileConfig(ctx context.Context, model vmDeploymentProfileModel, diags *diag.Diagnostics) {
	if !model.Name.IsNull() && !model.Name.IsUnknown() && strings.TrimSpace(model.Name.ValueString()) == "" {
		diags.AddAttributeError(path.Root("name"), "Invalid hostpool VM deployment profile name", "Hostpool VM deployment profile name cannot be empty")
	}
	if !model.Description.IsNull() && !model.Description.IsUnknown() && strings.TrimSpace(model.Description.ValueString()) == "" {
		diags.AddAttributeError(path.Root("description"), "Invalid hostpool VM deployment profile description", "Hostpool VM deployment profile description cannot be empty")
	}

	configuration, ok := expandObject[vmDeploymentProfileConfigurationModel](ctx, model.Configuration, diags)
	if !ok {
		return
	}
	validateVMDeploymentProfileStringList(ctx, configuration.AvailabilityZones, path.Root("configuration").AtName("availability_zones"), diags)
	validateVMDeploymentProfileStringList(ctx, configuration.EntraIDGroups, path.Root("configuration").AtName("entra_id_groups"), diags)
}

func validateVMDeploymentProfileStringList(ctx context.Context, value types.List, attrPath path.Path, diags *diag.Diagnostics) {
	if value.IsNull() || value.IsUnknown() {
		return
	}
	values := stringSlice(ctx, value, diags)
	for i, item := range values {
		if strings.TrimSpace(item) == "" {
			diags.AddAttributeError(attrPath.AtListIndex(i), "Invalid string list item", "List items cannot be empty.")
		}
	}
}

func expandVMDeploymentProfileCreate(ctx context.Context, model vmDeploymentProfileModel, diags *diag.Diagnostics) *nmeapi.HostPoolVmDeploymentProfileCreate {
	configuration, _ := expandObject[vmDeploymentProfileConfigurationModel](ctx, model.Configuration, diags)
	return &nmeapi.HostPoolVmDeploymentProfileCreate{
		Name:          strings.TrimSpace(model.Name.ValueString()),
		Description:   strings.TrimSpace(model.Description.ValueString()),
		Configuration: expandVMDeploymentProfileConfigurationCreate(ctx, configuration, diags),
	}
}

func expandVMDeploymentProfileUpdate(ctx context.Context, model vmDeploymentProfileModel, diags *diag.Diagnostics) *nmeapi.HostPoolVmDeploymentProfileUpdate {
	configuration, _ := expandObject[vmDeploymentProfileConfigurationModel](ctx, model.Configuration, diags)
	return &nmeapi.HostPoolVmDeploymentProfileUpdate{
		Name:          optNilString(model.Name),
		Description:   optNilString(model.Description),
		Configuration: nmeapi.NewOptNilHostPoolVmDeploymentProfileConfigurationUpdate(expandVMDeploymentProfileConfigurationUpdate(ctx, configuration, diags)),
	}
}

func expandVMDeploymentProfileConfigurationCreate(ctx context.Context, model vmDeploymentProfileConfigurationModel, diags *diag.Diagnostics) nmeapi.HostPoolVmDeploymentProfileConfigurationCreate {
	return nmeapi.HostPoolVmDeploymentProfileConfigurationCreate{
		ApplyVirtualDesktopOptimizations: model.ApplyVirtualDesktopOptimizations.ValueBool(),
		IsAcceleratedNetworkingEnabled:   model.AcceleratedNetworkingEnabled.ValueBool(),
		ForceVMRestart:                   model.ForceVMRestart.ValueBool(),
		EnableTimezoneRedirection:        model.EnableTimezoneRedirection.ValueBool(),
		VmTimezone:                       optNilString(model.VMTimezone),
		InstallGPUDrivers:                model.InstallGPUDrivers.ValueBool(),
		HciGpuAllocationMode:             nmeapi.HciGpuAllocationMode(strings.TrimSpace(model.HciGPUAllocationMode.ValueString())),
		UseAvailabilityZones:             model.UseAvailabilityZones.ValueBool(),
		AvailabilityZones:                optNilStringArray(ctx, model.AvailabilityZones, diags),
		ShadowUserAssignments:            expandVMDeploymentProfileShadowUserAssignments(ctx, model.ShadowUserAssignments, diags),
		IsShadowUsersEnabled:             model.IsShadowUsersEnabled.ValueBool(),
		EnableVmDeallocation:             model.EnableVMDeallocation.ValueBool(),
		InstallCertificates:              model.InstallCertificates.ValueBool(),
		Certificates:                     expandVMDeploymentProfileCertificates(ctx, model.Certificates, diags),
		EnableAppvClientService:          model.EnableAppVClientService.ValueBool(),
		RunAppPolicies:                   model.RunAppPolicies.ValueBool(),
		AlwaysPromptForPassword:          model.AlwaysPromptForPassword.ValueBool(),
		SecurityType:                     nmeapi.SecurityType(strings.TrimSpace(model.SecurityType.ValueString())),
		SecureBootEnabled:                model.SecureBootEnabled.ValueBool(),
		VTpmEnabled:                      model.VTpmEnabled.ValueBool(),
		IntegrityMonitoring:              model.IntegrityMonitoring.ValueBool(),
		EncryptionAtHost:                 model.EncryptionAtHost.ValueBool(),
		ConfidentialDiskEncryption:       model.ConfidentialDiskEncryption.ValueBool(),
		DiskEncryptionSetsIds:            stringSlice(ctx, model.DiskEncryptionSetIDs, diags),
		UseDedicatedHosts:                model.UseDedicatedHosts.ValueBool(),
		DedicatedHostGroupId:             optNilString(model.DedicatedHostGroupID),
		DedicatedHostId:                  optNilString(model.DedicatedHostID),
		HibernationMode:                  nmeapi.HostPoolHibernationMode(strings.TrimSpace(model.HibernationMode.ValueString())),
		BootDiagEnabled:                  model.BootDiagnosticsEnabled.ValueBool(),
		BootDiagStorageAccountsIds:       stringSlice(ctx, model.BootDiagnosticsStorageIDs, diags),
		Watermarking:                     expandVMDeploymentProfileWatermarking(ctx, model.Watermarking, diags),
		EntraIdGroups:                    expandVMDeploymentProfileUUIDList(ctx, model.EntraIDGroups, path.Root("configuration").AtName("entra_id_groups"), diags),
		ComplianceEnforcement:            nmeapi.ComplianceEnforcement(strings.TrimSpace(model.ComplianceEnforcement.ValueString())),
		ComplianceTimeout:                optNilInt32(model.ComplianceTimeout),
		EntraDeviceTimeoutInMinutes:      int32(model.EntraDeviceTimeoutInMinutes.ValueInt64()),
		CapacityReservationGroupsIds:     stringSlice(ctx, model.CapacityReservationGroupIDs, diags),
		PreferredDiskControllerType:      nmeapi.DiskControllerType(strings.TrimSpace(model.PreferredDiskControllerType.ValueString())),
		ProximityPlacementGroupIds:       stringSlice(ctx, model.ProximityPlacementGroupIDs, diags),
		PatchOrchestration:               nmeapi.PatchOrchestration(strings.TrimSpace(model.PatchOrchestration.ValueString())),
		ApplicationSecurityGroupIds:      stringSlice(ctx, model.ApplicationSecurityGroupIDs, diags),
		UserAssignedIdentityIds:          stringSlice(ctx, model.UserAssignedIdentityIDs, diags),
		EnableHEVC:                       model.EnableHEVC.ValueBool(),
	}
}

func expandVMDeploymentProfileConfigurationUpdate(ctx context.Context, model vmDeploymentProfileConfigurationModel, diags *diag.Diagnostics) nmeapi.HostPoolVmDeploymentProfileConfigurationUpdate {
	return nmeapi.HostPoolVmDeploymentProfileConfigurationUpdate{
		ApplyVirtualDesktopOptimizations: optNilBool(model.ApplyVirtualDesktopOptimizations),
		IsAcceleratedNetworkingEnabled:   optNilBool(model.AcceleratedNetworkingEnabled),
		ForceVMRestart:                   optNilBool(model.ForceVMRestart),
		EnableTimezoneRedirection:        optNilBool(model.EnableTimezoneRedirection),
		VmTimezone:                       optNilString(model.VMTimezone),
		InstallGPUDrivers:                optNilBool(model.InstallGPUDrivers),
		HciGpuAllocationMode:             optNilHciGPUAllocationMode(model.HciGPUAllocationMode),
		UseAvailabilityZones:             optNilBool(model.UseAvailabilityZones),
		AvailabilityZones:                optNilStringArray(ctx, model.AvailabilityZones, diags),
		ShadowUserAssignments:            optNilVMDeploymentProfileShadowUserAssignments(ctx, model.ShadowUserAssignments, diags),
		IsShadowUsersEnabled:             optNilBool(model.IsShadowUsersEnabled),
		EnableVmDeallocation:             optNilBool(model.EnableVMDeallocation),
		InstallCertificates:              optNilBool(model.InstallCertificates),
		Certificates:                     optNilVMDeploymentProfileCertificates(ctx, model.Certificates, diags),
		EnableAppvClientService:          optNilBool(model.EnableAppVClientService),
		RunAppPolicies:                   optNilBool(model.RunAppPolicies),
		AlwaysPromptForPassword:          optNilBool(model.AlwaysPromptForPassword),
		SecurityType:                     optNilSecurityType(model.SecurityType),
		SecureBootEnabled:                optNilBool(model.SecureBootEnabled),
		VTpmEnabled:                      optNilBool(model.VTpmEnabled),
		IntegrityMonitoring:              optNilBool(model.IntegrityMonitoring),
		EncryptionAtHost:                 optNilBool(model.EncryptionAtHost),
		ConfidentialDiskEncryption:       optNilBool(model.ConfidentialDiskEncryption),
		DiskEncryptionSetsIds:            optNilStringArray(ctx, model.DiskEncryptionSetIDs, diags),
		UseDedicatedHosts:                optNilBool(model.UseDedicatedHosts),
		DedicatedHostGroupId:             optNilString(model.DedicatedHostGroupID),
		DedicatedHostId:                  optNilString(model.DedicatedHostID),
		HibernationMode:                  optNilHostPoolHibernationMode(model.HibernationMode),
		BootDiagEnabled:                  optNilBool(model.BootDiagnosticsEnabled),
		BootDiagStorageAccountsIds:       optNilStringArray(ctx, model.BootDiagnosticsStorageIDs, diags),
		Watermarking:                     optNilVMDeploymentProfileWatermarking(ctx, model.Watermarking, diags),
		EntraIdGroups:                    optNilVMDeploymentProfileUUIDList(ctx, model.EntraIDGroups, path.Root("configuration").AtName("entra_id_groups"), diags),
		ComplianceEnforcement:            optNilComplianceEnforcement(model.ComplianceEnforcement),
		ComplianceTimeout:                optNilInt32(model.ComplianceTimeout),
		EntraDeviceTimeoutInMinutes:      optNilInt32(model.EntraDeviceTimeoutInMinutes),
		CapacityReservationGroupsIds:     optNilStringArray(ctx, model.CapacityReservationGroupIDs, diags),
		PreferredDiskControllerType:      optNilDiskControllerType(model.PreferredDiskControllerType),
		ProximityPlacementGroupIds:       optNilStringArray(ctx, model.ProximityPlacementGroupIDs, diags),
		PatchOrchestration:               optNilPatchOrchestration(model.PatchOrchestration),
		ApplicationSecurityGroupIds:      optNilStringArray(ctx, model.ApplicationSecurityGroupIDs, diags),
		UserAssignedIdentityIds:          optNilStringArray(ctx, model.UserAssignedIdentityIDs, diags),
		EnableHEVC:                       optNilBool(model.EnableHEVC),
	}
}

func flattenVMDeploymentProfile(ctx context.Context, profile nmeapi.HostPoolVmDeploymentProfile, diags *diag.Diagnostics) *vmDeploymentProfileModel {
	return &vmDeploymentProfileModel{
		ID:            types.StringValue(formatGeneratedInt32ID(profile.ID)),
		Name:          types.StringValue(strings.TrimSpace(profile.Name)),
		Description:   types.StringValue(strings.TrimSpace(profile.Description)),
		Configuration: flattenObject(ctx, vmDeploymentProfileConfigurationAttrTypes(), ptr(flattenVMDeploymentProfileConfiguration(ctx, profile.Configuration, diags)), diags),
	}
}

func flattenVMDeploymentProfileConfiguration(ctx context.Context, configuration nmeapi.HostPoolVmDeploymentProfileConfiguration, diags *diag.Diagnostics) vmDeploymentProfileConfigurationModel {
	return vmDeploymentProfileConfigurationModel{
		ApplyVirtualDesktopOptimizations: types.BoolValue(configuration.ApplyVirtualDesktopOptimizations),
		AcceleratedNetworkingEnabled:     types.BoolValue(configuration.IsAcceleratedNetworkingEnabled),
		ForceVMRestart:                   types.BoolValue(configuration.ForceVMRestart),
		EnableTimezoneRedirection:        types.BoolValue(configuration.EnableTimezoneRedirection),
		VMTimezone:                       stringFromOptNil(configuration.VmTimezone),
		InstallGPUDrivers:                types.BoolValue(configuration.InstallGPUDrivers),
		HciGPUAllocationMode:             types.StringValue(string(configuration.HciGpuAllocationMode)),
		UseAvailabilityZones:             types.BoolValue(configuration.UseAvailabilityZones),
		AvailabilityZones:                stringListValue(ctx, stringArrayFromOptNil(configuration.AvailabilityZones), diags),
		ShadowUserAssignments:            flattenVMDeploymentProfileShadowUserAssignments(ctx, configuration.ShadowUserAssignments, diags),
		IsShadowUsersEnabled:             types.BoolValue(configuration.IsShadowUsersEnabled),
		EnableVMDeallocation:             types.BoolValue(configuration.EnableVmDeallocation),
		InstallCertificates:              types.BoolValue(configuration.InstallCertificates),
		Certificates:                     flattenVMDeploymentProfileCertificates(ctx, configuration.Certificates, diags),
		EnableAppVClientService:          types.BoolValue(configuration.EnableAppvClientService),
		RunAppPolicies:                   types.BoolValue(configuration.RunAppPolicies),
		AlwaysPromptForPassword:          types.BoolValue(configuration.AlwaysPromptForPassword),
		SecurityType:                     types.StringValue(string(configuration.SecurityType)),
		SecureBootEnabled:                types.BoolValue(configuration.SecureBootEnabled),
		VTpmEnabled:                      types.BoolValue(configuration.VTpmEnabled),
		IntegrityMonitoring:              types.BoolValue(configuration.IntegrityMonitoring),
		EncryptionAtHost:                 types.BoolValue(configuration.EncryptionAtHost),
		ConfidentialDiskEncryption:       types.BoolValue(configuration.ConfidentialDiskEncryption),
		DiskEncryptionSetIDs:             stringListValue(ctx, configuration.DiskEncryptionSetsIds, diags),
		UseDedicatedHosts:                types.BoolValue(configuration.UseDedicatedHosts),
		DedicatedHostGroupID:             stringFromOptNil(configuration.DedicatedHostGroupId),
		DedicatedHostID:                  stringFromOptNil(configuration.DedicatedHostId),
		HibernationMode:                  types.StringValue(string(configuration.HibernationMode)),
		BootDiagnosticsEnabled:           types.BoolValue(configuration.BootDiagEnabled),
		BootDiagnosticsStorageIDs:        stringListValue(ctx, configuration.BootDiagStorageAccountsIds, diags),
		Watermarking:                     flattenVMDeploymentProfileWatermarking(ctx, configuration.Watermarking, diags),
		EntraIDGroups:                    flattenVMDeploymentProfileUUIDList(ctx, configuration.EntraIdGroups, diags),
		ComplianceEnforcement:            types.StringValue(string(configuration.ComplianceEnforcement)),
		ComplianceTimeout:                int64FromOptNilInt32(configuration.ComplianceTimeout),
		EntraDeviceTimeoutInMinutes:      types.Int64Value(int64(configuration.EntraDeviceTimeoutInMinutes)),
		CapacityReservationGroupIDs:      stringListValue(ctx, configuration.CapacityReservationGroupsIds, diags),
		PreferredDiskControllerType:      types.StringValue(string(configuration.PreferredDiskControllerType)),
		ProximityPlacementGroupIDs:       stringListValue(ctx, configuration.ProximityPlacementGroupIds, diags),
		PatchOrchestration:               types.StringValue(string(configuration.PatchOrchestration)),
		ApplicationSecurityGroupIDs:      stringListValue(ctx, configuration.ApplicationSecurityGroupIds, diags),
		UserAssignedIdentityIDs:          stringListValue(ctx, configuration.UserAssignedIdentityIds, diags),
		EnableHEVC:                       types.BoolValue(configuration.EnableHEVC),
	}
}

func expandVMDeploymentProfileCertificates(ctx context.Context, value types.Object, diags *diag.Diagnostics) nmeapi.HostPoolVmDeploymentProfileCertificates {
	model, ok := expandObject[vmDeploymentProfileCertificatesModel](ctx, value, diags)
	if !ok {
		return nmeapi.HostPoolVmDeploymentProfileCertificates{}
	}
	return nmeapi.HostPoolVmDeploymentProfileCertificates{ScriptSigningCertificateId: optNilInt32(model.ScriptSigningCertificateID)}
}

func optNilVMDeploymentProfileCertificates(ctx context.Context, value types.Object, diags *diag.Diagnostics) nmeapi.OptNilHostPoolVmDeploymentProfileCertificates {
	if value.IsNull() || value.IsUnknown() {
		return nmeapi.OptNilHostPoolVmDeploymentProfileCertificates{}
	}
	return nmeapi.NewOptNilHostPoolVmDeploymentProfileCertificates(expandVMDeploymentProfileCertificates(ctx, value, diags))
}

func flattenVMDeploymentProfileCertificates(ctx context.Context, certificates nmeapi.HostPoolVmDeploymentProfileCertificates, diags *diag.Diagnostics) types.Object {
	return flattenObject(ctx, vmDeploymentProfileCertificatesAttrTypes(), ptr(vmDeploymentProfileCertificatesModel{ScriptSigningCertificateID: int64FromOptNilInt32(certificates.ScriptSigningCertificateId)}), diags)
}

func expandVMDeploymentProfileWatermarking(ctx context.Context, value types.Object, diags *diag.Diagnostics) nmeapi.WatermarkingProperties {
	model, ok := expandObject[hostPoolWatermarkingTerraformModel](ctx, value, diags)
	if !ok {
		return nmeapi.WatermarkingProperties{}
	}
	return expandHostPoolWatermarking(&hostPoolWatermarkingConfig{
		Enabled:      boolPtrFromTerraform(model.Enabled),
		Scale:        int32PtrFromTerraform(model.Scale),
		Opacity:      int32PtrFromTerraform(model.Opacity),
		WidthFactor:  int32PtrFromTerraform(model.WidthFactor),
		HeightFactor: int32PtrFromTerraform(model.HeightFactor),
	})
}

func optNilVMDeploymentProfileWatermarking(ctx context.Context, value types.Object, diags *diag.Diagnostics) nmeapi.OptNilWatermarkingProperties {
	if value.IsNull() || value.IsUnknown() {
		return nmeapi.OptNilWatermarkingProperties{}
	}
	return nmeapi.NewOptNilWatermarkingProperties(expandVMDeploymentProfileWatermarking(ctx, value, diags))
}

func flattenVMDeploymentProfileWatermarking(ctx context.Context, watermarking nmeapi.WatermarkingProperties, diags *diag.Diagnostics) types.Object {
	model := hostPoolWatermarkingTerraformModel{
		Enabled:      types.BoolValue(watermarking.Enabled),
		Scale:        types.Int64Value(int64(watermarking.Scale)),
		Opacity:      types.Int64Value(int64(watermarking.Opacity)),
		WidthFactor:  types.Int64Value(int64(watermarking.WidthFactor)),
		HeightFactor: types.Int64Value(int64(watermarking.HeightFactor)),
	}
	return flattenObject(ctx, vmDeploymentProfileWatermarkingAttrTypes(), &model, diags)
}

func expandVMDeploymentProfileShadowUserAssignments(ctx context.Context, value types.List, diags *diag.Diagnostics) []nmeapi.HostPoolAssignment {
	models := expandList[vmDeploymentProfileShadowUserAssignmentModel](ctx, value, diags)
	result := make([]nmeapi.HostPoolAssignment, 0, len(models))
	for _, assignment := range models {
		result = append(result, nmeapi.HostPoolAssignment{
			ObjectId:   strings.TrimSpace(assignment.ObjectID.ValueString()),
			ObjectType: nmeapi.HostPoolAdObjectType(strings.TrimSpace(assignment.ObjectType.ValueString())),
		})
	}
	return result
}

func optNilVMDeploymentProfileShadowUserAssignments(ctx context.Context, value types.List, diags *diag.Diagnostics) nmeapi.OptNilHostPoolAssignmentArray {
	if value.IsNull() || value.IsUnknown() {
		return nmeapi.OptNilHostPoolAssignmentArray{}
	}
	return nmeapi.NewOptNilHostPoolAssignmentArray(expandVMDeploymentProfileShadowUserAssignments(ctx, value, diags))
}

func flattenVMDeploymentProfileShadowUserAssignments(ctx context.Context, assignments []nmeapi.HostPoolAssignment, diags *diag.Diagnostics) types.List {
	models := make([]vmDeploymentProfileShadowUserAssignmentModel, 0, len(assignments))
	for _, assignment := range assignments {
		models = append(models, vmDeploymentProfileShadowUserAssignmentModel{
			ObjectID:   types.StringValue(strings.TrimSpace(assignment.ObjectId)),
			ObjectType: types.StringValue(string(assignment.ObjectType)),
		})
	}
	value, listDiags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: vmDeploymentProfileShadowUserAssignmentAttrTypes()}, models)
	diags.Append(listDiags...)
	if listDiags.HasError() {
		return types.ListNull(types.ObjectType{AttrTypes: vmDeploymentProfileShadowUserAssignmentAttrTypes()})
	}
	return value
}

func expandVMDeploymentProfileUUIDList(ctx context.Context, value types.List, attrPath path.Path, diags *diag.Diagnostics) []uuid.UUID {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}
	values := stringSlice(ctx, value, diags)
	result := make([]uuid.UUID, 0, len(values))
	for i, item := range values {
		parsed, err := uuid.Parse(strings.TrimSpace(item))
		if err != nil {
			diags.AddAttributeError(attrPath.AtListIndex(i), "Invalid UUID", fmt.Sprintf("Expected a valid UUID, got %q.", item))
			continue
		}
		result = append(result, parsed)
	}
	return result
}

func optNilVMDeploymentProfileUUIDList(ctx context.Context, value types.List, attrPath path.Path, diags *diag.Diagnostics) nmeapi.OptNilUUIDArray {
	if value.IsNull() || value.IsUnknown() {
		return nmeapi.OptNilUUIDArray{}
	}
	return nmeapi.NewOptNilUUIDArray(expandVMDeploymentProfileUUIDList(ctx, value, attrPath, diags))
}

func flattenVMDeploymentProfileUUIDList(ctx context.Context, values []uuid.UUID, diags *diag.Diagnostics) types.List {
	strings := make([]string, 0, len(values))
	for _, value := range values {
		strings = append(strings, value.String())
	}
	return stringListValue(ctx, strings, diags)
}

func optNilHciGPUAllocationMode(value types.String) nmeapi.OptNilHciGpuAllocationMode {
	if value.IsNull() || value.IsUnknown() {
		return nmeapi.OptNilHciGpuAllocationMode{}
	}
	return nmeapi.NewOptNilHciGpuAllocationMode(nmeapi.HciGpuAllocationMode(strings.TrimSpace(value.ValueString())))
}

func optNilHostPoolHibernationMode(value types.String) nmeapi.OptNilHostPoolHibernationMode {
	if value.IsNull() || value.IsUnknown() {
		return nmeapi.OptNilHostPoolHibernationMode{}
	}
	return nmeapi.NewOptNilHostPoolHibernationMode(nmeapi.HostPoolHibernationMode(strings.TrimSpace(value.ValueString())))
}

func optNilSecurityType(value types.String) nmeapi.OptNilSecurityType {
	if value.IsNull() || value.IsUnknown() {
		return nmeapi.OptNilSecurityType{}
	}
	return nmeapi.NewOptNilSecurityType(nmeapi.SecurityType(strings.TrimSpace(value.ValueString())))
}

func optNilComplianceEnforcement(value types.String) nmeapi.OptNilComplianceEnforcement {
	if value.IsNull() || value.IsUnknown() {
		return nmeapi.OptNilComplianceEnforcement{}
	}
	return nmeapi.NewOptNilComplianceEnforcement(nmeapi.ComplianceEnforcement(strings.TrimSpace(value.ValueString())))
}

func optNilDiskControllerType(value types.String) nmeapi.OptNilDiskControllerType {
	if value.IsNull() || value.IsUnknown() {
		return nmeapi.OptNilDiskControllerType{}
	}
	return nmeapi.NewOptNilDiskControllerType(nmeapi.DiskControllerType(strings.TrimSpace(value.ValueString())))
}

func optNilPatchOrchestration(value types.String) nmeapi.OptNilPatchOrchestration {
	if value.IsNull() || value.IsUnknown() {
		return nmeapi.OptNilPatchOrchestration{}
	}
	return nmeapi.NewOptNilPatchOrchestration(nmeapi.PatchOrchestration(strings.TrimSpace(value.ValueString())))
}

func boolPtrFromTerraform(value types.Bool) *bool {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}
	return ptr(value.ValueBool())
}

func int32PtrFromTerraform(value types.Int64) *int32 {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}
	return ptr(int32(value.ValueInt64()))
}

func vmDeploymentProfileFromResponseOrLookup(ctx context.Context, client *nmeapi.Client, response *nmeapi.ResponseWithJobAndHostPoolVmDeploymentProfile, name string) (*nmeapi.HostPoolVmDeploymentProfile, error) {
	if response != nil {
		if payload, ok := response.Payload.Get(); ok {
			return &payload, nil
		}
	}
	return getGeneratedHostPoolVmDeploymentProfileByName(ctx, client, strings.TrimSpace(name))
}

func vmDeploymentProfileConfigurationAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"apply_virtual_desktop_optimizations": types.BoolType,
		"accelerated_networking_enabled":      types.BoolType,
		"force_vm_restart":                    types.BoolType,
		"enable_timezone_redirection":         types.BoolType,
		"vm_timezone":                         types.StringType,
		"install_gpu_drivers":                 types.BoolType,
		"hci_gpu_allocation_mode":             types.StringType,
		"use_availability_zones":              types.BoolType,
		"availability_zones":                  types.ListType{ElemType: types.StringType},
		"shadow_user_assignments":             types.ListType{ElemType: types.ObjectType{AttrTypes: vmDeploymentProfileShadowUserAssignmentAttrTypes()}},
		"is_shadow_users_enabled":             types.BoolType,
		"enable_vm_deallocation":              types.BoolType,
		"install_certificates":                types.BoolType,
		"certificates":                        types.ObjectType{AttrTypes: vmDeploymentProfileCertificatesAttrTypes()},
		"enable_appv_client_service":          types.BoolType,
		"run_app_policies":                    types.BoolType,
		"always_prompt_for_password":          types.BoolType,
		"security_type":                       types.StringType,
		"secure_boot_enabled":                 types.BoolType,
		"vtpm_enabled":                        types.BoolType,
		"integrity_monitoring":                types.BoolType,
		"encryption_at_host":                  types.BoolType,
		"confidential_disk_encryption":        types.BoolType,
		"disk_encryption_set_ids":             types.ListType{ElemType: types.StringType},
		"use_dedicated_hosts":                 types.BoolType,
		"dedicated_host_group_id":             types.StringType,
		"dedicated_host_id":                   types.StringType,
		"hibernation_mode":                    types.StringType,
		"boot_diagnostics_enabled":            types.BoolType,
		"boot_diagnostics_storage_ids":        types.ListType{ElemType: types.StringType},
		"watermarking":                        types.ObjectType{AttrTypes: vmDeploymentProfileWatermarkingAttrTypes()},
		"entra_id_groups":                     types.ListType{ElemType: types.StringType},
		"compliance_enforcement":              types.StringType,
		"compliance_timeout":                  types.Int64Type,
		"entra_device_timeout_in_minutes":     types.Int64Type,
		"capacity_reservation_group_ids":      types.ListType{ElemType: types.StringType},
		"preferred_disk_controller_type":      types.StringType,
		"proximity_placement_group_ids":       types.ListType{ElemType: types.StringType},
		"patch_orchestration":                 types.StringType,
		"application_security_group_ids":      types.ListType{ElemType: types.StringType},
		"user_assigned_identity_ids":          types.ListType{ElemType: types.StringType},
		"enable_hevc":                         types.BoolType,
	}
}

func vmDeploymentProfileCertificatesAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"script_signing_certificate_id": types.Int64Type,
	}
}

func vmDeploymentProfileWatermarkingAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"enabled":       types.BoolType,
		"scale":         types.Int64Type,
		"opacity":       types.Int64Type,
		"width_factor":  types.Int64Type,
		"height_factor": types.Int64Type,
	}
}

func vmDeploymentProfileShadowUserAssignmentAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"object_id":   types.StringType,
		"object_type": types.StringType,
	}
}
