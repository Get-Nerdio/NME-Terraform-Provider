package provider

import (
	"context"
	"fmt"
	"math"
	"strconv"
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
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	nmeapi "github.com/nerdio/terraform-provider-nme/internal/client/api"
)

type hostPoolBaseTerraformModel struct {
	ID               types.String                    `tfsdk:"id"`
	ResourceGroupID  types.String                    `tfsdk:"resource_group_id"`
	Name             types.String                    `tfsdk:"name"`
	Workspace        hostPoolWorkspaceTerraformModel `tfsdk:"workspace"`
	Description      types.String                    `tfsdk:"description"`
	FriendlyName     types.String                    `tfsdk:"friendly_name"`
	HostPoolType     types.String                    `tfsdk:"host_pool_type"`
	AppGroupType     types.String                    `tfsdk:"app_group_type"`
	LoadBalancerType types.String                    `tfsdk:"load_balancer_type"`
	AssignmentType   types.String                    `tfsdk:"assignment_type"`
	MaxSessionLimit  types.Int64                     `tfsdk:"max_session_limit"`
	ValidationEnv    types.Bool                      `tfsdk:"validation_env"`
	StartVMOnConnect types.Bool                      `tfsdk:"start_vm_on_connect"`
	AgentUpdate      types.Object                    `tfsdk:"agent_update"`
	Tags             types.Map                       `tfsdk:"tags"`
	AppGroupName     types.String                    `tfsdk:"app_group_name"`
	ActiveDirectory  types.Object                    `tfsdk:"active_directory"`
	FSLogix          types.Object                    `tfsdk:"fslogix"`
	SessionTimeout   types.Object                    `tfsdk:"session_timeout"`
	Tracking         types.Object                    `tfsdk:"tracking"`
	Backup           types.Object                    `tfsdk:"backup"`
	ConsoleConnect   types.Object                    `tfsdk:"console_connect"`
	ScriptedActions  types.Object                    `tfsdk:"scripted_actions"`
	VMDeployment     types.Object                    `tfsdk:"vm_deployment"`
}

type staticHostPoolModel struct {
	ID               types.String                    `tfsdk:"id"`
	ResourceGroupID  types.String                    `tfsdk:"resource_group_id"`
	Name             types.String                    `tfsdk:"name"`
	Workspace        hostPoolWorkspaceTerraformModel `tfsdk:"workspace"`
	Description      types.String                    `tfsdk:"description"`
	FriendlyName     types.String                    `tfsdk:"friendly_name"`
	HostPoolType     types.String                    `tfsdk:"host_pool_type"`
	AppGroupType     types.String                    `tfsdk:"app_group_type"`
	LoadBalancerType types.String                    `tfsdk:"load_balancer_type"`
	AssignmentType   types.String                    `tfsdk:"assignment_type"`
	MaxSessionLimit  types.Int64                     `tfsdk:"max_session_limit"`
	ValidationEnv    types.Bool                      `tfsdk:"validation_env"`
	StartVMOnConnect types.Bool                      `tfsdk:"start_vm_on_connect"`
	AgentUpdate      types.Object                    `tfsdk:"agent_update"`
	Tags             types.Map                       `tfsdk:"tags"`
	AppGroupName     types.String                    `tfsdk:"app_group_name"`
	ActiveDirectory  types.Object                    `tfsdk:"active_directory"`
	FSLogix          types.Object                    `tfsdk:"fslogix"`
	SessionTimeout   types.Object                    `tfsdk:"session_timeout"`
	Tracking         types.Object                    `tfsdk:"tracking"`
	Backup           types.Object                    `tfsdk:"backup"`
	ConsoleConnect   types.Object                    `tfsdk:"console_connect"`
	ScriptedActions  types.Object                    `tfsdk:"scripted_actions"`
	VMDeployment     types.Object                    `tfsdk:"vm_deployment"`
}

type dynamicHostPoolModel struct {
	ID               types.String                    `tfsdk:"id"`
	ResourceGroupID  types.String                    `tfsdk:"resource_group_id"`
	Name             types.String                    `tfsdk:"name"`
	Workspace        hostPoolWorkspaceTerraformModel `tfsdk:"workspace"`
	Description      types.String                    `tfsdk:"description"`
	FriendlyName     types.String                    `tfsdk:"friendly_name"`
	HostPoolType     types.String                    `tfsdk:"host_pool_type"`
	AppGroupType     types.String                    `tfsdk:"app_group_type"`
	LoadBalancerType types.String                    `tfsdk:"load_balancer_type"`
	AssignmentType   types.String                    `tfsdk:"assignment_type"`
	MaxSessionLimit  types.Int64                     `tfsdk:"max_session_limit"`
	ValidationEnv    types.Bool                      `tfsdk:"validation_env"`
	StartVMOnConnect types.Bool                      `tfsdk:"start_vm_on_connect"`
	AgentUpdate      types.Object                    `tfsdk:"agent_update"`
	Tags             types.Map                       `tfsdk:"tags"`
	AppGroupName     types.String                    `tfsdk:"app_group_name"`
	ActiveDirectory  types.Object                    `tfsdk:"active_directory"`
	FSLogix          types.Object                    `tfsdk:"fslogix"`
	SessionTimeout   types.Object                    `tfsdk:"session_timeout"`
	Tracking         types.Object                    `tfsdk:"tracking"`
	Backup           types.Object                    `tfsdk:"backup"`
	ConsoleConnect   types.Object                    `tfsdk:"console_connect"`
	ScriptedActions  types.Object                    `tfsdk:"scripted_actions"`
	VMDeployment     types.Object                    `tfsdk:"vm_deployment"`
	AutoScale        hostPoolAutoScaleTerraformModel `tfsdk:"auto_scale"`
}

type hostPoolWorkspaceTerraformModel struct {
	ID types.String `tfsdk:"id"`
}

type hostPoolADTerraformModel struct {
	ID types.Int64 `tfsdk:"id"`
}

type hostPoolFSLogixTerraformModel struct {
	Enabled types.Bool   `tfsdk:"enabled"`
	ID      types.String `tfsdk:"id"`
}

type hostPoolAutoScaleTerraformModel struct {
	Enabled    types.Bool                       `tfsdk:"enabled"`
	ProfileID  types.String                     `tfsdk:"profile_id"`
	TimezoneID types.String                     `tfsdk:"timezone_id"`
	VMTemplate hostPoolVMTemplateTerraformModel `tfsdk:"vm_template"`
}

type hostPoolVMTemplateTerraformModel struct {
	Prefix                   types.String `tfsdk:"prefix"`
	Size                     types.String `tfsdk:"size"`
	Image                    types.String `tfsdk:"image"`
	StorageType              types.String `tfsdk:"storage_type"`
	ResourceGroupID          types.String `tfsdk:"resource_group_id"`
	LinkedNetworkID          types.String `tfsdk:"linked_network_id"`
	DiskSize                 types.Int64  `tfsdk:"disk_size"`
	DiskPerformanceTier      types.String `tfsdk:"disk_performance_tier"`
	HasEphemeralOSDisk       types.Bool   `tfsdk:"has_ephemeral_os_disk"`
	EphemeralOSDiskPlacement types.String `tfsdk:"ephemeral_os_disk_placement"`
}

type hostPoolSessionTimeoutTerraformModel struct {
	Enabled                  types.Bool  `tfsdk:"enabled"`
	FresetBroken             types.Int64 `tfsdk:"freset_broken"`
	MaxIdleTime              types.Int64 `tfsdk:"max_idle_time"`
	MaxConnectionTime        types.Int64 `tfsdk:"max_connection_time"`
	MaxDisconnectionTime     types.Int64 `tfsdk:"max_disconnection_time"`
	RemoteAppLogoffTimeLimit types.Int64 `tfsdk:"remote_app_logoff_time_limit"`
}

type hostPoolTrackingTerraformModel struct {
	CPUUsage              types.Bool `tfsdk:"cpu_usage"`
	RAMUsage              types.Bool `tfsdk:"ram_usage"`
	AverageActiveSessions types.Bool `tfsdk:"average_active_sessions"`
	UsageViaLogAnalytics  types.Bool `tfsdk:"usage_via_log_analytics"`
}

type hostPoolBackupTerraformModel struct {
	Mode     types.String `tfsdk:"mode"`
	PolicyID types.String `tfsdk:"policy_id"`
}

type hostPoolConsoleConnectTerraformModel struct {
	Enabled types.Bool   `tfsdk:"enabled"`
	Region  types.String `tfsdk:"region"`
}

type hostPoolScriptedActionsTerraformModel struct {
	ProfileID types.String `tfsdk:"profile_id"`
}

type hostPoolVMDeploymentTerraformModel struct {
	AcceleratedNetworkingEnabled types.Bool   `tfsdk:"accelerated_networking_enabled"`
	ForceVMRestart               types.Bool   `tfsdk:"force_vm_restart"`
	EnableTimezoneRedirection    types.Bool   `tfsdk:"enable_timezone_redirection"`
	VMTimezone                   types.String `tfsdk:"vm_timezone"`
	InstallGPUDrivers            types.Bool   `tfsdk:"install_gpu_drivers"`
	UseAvailabilityZones         types.Bool   `tfsdk:"use_availability_zones"`
	ShadowUserAssignments        types.List   `tfsdk:"shadow_user_assignments"`
	IsShadowUsersEnabled         types.Bool   `tfsdk:"is_shadow_users_enabled"`
	EnableVMDeallocation         types.Bool   `tfsdk:"enable_vm_deallocation"`
	InstallCertificates          types.Bool   `tfsdk:"install_certificates"`
	RDPShortpath                 types.String `tfsdk:"rdp_shortpath"`
	ComplianceEnforcement        types.String `tfsdk:"compliance_enforcement"`
	ComplianceTimeout            types.Int64  `tfsdk:"compliance_timeout"`
	EntraIDGroups                types.List   `tfsdk:"entra_id_groups"`
	EntraDeviceTimeoutInMinutes  types.Int64  `tfsdk:"entra_device_timeout_in_minutes"`
	PreferredDiskControllerType  types.String `tfsdk:"preferred_disk_controller_type"`
	ProximityPlacementGroupIDs   types.List   `tfsdk:"proximity_placement_group_ids"`
	ApplicationSecurityGroupIDs  types.List   `tfsdk:"application_security_group_ids"`
	UserAssignedIdentityIDs      types.List   `tfsdk:"user_assigned_identity_ids"`
	AlwaysPromptForPassword      types.Bool   `tfsdk:"always_prompt_for_password"`
	SecurityType                 types.String `tfsdk:"security_type"`
	SecureBootEnabled            types.Bool   `tfsdk:"secure_boot_enabled"`
	VTpmEnabled                  types.Bool   `tfsdk:"vtpm_enabled"`
	IntegrityMonitoring          types.Bool   `tfsdk:"integrity_monitoring"`
	UseDedicatedHosts            types.Bool   `tfsdk:"use_dedicated_hosts"`
	DedicatedHostGroupID         types.String `tfsdk:"dedicated_host_group_id"`
	DedicatedHostID              types.String `tfsdk:"dedicated_host_id"`
	EncryptionAtHost             types.Bool   `tfsdk:"encryption_at_host"`
	ConfidentialDiskEncryption   types.Bool   `tfsdk:"confidential_disk_encryption"`
	DiskEncryptionSetIDs         types.List   `tfsdk:"disk_encryption_set_ids"`
	BootDiagnosticsEnabled       types.Bool   `tfsdk:"boot_diagnostics_enabled"`
	BootDiagnosticsStorageIDs    types.List   `tfsdk:"boot_diagnostics_storage_ids"`
	Watermarking                 types.Object `tfsdk:"watermarking"`
	RunAppPolicies               types.Bool   `tfsdk:"run_app_policies"`
	CapacityReservationGroupIDs  types.List   `tfsdk:"capacity_reservation_group_ids"`
	PatchOrchestration           types.String `tfsdk:"patch_orchestration"`
	EnableHEVC                   types.Bool   `tfsdk:"enable_hevc"`
	EnableAppVClientService      types.Bool   `tfsdk:"enable_appv_client_service"`
}

type hostPoolWatermarkingTerraformModel struct {
	Enabled      types.Bool  `tfsdk:"enabled"`
	Scale        types.Int64 `tfsdk:"scale"`
	Opacity      types.Int64 `tfsdk:"opacity"`
	WidthFactor  types.Int64 `tfsdk:"width_factor"`
	HeightFactor types.Int64 `tfsdk:"height_factor"`
}

type hostPoolShadowUserAssignmentTerraformModel struct {
	ObjectID   types.String `tfsdk:"object_id"`
	ObjectType types.String `tfsdk:"object_type"`
}

type hostPoolAgentUpdateTerraformModel struct {
	TimeZone                        types.String `tfsdk:"time_zone"`
	Type                            types.String `tfsdk:"type"`
	UseSessionHostLocalTime         types.Bool   `tfsdk:"use_session_host_local_time"`
	PowerOnHostsInMaintenanceWindow types.Bool   `tfsdk:"power_on_hosts_in_maintenance_window"`
	ExcludeDrainModeHosts           types.Bool   `tfsdk:"exclude_drain_mode_hosts"`
	PrimaryWindow                   types.Object `tfsdk:"primary_window"`
	SecondaryWindow                 types.Object `tfsdk:"secondary_window"`
}

type hostPoolAgentWindowTerraformModel struct {
	DayOfWeek types.Int64 `tfsdk:"day_of_week"`
	Hour      types.Int64 `tfsdk:"hour"`
}

type hostPoolShapeModel interface {
	baseModel() hostPoolBaseTerraformModel
}

type hostPoolShapeConfigValidator[T hostPoolShapeModel] struct{}
type hostPoolVMDeploymentConfigValidator[T hostPoolShapeModel] struct{}

func staticHostPoolShapeConfigValidator() resource.ConfigValidator {
	return hostPoolShapeConfigValidator[staticHostPoolModel]{}
}

func dynamicHostPoolShapeConfigValidator() resource.ConfigValidator {
	return hostPoolShapeConfigValidator[dynamicHostPoolModel]{}
}

func staticHostPoolVMDeploymentConfigValidator() resource.ConfigValidator {
	return hostPoolVMDeploymentConfigValidator[staticHostPoolModel]{}
}

func dynamicHostPoolVMDeploymentConfigValidator() resource.ConfigValidator {
	return hostPoolVMDeploymentConfigValidator[dynamicHostPoolModel]{}
}

func (v hostPoolShapeConfigValidator[T]) Description(context.Context) string {
	return "Validates host_pool_type combinations with app_group_type, assignment_type, and load_balancer_type."
}

func (v hostPoolShapeConfigValidator[T]) MarkdownDescription(context.Context) string {
	return "Validates `host_pool_type` combinations with `app_group_type`, `assignment_type`, and `load_balancer_type`."
}

func (v hostPoolShapeConfigValidator[T]) ValidateResource(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var model T
	resp.Diagnostics.Append(req.Config.Get(ctx, &model)...)
	if resp.Diagnostics.HasError() {
		return
	}

	validateHostPoolMaxSessionLimitConfig(model.baseModel(), &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	validateHostPoolFSLogixConfig(ctx, model.baseModel().FSLogix, &resp.Diagnostics)

	validateHostPoolShape(model.baseModel(), &resp.Diagnostics)
}

func (v hostPoolVMDeploymentConfigValidator[T]) Description(context.Context) string {
	return "Validates VM deployment configuration combinations."
}

func (v hostPoolVMDeploymentConfigValidator[T]) MarkdownDescription(context.Context) string {
	return "Validates `vm_deployment` configuration combinations."
}

func (v hostPoolVMDeploymentConfigValidator[T]) ValidateResource(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var model T
	resp.Diagnostics.Append(req.Config.Get(ctx, &model)...)
	if resp.Diagnostics.HasError() {
		return
	}

	vmDeployment, ok := expandObject[hostPoolVMDeploymentTerraformModel](ctx, model.baseModel().VMDeployment, &resp.Diagnostics)
	if !ok || resp.Diagnostics.HasError() {
		return
	}

	validateHostPoolVMDeploymentConfig(ctx, vmDeployment, &resp.Diagnostics)
}

func (m staticHostPoolModel) baseModel() hostPoolBaseTerraformModel {
	return hostPoolBaseTerraformModel{
		ID:               m.ID,
		ResourceGroupID:  m.ResourceGroupID,
		Name:             m.Name,
		Workspace:        m.Workspace,
		Description:      m.Description,
		FriendlyName:     m.FriendlyName,
		HostPoolType:     m.HostPoolType,
		AppGroupType:     m.AppGroupType,
		LoadBalancerType: m.LoadBalancerType,
		AssignmentType:   m.AssignmentType,
		MaxSessionLimit:  m.MaxSessionLimit,
		ValidationEnv:    m.ValidationEnv,
		StartVMOnConnect: m.StartVMOnConnect,
		AgentUpdate:      m.AgentUpdate,
		Tags:             m.Tags,
		AppGroupName:     m.AppGroupName,
		ActiveDirectory:  m.ActiveDirectory,
		FSLogix:          m.FSLogix,
		SessionTimeout:   m.SessionTimeout,
		Tracking:         m.Tracking,
		Backup:           m.Backup,
		ConsoleConnect:   m.ConsoleConnect,
		ScriptedActions:  m.ScriptedActions,
		VMDeployment:     m.VMDeployment,
	}
}

func (m dynamicHostPoolModel) baseModel() hostPoolBaseTerraformModel {
	return hostPoolBaseTerraformModel{
		ID:               m.ID,
		ResourceGroupID:  m.ResourceGroupID,
		Name:             m.Name,
		Workspace:        m.Workspace,
		Description:      m.Description,
		FriendlyName:     m.FriendlyName,
		HostPoolType:     m.HostPoolType,
		AppGroupType:     m.AppGroupType,
		LoadBalancerType: m.LoadBalancerType,
		AssignmentType:   m.AssignmentType,
		MaxSessionLimit:  m.MaxSessionLimit,
		ValidationEnv:    m.ValidationEnv,
		StartVMOnConnect: m.StartVMOnConnect,
		AgentUpdate:      m.AgentUpdate,
		Tags:             m.Tags,
		AppGroupName:     m.AppGroupName,
		ActiveDirectory:  m.ActiveDirectory,
		FSLogix:          m.FSLogix,
		SessionTimeout:   m.SessionTimeout,
		Tracking:         m.Tracking,
		Backup:           m.Backup,
		ConsoleConnect:   m.ConsoleConnect,
		ScriptedActions:  m.ScriptedActions,
		VMDeployment:     m.VMDeployment,
	}
}

func staticHostPoolModelFromBase(base hostPoolBaseTerraformModel) staticHostPoolModel {
	return staticHostPoolModel{
		ID:               base.ID,
		ResourceGroupID:  base.ResourceGroupID,
		Name:             base.Name,
		Workspace:        base.Workspace,
		Description:      base.Description,
		FriendlyName:     base.FriendlyName,
		HostPoolType:     base.HostPoolType,
		AppGroupType:     base.AppGroupType,
		LoadBalancerType: base.LoadBalancerType,
		AssignmentType:   base.AssignmentType,
		MaxSessionLimit:  base.MaxSessionLimit,
		ValidationEnv:    base.ValidationEnv,
		StartVMOnConnect: base.StartVMOnConnect,
		AgentUpdate:      base.AgentUpdate,
		Tags:             base.Tags,
		AppGroupName:     base.AppGroupName,
		ActiveDirectory:  base.ActiveDirectory,
		FSLogix:          base.FSLogix,
		SessionTimeout:   base.SessionTimeout,
		Tracking:         base.Tracking,
		Backup:           base.Backup,
		ConsoleConnect:   base.ConsoleConnect,
		ScriptedActions:  base.ScriptedActions,
		VMDeployment:     base.VMDeployment,
	}
}

func dynamicHostPoolModelFromBase(base hostPoolBaseTerraformModel, autoScale hostPoolAutoScaleTerraformModel) dynamicHostPoolModel {
	return dynamicHostPoolModel{
		ID:               base.ID,
		ResourceGroupID:  base.ResourceGroupID,
		Name:             base.Name,
		Workspace:        base.Workspace,
		Description:      base.Description,
		FriendlyName:     base.FriendlyName,
		HostPoolType:     base.HostPoolType,
		AppGroupType:     base.AppGroupType,
		LoadBalancerType: base.LoadBalancerType,
		AssignmentType:   base.AssignmentType,
		MaxSessionLimit:  base.MaxSessionLimit,
		ValidationEnv:    base.ValidationEnv,
		StartVMOnConnect: base.StartVMOnConnect,
		AgentUpdate:      base.AgentUpdate,
		Tags:             base.Tags,
		AppGroupName:     base.AppGroupName,
		ActiveDirectory:  base.ActiveDirectory,
		FSLogix:          base.FSLogix,
		SessionTimeout:   base.SessionTimeout,
		Tracking:         base.Tracking,
		Backup:           base.Backup,
		ConsoleConnect:   base.ConsoleConnect,
		ScriptedActions:  base.ScriptedActions,
		VMDeployment:     base.VMDeployment,
		AutoScale:        autoScale,
	}
}

func hostPoolBaseSchemaAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"id": schema.StringAttribute{
			Computed:            true,
			MarkdownDescription: "Azure host pool ID in the form `/subscriptions/{subscription_id}/resourceGroups/{resource_group}/providers/Microsoft.DesktopVirtualization/hostPools/{name}`.",
			PlanModifiers: []planmodifier.String{
				stringplanmodifier.UseStateForUnknown(),
			},
		},
		"resource_group_id": schema.StringAttribute{
			Required:            true,
			MarkdownDescription: "Azure resource group ID that contains the host pool. This can reference `nme_linked_resource_group.example.id` or `data.nme_linked_resource_group.example.id`.",
			PlanModifiers: []planmodifier.String{
				stringplanmodifier.RequiresReplace(),
			},
		},
		"name": schema.StringAttribute{
			Required:            true,
			MarkdownDescription: "Azure Virtual Desktop host pool name.",
			PlanModifiers: []planmodifier.String{
				stringplanmodifier.RequiresReplace(),
			},
		},
		"workspace": hostPoolWorkspaceSchema(),
		"description": schema.StringAttribute{
			Required:            true,
			MarkdownDescription: "Host pool description. Updated in place via the AVD properties endpoint.",
		},
		"friendly_name": schema.StringAttribute{
			Required:            true,
			MarkdownDescription: "Host pool friendly name.",
		},
		"host_pool_type": schema.StringAttribute{
			Required:            true,
			MarkdownDescription: "Host pool type.",
			Validators: []validator.String{
				stringvalidator.OneOf(string(hostPoolTypePersonal), string(hostPoolTypePooled)),
			},
			PlanModifiers: []planmodifier.String{
				stringplanmodifier.RequiresReplace(),
			},
		},
		"app_group_type": schema.StringAttribute{
			Required:            true,
			MarkdownDescription: "Application group type created with the host pool. Personal host pools can only use Desktop app groups; pooled host pools can use either Desktop or RemoteApp app groups.",
			Validators: []validator.String{
				stringvalidator.OneOf(string(hostPoolAppGroupTypeDesktop), string(hostPoolAppGroupTypeRemoteApp)),
			},
			PlanModifiers: []planmodifier.String{
				stringplanmodifier.RequiresReplace(),
			},
		},
		"load_balancer_type": schema.StringAttribute{
			Required:            true,
			MarkdownDescription: "Load balancing algorithm. BreadthFirst or DepthFirst for pooled host pools; Persistent or MultiplePersistent for personal host pools.",
			Validators: []validator.String{
				stringvalidator.OneOf(
					string(nmeapi.HostLoadBalancingEnumBreadthFirst),
					string(nmeapi.HostLoadBalancingEnumDepthFirst),
					string(nmeapi.HostLoadBalancingEnumPersistent),
					string(nmeapi.HostLoadBalancingEnumMultiplePersistent),
				),
			},
			PlanModifiers: []planmodifier.String{
				stringplanmodifier.RequiresReplace(),
			},
		},
		"assignment_type": schema.StringAttribute{
			Optional:            true,
			MarkdownDescription: "Personal host pool assignment type. Omit for pooled host pools.",
			Validators: []validator.String{
				stringvalidator.OneOf(
					string(nmeapi.PersonalHostPoolAssignmentTypeAutomatic),
					string(nmeapi.PersonalHostPoolAssignmentTypeDirect),
				),
			},
		},
		"max_session_limit": schema.Int64Attribute{
			Optional:            true,
			Computed:            true,
			MarkdownDescription: "Maximum number of sessions per session host for pooled host pools. Omit for personal host pools; if the API returns a value for a personal host pool, Terraform records it as read-only state.",
			Validators: []validator.Int64{
				int64validator.Between(1, math.MaxInt32),
			},
			PlanModifiers: []planmodifier.Int64{
				int64planmodifier.UseStateForUnknown(),
			},
		},
		"validation_env": schema.BoolAttribute{
			Required:            true,
			MarkdownDescription: "Whether this is a validation environment host pool.",
		},
		"start_vm_on_connect": schema.BoolAttribute{
			Optional:            true,
			MarkdownDescription: "Auto-start host on connect.",
		},
		"agent_update": hostPoolAgentUpdateSchema(),
		"tags": schema.MapAttribute{
			Optional:            true,
			ElementType:         types.StringType,
			MarkdownDescription: "Azure tags to apply to the host pool. Updated in place; existing AVD objects and VMs are re-tagged.",
		},
		"app_group_name": schema.StringAttribute{
			Optional:            true,
			MarkdownDescription: "Application group name to use when creating the host pool. Changing this forces a new resource.",
			PlanModifiers: []planmodifier.String{
				stringplanmodifier.RequiresReplace(),
			},
		},
		"active_directory": hostPoolActiveDirectorySchema(),
		"fslogix":          hostPoolFSLogixSchema(),
		"session_timeout":  hostPoolSessionTimeoutSchema(),
		"tracking":         hostPoolTrackingSchema(),
		"backup":           hostPoolBackupSchema(),
		"console_connect":  hostPoolConsoleConnectSchema(),
		"scripted_actions": hostPoolScriptedActionsSchema(),
		"vm_deployment":    hostPoolVMDeploymentSchema(),
	}
}

func hostPoolVMDeploymentSchema() schema.SingleNestedAttribute {
	boolAttr := func(desc string) schema.BoolAttribute {
		return schema.BoolAttribute{Optional: true, MarkdownDescription: desc}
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

	return schema.SingleNestedAttribute{
		Optional:            true,
		MarkdownDescription: "VM deployment configuration for session hosts created in this host pool. Deprecated scripted actions are managed by the root `scripted_actions` block instead.",
		Attributes: map[string]schema.Attribute{
			"accelerated_networking_enabled":  boolAttr("Use accelerated networking when possible."),
			"force_vm_restart":                boolAttr("Restart VMs at the end of creation."),
			"enable_timezone_redirection":     boolAttr("Enable time zone redirection."),
			"vm_timezone":                     stringAttr("Windows time zone to set on created VMs."),
			"install_gpu_drivers":             boolAttr("Install GPU drivers for VMs with discrete GPU cards."),
			"use_availability_zones":          boolAttr("Distribute VMs across availability zones in the Azure region."),
			"shadow_user_assignments":         hostPoolShadowUserAssignmentsSchema(),
			"is_shadow_users_enabled":         boolAttr("Allow session shadowing for non-admin users."),
			"enable_vm_deallocation":          boolAttr("Enable automatic deallocation of stopped VMs."),
			"install_certificates":            boolAttr("Install App Attach certificates when available."),
			"rdp_shortpath":                   schema.StringAttribute{Optional: true, MarkdownDescription: "RDP Shortpath behavior.", Validators: []validator.String{stringvalidator.OneOf(string(nmeapi.RdpShortpathOptionDoNothing), string(nmeapi.RdpShortpathOptionForceEnable), string(nmeapi.RdpShortpathOptionForceDisable))}},
			"compliance_enforcement":          schema.StringAttribute{Optional: true, MarkdownDescription: "Intune compliance enforcement mode.", Validators: []validator.String{stringvalidator.OneOf(string(nmeapi.ComplianceEnforcementNone), string(nmeapi.ComplianceEnforcementCompliancePoliciesOnly), string(nmeapi.ComplianceEnforcementAllIntunePolicies))}},
			"compliance_timeout":              schema.Int64Attribute{Optional: true, MarkdownDescription: "Compliance timeout in hours.", Validators: []validator.Int64{int64validator.Between(1, 24)}},
			"entra_id_groups":                 stringListAttr("Default Entra group IDs assigned to new session hosts."),
			"entra_device_timeout_in_minutes": schema.Int64Attribute{Optional: true, MarkdownDescription: "Entra device timeout in minutes.", Validators: []validator.Int64{int64validator.Between(1, 120)}},
			"preferred_disk_controller_type":  schema.StringAttribute{Optional: true, MarkdownDescription: "Preferred disk controller type.", Validators: []validator.String{stringvalidator.OneOf(string(nmeapi.DiskControllerTypeSCSI), string(nmeapi.DiskControllerTypeNVMe))}},
			"proximity_placement_group_ids":   stringListAttr("Proximity Placement Group IDs where newly created VMs can be placed."),
			"application_security_group_ids":  stringListAttrAtMost("Application Security Group IDs to associate with session host NICs.", 10),
			"user_assigned_identity_ids":      stringListAttrAtMost("User-assigned managed identity ARM IDs to attach to session host VMs.", 10),
			"always_prompt_for_password":      boolAttr("Prompt users for passwords when logging on to Remote Desktop Services."),
			"security_type":                   schema.StringAttribute{Optional: true, MarkdownDescription: "Trusted launch or Confidential security type.", Validators: []validator.String{stringvalidator.OneOf(string(nmeapi.SecurityTypeNone), string(nmeapi.SecurityTypeTrustedLaunch), string(nmeapi.SecurityTypeConfidential))}},
			"secure_boot_enabled":             boolAttr("Enable secure boot when supported by the security type."),
			"vtpm_enabled":                    boolAttr("Enable vTPM when supported by the security type."),
			"integrity_monitoring":            boolAttr("Enable integrity monitoring when supported by the security type."),
			"use_dedicated_hosts":             boolAttr("Place VMs on Dedicated Hosts."),
			"dedicated_host_group_id":         stringAttr("Dedicated Host Group resource ID."),
			"dedicated_host_id":               stringAttr("Dedicated Host resource ID."),
			"encryption_at_host":              boolAttr("Enable encryption at host."),
			"confidential_disk_encryption":    boolAttr("Enable confidential disk encryption."),
			"disk_encryption_set_ids":         stringListAttr("Disk encryption set IDs for customer-managed keys."),
			"boot_diagnostics_enabled":        boolAttr("Enable boot diagnostics."),
			"boot_diagnostics_storage_ids":    stringListAttr("Storage account IDs for boot diagnostics."),
			"watermarking":                    hostPoolWatermarkingSchema(),
			"run_app_policies":                boolAttr("Install applications."),
			"capacity_reservation_group_ids":  stringListAttr("On-demand Capacity Reservation Group IDs."),
			"patch_orchestration":             schema.StringAttribute{Optional: true, MarkdownDescription: "Patch orchestration mode.", Validators: []validator.String{stringvalidator.OneOf(string(nmeapi.PatchOrchestrationDefault), string(nmeapi.PatchOrchestrationManual), string(nmeapi.PatchOrchestrationAutomaticByOS), string(nmeapi.PatchOrchestrationAutomaticByPlatform))}},
			"enable_hevc":                     boolAttr("Enable H.265 encoding on supported VM sizes."),
			"enable_appv_client_service":      boolAttr("Enable the App-V client service."),
		},
	}
}

func hostPoolShadowUserAssignmentsSchema() schema.ListNestedAttribute {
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

func hostPoolWatermarkingSchema() schema.SingleNestedAttribute {
	return schema.SingleNestedAttribute{
		Optional:            true,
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

func hostPoolScriptedActionsSchema() schema.SingleNestedAttribute {
	return schema.SingleNestedAttribute{
		Optional:            true,
		MarkdownDescription: "Scripted action profile assignment for this host pool.",
		Attributes: map[string]schema.Attribute{
			"profile_id": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Hostpool scripted action profile ID assigned to this host pool. This can reference `nme_scripted_action_profile.example.id` or `data.nme_scripted_action_profile.example.id`.",
			},
		},
	}
}

func hostPoolSessionTimeoutSchema() schema.SingleNestedAttribute {
	timeoutAttr := func(desc string) schema.Int64Attribute {
		return schema.Int64Attribute{Optional: true, MarkdownDescription: desc}
	}
	return schema.SingleNestedAttribute{
		Optional:            true,
		MarkdownDescription: "Session timeout configuration. Timer values are minutes; `-1` disables and `0` means never/immediately. Omit a timer to leave it unconfigured.",
		Attributes: map[string]schema.Attribute{
			"enabled": schema.BoolAttribute{
				Required:            true,
				MarkdownDescription: "Whether session timeouts are enabled for this host pool.",
			},
			"freset_broken":                timeoutAttr("Force logoff (Log off, instead of disconnecting, ACTIVE and IDLE sessions). `-1` disabled, `1` enabled."),
			"max_idle_time":                timeoutAttr("Disconnect IDLE sessions timeout (minutes). `-1` disabled, `0` never."),
			"max_connection_time":          timeoutAttr("Disconnect ACTIVE sessions timeout (minutes). `-1` disabled, `0` never."),
			"max_disconnection_time":       timeoutAttr("Log off DISCONNECTED sessions timeout (minutes). `-1` disabled, `0` never."),
			"remote_app_logoff_time_limit": timeoutAttr("Log off empty RemoteApp sessions timeout (minutes). `-1` disabled, `0` immediately."),
		},
	}
}

func hostPoolTrackingSchema() schema.SingleNestedAttribute {
	boolAttr := func(desc string) schema.BoolAttribute {
		return schema.BoolAttribute{Optional: true, MarkdownDescription: desc}
	}
	return schema.SingleNestedAttribute{
		Optional:            true,
		MarkdownDescription: "Usage tracking configuration for this host pool.",
		Attributes: map[string]schema.Attribute{
			"cpu_usage":               boolAttr("Track CPU usage."),
			"ram_usage":               boolAttr("Track RAM usage."),
			"average_active_sessions": boolAttr("Track average active sessions."),
			"usage_via_log_analytics": boolAttr("Track usage via Log Analytics."),
		},
	}
}

func hostPoolBackupSchema() schema.SingleNestedAttribute {
	return schema.SingleNestedAttribute{
		Optional:            true,
		MarkdownDescription: "Backup configuration for this host pool.",
		Attributes: map[string]schema.Attribute{
			"mode": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Backup mode.",
				Validators: []validator.String{
					stringvalidator.OneOf(
						string(nmeapi.HostPoolBackupModeIgnore),
						string(nmeapi.HostPoolBackupModeTurnOff),
						string(nmeapi.HostPoolBackupModeTurnOn),
					),
				},
			},
			"policy_id": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Backup policy ID.",
			},
		},
	}
}

func hostPoolConsoleConnectSchema() schema.SingleNestedAttribute {
	return schema.SingleNestedAttribute{
		Optional:            true,
		MarkdownDescription: "Console connect configuration for this host pool.",
		Attributes: map[string]schema.Attribute{
			"enabled": schema.BoolAttribute{
				Required:            true,
				MarkdownDescription: "Whether console connect is enabled.",
			},
			"region": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Console connect region.",
				Validators: []validator.String{
					stringvalidator.OneOf(
						string(nmeapi.ConsoleConnectLocationUS),
						string(nmeapi.ConsoleConnectLocationEU),
						string(nmeapi.ConsoleConnectLocationCA),
						string(nmeapi.ConsoleConnectLocationAU),
						string(nmeapi.ConsoleConnectLocationUK),
					),
				},
			},
		},
	}
}

func hostPoolAgentUpdateSchema() schema.SingleNestedAttribute {
	return schema.SingleNestedAttribute{
		Optional:            true,
		MarkdownDescription: "AVD agent update (maintenance window) configuration.",
		Attributes: map[string]schema.Attribute{
			"time_zone": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Maintenance window time zone (Windows time zone ID).",
			},
			"type": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Agent update type.",
				Validators: []validator.String{
					stringvalidator.OneOf(
						string(nmeapi.AvdAgentUpdateTypeEnumDefault),
						string(nmeapi.AvdAgentUpdateTypeEnumScheduled),
					),
				},
			},
			"use_session_host_local_time": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Use the session host local time for the maintenance window.",
			},
			"power_on_hosts_in_maintenance_window": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Power on hosts during the maintenance window.",
			},
			"exclude_drain_mode_hosts": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Exclude hosts in drain mode from the maintenance window.",
			},
			"primary_window":   hostPoolAgentWindowSchema(),
			"secondary_window": hostPoolAgentWindowSchema(),
		},
	}
}

func hostPoolAgentWindowSchema() schema.SingleNestedAttribute {
	return schema.SingleNestedAttribute{
		Optional:            true,
		MarkdownDescription: "Maintenance window schedule.",
		Attributes: map[string]schema.Attribute{
			"day_of_week": schema.Int64Attribute{
				Required:            true,
				MarkdownDescription: "Day of week (0 = Sunday through 6 = Saturday).",
				Validators: []validator.Int64{
					int64validator.Between(0, 6),
				},
			},
			"hour": schema.Int64Attribute{
				Required:            true,
				MarkdownDescription: "Hour of day (0-23).",
				Validators: []validator.Int64{
					int64validator.Between(0, 23),
				},
			},
		},
	}
}

func hostPoolWorkspaceSchema() schema.SingleNestedAttribute {
	return schema.SingleNestedAttribute{
		Required:            true,
		MarkdownDescription: "Workspace associated with this host pool.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Azure workspace ID in the form `/subscriptions/{subscription_id}/resourceGroups/{resource_group}/providers/Microsoft.DesktopVirtualization/workspaces/{name}`. This can reference `nme_workspace.example.id` or `data.nme_workspace.example.id`.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
		},
	}
}

func hostPoolActiveDirectorySchema() schema.SingleNestedAttribute {
	return schema.SingleNestedAttribute{
		Optional:            true,
		MarkdownDescription: "Predefined Active Directory configuration for this host pool. Omit this object to use the default NME configuration.",
		Attributes: map[string]schema.Attribute{
			"id": schema.Int64Attribute{
				Required:            true,
				MarkdownDescription: "Predefined Active Directory configuration ID. This can reference `data.nme_ad_config.example.id`.",
			},
		},
	}
}

func hostPoolFSLogixSchema() schema.SingleNestedAttribute {
	return schema.SingleNestedAttribute{
		Optional:            true,
		MarkdownDescription: "FSLogix configuration for this host pool. Omit this object to leave FSLogix disabled.",
		Attributes: map[string]schema.Attribute{
			"enabled": schema.BoolAttribute{
				Required:            true,
				MarkdownDescription: "Whether FSLogix is enabled for this host pool.",
			},
			"id": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Predefined FSLogix profile ID. Required when `enabled` is true. This can reference `nme_fslogix_profile.example.id` or `data.nme_fslogix_profile.example.id`.",
			},
		},
	}
}

func hostPoolAutoScaleSchema() schema.SingleNestedAttribute {
	return schema.SingleNestedAttribute{
		Required:            true,
		MarkdownDescription: "Dynamic host pool auto-scale binding. Profile details are managed by `nme_auto_scale_profile`; this resource stores only host-pool-bound values.",
		Attributes: map[string]schema.Attribute{
			"enabled": schema.BoolAttribute{
				Required:            true,
				MarkdownDescription: "Whether auto-scale is enabled after the dynamic host pool is configured.",
			},
			"profile_id": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Predefined Auto Scale profile ID assigned as the primary profile for this host pool. This can reference `nme_auto_scale_profile.example.id` or `data.nme_auto_scale_profile.example.id`.",
			},
			"timezone_id": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Windows time zone ID used by the dynamic host pool auto-scale configuration.",
			},
			"vm_template": hostPoolVMTemplateSchema(),
		},
	}
}

func hostPoolVMTemplateSchema() schema.SingleNestedAttribute {
	return schema.SingleNestedAttribute{
		Required:            true,
		MarkdownDescription: "VM template values bound directly to the dynamic host pool.",
		Attributes: map[string]schema.Attribute{
			"prefix": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Session host name prefix.",
			},
			"size": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Azure VM size for session hosts.",
			},
			"image": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Image identifier used for new session hosts.",
			},
			"storage_type": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "OS disk storage type.",
			},
			"resource_group_id": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Azure resource group ID where session hosts are created. This can reference `nme_linked_resource_group.example.id` or `data.nme_linked_resource_group.example.id`.",
			},
			"linked_network_id": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Azure subnet ID for session hosts in the form `/subscriptions/{subscription_id}/resourceGroups/{resource_group}/providers/Microsoft.Network/virtualNetworks/{name}/subnets/{subnet}`. This can reference `nme_linked_network.example.id` or `data.nme_linked_network.example.id`.",
			},
			"disk_size": schema.Int64Attribute{
				Optional:            true,
				MarkdownDescription: "OS disk size in GB.",
			},
			"disk_performance_tier": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "OS disk performance tier.",
			},
			"has_ephemeral_os_disk": schema.BoolAttribute{
				Optional:            true,
				MarkdownDescription: "Whether session hosts use ephemeral OS disks.",
			},
			"ephemeral_os_disk_placement": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Ephemeral OS disk placement.",
				Validators: []validator.String{
					stringvalidator.OneOf(
						string(nmeapi.EphemeralOSDiskPlacementEnumCacheDisk),
						string(nmeapi.EphemeralOSDiskPlacementEnumResourceDisk),
						string(nmeapi.EphemeralOSDiskPlacementEnumNvmeDisk),
					),
				},
			},
		},
	}
}

func expandStaticHostPoolSpec(ctx context.Context, model staticHostPoolModel, diags *diag.Diagnostics) hostPoolStaticSpec {
	return hostPoolStaticSpec{Base: expandHostPoolBaseTerraform(ctx, model.baseModel(), diags)}
}

func expandDynamicHostPoolSpec(ctx context.Context, model dynamicHostPoolModel, diags *diag.Diagnostics) hostPoolDynamicSpec {
	return hostPoolDynamicSpec{
		Base:      expandHostPoolBaseTerraform(ctx, model.baseModel(), diags),
		AutoScale: expandHostPoolAutoScaleTerraform(model.AutoScale, diags),
	}
}

func expandHostPoolBaseTerraform(ctx context.Context, model hostPoolBaseTerraformModel, diags *diag.Diagnostics) hostPoolBaseSpec {
	workspaceID := expandHostPoolWorkspaceTerraform(model.Workspace, diags)
	resourceGroupID, err := parseARMResourceGroupID(model.ResourceGroupID.ValueString())
	if err != nil {
		diags.AddAttributeError(path.Root("resource_group_id"), "Invalid host pool resource group ID", err.Error())
		return hostPoolBaseSpec{WorkspaceID: workspaceID}
	}
	validateHostPoolShape(model, diags)

	return hostPoolBaseSpec{
		ID: azureHostPoolID{
			SubscriptionID: resourceGroupID.SubscriptionID,
			ResourceGroup:  resourceGroupID.ResourceGroup,
			Name:           strings.TrimSpace(model.Name.ValueString()),
		},
		WorkspaceID:      workspaceID,
		Description:      hostPoolStringValue(model.Description),
		FriendlyName:     hostPoolStringValue(model.FriendlyName),
		HostPoolType:     hostPoolType(hostPoolStringValue(model.HostPoolType)),
		AppGroupType:     hostPoolAppGroupType(hostPoolStringValue(model.AppGroupType)),
		LoadBalancerType: hostPoolStringValue(model.LoadBalancerType),
		AssignmentType:   hostPoolOptionalString(model.AssignmentType),
		MaxSessionLimit:  hostPoolOptionalInt32(model.MaxSessionLimit, path.Root("max_session_limit"), diags),
		ValidationEnv:    model.ValidationEnv.ValueBool(),
		StartVMOnConnect: hostPoolOptionalBool(model.StartVMOnConnect),
		AgentUpdate:      expandHostPoolAgentUpdateTerraform(ctx, model.AgentUpdate, diags),
		Tags:             expandHostPoolTags(ctx, model.Tags, diags),
		AppGroupName:     hostPoolStringValue(model.AppGroupName),
		AD:               expandHostPoolADTerraform(ctx, model.ActiveDirectory, diags),
		FSLogix:          expandHostPoolFSLogixTerraform(ctx, model.FSLogix, diags),
		SessionTimeout:   expandHostPoolSessionTimeoutTerraform(ctx, model.SessionTimeout, diags),
		Tracking:         expandHostPoolTrackingTerraform(ctx, model.Tracking, diags),
		Backup:           expandHostPoolBackupTerraform(ctx, model.Backup, diags),
		ConsoleConnect:   expandHostPoolConsoleConnectTerraform(ctx, model.ConsoleConnect, diags),
		ScriptedActions:  expandHostPoolScriptedActionsTerraform(ctx, model.ScriptedActions, diags),
		VMDeployment:     expandHostPoolVMDeploymentTerraform(ctx, model.VMDeployment, diags),
	}
}

func validateHostPoolMaxSessionLimitConfig(model hostPoolBaseTerraformModel, diags *diag.Diagnostics) {
	hostPoolTypeString := hostPoolStringValue(model.HostPoolType)
	if model.HostPoolType.IsUnknown() || hostPoolTypeString != string(hostPoolTypePersonal) {
		return
	}
	if model.MaxSessionLimit.IsNull() || model.MaxSessionLimit.IsUnknown() {
		return
	}
	diags.AddAttributeError(
		path.Root("max_session_limit"),
		"Invalid max session limit",
		"Personal host pools do not support managing max_session_limit. Omit max_session_limit for personal host pools.",
	)
}

func validateHostPoolShape(model hostPoolBaseTerraformModel, diags *diag.Diagnostics) {
	hostPoolTypeString := hostPoolStringValue(model.HostPoolType)
	if model.HostPoolType.IsUnknown() || hostPoolTypeString == "" {
		return
	}

	hostPoolTypeValue := hostPoolType(hostPoolTypeString)
	appGroupTypeString := hostPoolStringValue(model.AppGroupType)
	appGroupTypeValue := hostPoolAppGroupType(appGroupTypeString)
	loadBalancerType := hostPoolStringValue(model.LoadBalancerType)
	assignmentType := hostPoolStringValue(model.AssignmentType)
	assignmentTypeReady := !model.AssignmentType.IsUnknown()
	assignmentTypeSet := assignmentTypeReady && assignmentType != ""

	switch hostPoolTypeValue {
	case hostPoolTypePersonal:
		if !model.AppGroupType.IsUnknown() && appGroupTypeString != "" && appGroupTypeValue != hostPoolAppGroupTypeDesktop {
			diags.AddAttributeError(path.Root("app_group_type"), "Invalid app group type", "Personal host pools can only use Desktop app groups.")
		}
		if assignmentTypeReady && !assignmentTypeSet {
			diags.AddAttributeError(path.Root("assignment_type"), "Missing assignment type", "Set assignment_type to Direct or Automatic for personal host pools.")
		}
		if !model.LoadBalancerType.IsUnknown() && assignmentTypeSet && loadBalancerType == string(nmeapi.HostLoadBalancingEnumMultiplePersistent) && assignmentType != string(nmeapi.PersonalHostPoolAssignmentTypeDirect) {
			diags.AddAttributeError(path.Root("load_balancer_type"), "Invalid load balancer type combination", "MultiplePersistent load balancing requires Direct assignment type.")
		}
		if !model.LoadBalancerType.IsUnknown() && loadBalancerType != "" && loadBalancerType != string(nmeapi.HostLoadBalancingEnumPersistent) && loadBalancerType != string(nmeapi.HostLoadBalancingEnumMultiplePersistent) {
			diags.AddAttributeError(path.Root("load_balancer_type"), "Invalid load balancer type", "Personal host pools require Persistent or MultiplePersistent load balancing.")
		}
	case hostPoolTypePooled:
		if assignmentTypeSet {
			diags.AddAttributeError(path.Root("assignment_type"), "Invalid assignment type", "Omit assignment_type for pooled host pools.")
		}
		if !model.LoadBalancerType.IsUnknown() && loadBalancerType != "" && loadBalancerType != string(nmeapi.HostLoadBalancingEnumBreadthFirst) && loadBalancerType != string(nmeapi.HostLoadBalancingEnumDepthFirst) {
			diags.AddAttributeError(path.Root("load_balancer_type"), "Invalid load balancer type", "Pooled host pools require BreadthFirst or DepthFirst load balancing.")
		}
	}
}

func validateHostPoolFSLogixConfig(ctx context.Context, fslogix types.Object, diags *diag.Diagnostics) {
	if fslogix.IsNull() || fslogix.IsUnknown() {
		return
	}

	model, ok := expandObject[hostPoolFSLogixTerraformModel](ctx, fslogix, diags)
	if !ok {
		return
	}

	enabled, enabledKnown := hostPoolValidationBool(model.Enabled)
	if !enabledKnown {
		return
	}

	idValue, idKnown := hostPoolValidationString(model.ID)
	idProvided := model.ID.IsUnknown() || (idKnown && idValue != "")

	switch {
	case enabled && idKnown && !idProvided:
		diags.AddAttributeError(
			path.Root("fslogix").AtName("id"),
			"Missing FSLogix profile ID",
			"Set `fslogix.id` when `fslogix.enabled` is true.",
		)
	case !enabled && idProvided:
		diags.AddAttributeError(
			path.Root("fslogix").AtName("id"),
			"Unexpected FSLogix profile ID",
			"Remove `fslogix.id` when `fslogix.enabled` is false. FSLogix must be enabled to assign a profile; the ID is ignored while FSLogix is disabled.",
		)
	}
}

func validateHostPoolVMDeploymentConfig(ctx context.Context, model hostPoolVMDeploymentTerraformModel, diags *diag.Diagnostics) {
	root := path.Root("vm_deployment")
	useDedicatedHosts, useDedicatedHostsKnown := hostPoolValidationBool(model.UseDedicatedHosts)
	useAvailabilityZones, useAvailabilityZonesKnown := hostPoolValidationBool(model.UseAvailabilityZones)
	securityType, securityTypeKnown := hostPoolValidationString(model.SecurityType)
	vtpmEnabled, vtpmEnabledKnown := hostPoolValidationBool(model.VTpmEnabled)
	secureBootEnabled, secureBootEnabledKnown := hostPoolValidationBool(model.SecureBootEnabled)

	if useDedicatedHostsKnown && useDedicatedHosts {
		if useAvailabilityZonesKnown && useAvailabilityZones {
			diags.AddAttributeError(root.AtName("use_availability_zones"), "Invalid VM deployment combination", "Availability Zones and Dedicated Hosts cannot be used at the same time.")
		}
		if capacityReservationGroups, ok := hostPoolValidationStringList(ctx, model.CapacityReservationGroupIDs, root.AtName("capacity_reservation_group_ids"), diags); ok && len(capacityReservationGroups) > 0 {
			diags.AddAttributeError(root.AtName("capacity_reservation_group_ids"), "Invalid VM deployment combination", "Capacity Reservation Groups and Dedicated Hosts cannot be used at the same time.")
		}
		if proximityPlacementGroups, ok := hostPoolValidationStringList(ctx, model.ProximityPlacementGroupIDs, root.AtName("proximity_placement_group_ids"), diags); ok && len(proximityPlacementGroups) > 0 {
			diags.AddAttributeError(root.AtName("proximity_placement_group_ids"), "Invalid VM deployment combination", "Proximity Placement Groups and Dedicated Hosts cannot be used at the same time.")
		}
		if dedicatedHostGroupID, ok := hostPoolValidationString(model.DedicatedHostGroupID); ok && dedicatedHostGroupID == "" {
			diags.AddAttributeError(root.AtName("dedicated_host_group_id"), "Missing dedicated host group", "Set dedicated_host_group_id when use_dedicated_hosts is true.")
		}
		if securityTypeKnown && securityType == string(nmeapi.SecurityTypeConfidential) {
			diags.AddAttributeError(root.AtName("security_type"), "Invalid VM deployment combination", "Dedicated Hosts do not support Confidential security type.")
		}
	}

	if proximityPlacementGroups, ok := hostPoolValidationStringList(ctx, model.ProximityPlacementGroupIDs, root.AtName("proximity_placement_group_ids"), diags); ok && len(proximityPlacementGroups) > 0 {
		if useAvailabilityZonesKnown && useAvailabilityZones {
			diags.AddAttributeError(root.AtName("proximity_placement_group_ids"), "Invalid VM deployment combination", "Proximity Placement Groups and Availability Zones cannot be used at the same time.")
		}
	}

	confidentialDiskEncryption, confidentialDiskEncryptionKnown := hostPoolValidationBool(model.ConfidentialDiskEncryption)
	if confidentialDiskEncryptionKnown && confidentialDiskEncryption {
		if securityTypeKnown && securityType != string(nmeapi.SecurityTypeConfidential) {
			diags.AddAttributeError(root.AtName("confidential_disk_encryption"), "Invalid confidential disk encryption", "Confidential disk encryption can be used only with Confidential security type.")
		}
		if vtpmEnabledKnown && !vtpmEnabled {
			diags.AddAttributeError(root.AtName("vtpm_enabled"), "Missing vTPM", "Set vtpm_enabled to true when confidential_disk_encryption is true.")
		}
		if secureBootEnabledKnown && !secureBootEnabled {
			diags.AddAttributeError(root.AtName("secure_boot_enabled"), "Missing secure boot", "Set secure_boot_enabled to true when confidential_disk_encryption is true.")
		}
	}

	integrityMonitoring, integrityMonitoringKnown := hostPoolValidationBool(model.IntegrityMonitoring)
	if integrityMonitoringKnown && integrityMonitoring {
		if secureBootEnabledKnown && !secureBootEnabled {
			diags.AddAttributeError(root.AtName("secure_boot_enabled"), "Missing secure boot", "Set secure_boot_enabled to true when integrity_monitoring is true.")
		}
		if vtpmEnabledKnown && !vtpmEnabled {
			diags.AddAttributeError(root.AtName("vtpm_enabled"), "Missing vTPM", "Set vtpm_enabled to true when integrity_monitoring is true.")
		}
	}

	if securityTypeKnown && securityType == string(nmeapi.SecurityTypeConfidential) {
		if vtpmEnabledKnown && !vtpmEnabled {
			diags.AddAttributeError(root.AtName("vtpm_enabled"), "Missing vTPM", "Set vtpm_enabled to true when security_type is Confidential.")
		}
	}

	if capacityReservationGroups, ok := hostPoolValidationStringList(ctx, model.CapacityReservationGroupIDs, root.AtName("capacity_reservation_group_ids"), diags); ok {
		seen := map[string]struct{}{}
		for _, groupID := range capacityReservationGroups {
			key := strings.ToLower(strings.TrimSpace(groupID))
			if _, exists := seen[key]; exists {
				diags.AddAttributeError(root.AtName("capacity_reservation_group_ids"), "Duplicate capacity reservation group", "Capacity Reservation Group IDs must be unique.")
				break
			}
			seen[key] = struct{}{}
		}
	}
}

func hostPoolValidationBool(value types.Bool) (bool, bool) {
	if value.IsUnknown() {
		return false, false
	}
	if value.IsNull() {
		return false, true
	}
	return value.ValueBool(), true
}

func hostPoolValidationString(value types.String) (string, bool) {
	if value.IsUnknown() {
		return "", false
	}
	if value.IsNull() {
		return "", true
	}
	return strings.TrimSpace(value.ValueString()), true
}

func hostPoolValidationStringList(ctx context.Context, value types.List, attrPath path.Path, diags *diag.Diagnostics) ([]string, bool) {
	if value.IsUnknown() {
		return nil, false
	}
	if value.IsNull() {
		return nil, true
	}
	before := diags.HasError()
	values := stringSlice(ctx, value, diags)
	if !before && diags.HasError() {
		diags.AddAttributeError(attrPath, "Invalid string list", "Expected a list of string values.")
		return nil, false
	}
	return values, true
}

func expandHostPoolWorkspaceTerraform(model hostPoolWorkspaceTerraformModel, diags *diag.Diagnostics) azureWorkspaceID {
	workspaceID := hostPoolStringValue(model.ID)
	if workspaceID == "" {
		diags.AddAttributeError(
			path.Root("workspace").AtName("id"),
			"Missing workspace identity",
			"Set `workspace.id` to an Azure workspace ID in the form `/subscriptions/{subscription_id}/resourceGroups/{resource_group}/providers/Microsoft.DesktopVirtualization/workspaces/{name}`.",
		)
		return azureWorkspaceID{}
	}

	parsed, err := parseARMWorkspaceID(workspaceID)
	if err != nil {
		diags.AddAttributeError(path.Root("workspace").AtName("id"), "Invalid workspace ID", err.Error())
		return azureWorkspaceID{}
	}
	return parsed
}

func expandHostPoolTags(ctx context.Context, value types.Map, diags *diag.Diagnostics) map[string]string {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}
	var tags map[string]string
	diags.Append(value.ElementsAs(ctx, &tags, false)...)
	if len(tags) == 0 {
		return nil
	}
	return tags
}

func expandHostPoolADTerraform(ctx context.Context, value types.Object, diags *diag.Diagnostics) hostPoolADConfig {
	model, ok := expandObject[hostPoolADTerraformModel](ctx, value, diags)
	if !ok {
		return hostPoolADConfig{}
	}
	return hostPoolADConfig{PredefinedProfileID: hostPoolOptionalInt32(model.ID, path.Root("active_directory").AtName("id"), diags)}
}

func expandHostPoolFSLogixTerraform(ctx context.Context, value types.Object, diags *diag.Diagnostics) hostPoolFSLogixConfig {
	model, ok := expandObject[hostPoolFSLogixTerraformModel](ctx, value, diags)
	if !ok {
		return hostPoolFSLogixConfig{}
	}

	result := hostPoolFSLogixConfig{Configured: true, Enabled: model.Enabled.ValueBool()}
	result.PredefinedProfileID = hostPoolOptionalStringInt32(model.ID, path.Root("fslogix").AtName("id"), diags)
	if result.Enabled && result.PredefinedProfileID == nil {
		diags.AddAttributeError(
			path.Root("fslogix").AtName("id"),
			"Missing FSLogix profile ID",
			"Set `fslogix.id` when `fslogix.enabled` is true.",
		)
	}
	return result
}

func expandHostPoolAutoScaleTerraform(model hostPoolAutoScaleTerraformModel, diags *diag.Diagnostics) hostPoolAutoScaleConfig {
	return hostPoolAutoScaleConfig{
		Enabled:    model.Enabled.ValueBool(),
		ProfileID:  hostPoolRequiredStringInt32(model.ProfileID, path.Root("auto_scale").AtName("profile_id"), diags),
		TimezoneID: strings.TrimSpace(model.TimezoneID.ValueString()),
		VMTemplate: expandHostPoolVMTemplateTerraform(model.VMTemplate, diags),
	}
}

func expandHostPoolVMTemplateTerraform(model hostPoolVMTemplateTerraformModel, diags *diag.Diagnostics) hostPoolVMTemplate {
	resourceGroupID, err := parseARMResourceGroupID(model.ResourceGroupID.ValueString())
	if err != nil {
		diags.AddAttributeError(path.Root("auto_scale").AtName("vm_template").AtName("resource_group_id"), "Invalid VM template resource group ID", err.Error())
	}

	linkedNetworkID, err := parseARMSubnetID(model.LinkedNetworkID.ValueString())
	if err != nil {
		diags.AddAttributeError(path.Root("auto_scale").AtName("vm_template").AtName("linked_network_id"), "Invalid linked network ID", err.Error())
	}

	return hostPoolVMTemplate{
		Prefix:                   strings.TrimSpace(model.Prefix.ValueString()),
		Size:                     strings.TrimSpace(model.Size.ValueString()),
		Image:                    strings.TrimSpace(model.Image.ValueString()),
		StorageType:              strings.TrimSpace(model.StorageType.ValueString()),
		ResourceGroupID:          resourceGroupID.String(),
		NetworkID:                linkedNetworkID.VirtualNetworkID().String(),
		Subnet:                   linkedNetworkID.SubnetName,
		DiskSize:                 hostPoolOptionalInt32(model.DiskSize, path.Root("auto_scale").AtName("vm_template").AtName("disk_size"), diags),
		DiskPerformanceTier:      hostPoolStringValue(model.DiskPerformanceTier),
		HasEphemeralOSDisk:       hostPoolOptionalBool(model.HasEphemeralOSDisk),
		EphemeralOSDiskPlacement: hostPoolStringValue(model.EphemeralOSDiskPlacement),
	}
}

func flattenStaticHostPoolModel(ctx context.Context, state *hostPoolState, prior staticHostPoolModel, diags *diag.Diagnostics) staticHostPoolModel {
	base := flattenHostPoolBaseTerraform(ctx, state, prior.baseModel(), diags)
	return staticHostPoolModelFromBase(base)
}

func flattenDynamicHostPoolModel(ctx context.Context, state *hostPoolState, prior dynamicHostPoolModel, diags *diag.Diagnostics) dynamicHostPoolModel {
	base := flattenHostPoolBaseTerraform(ctx, state, prior.baseModel(), diags)
	autoScale := prior.AutoScale
	if state != nil && state.AutoScale != nil {
		autoScale = flattenHostPoolAutoScaleTerraform(*state.AutoScale, prior.AutoScale)
	}
	return dynamicHostPoolModelFromBase(base, autoScale)
}

func flattenHostPoolBaseTerraform(ctx context.Context, state *hostPoolState, prior hostPoolBaseTerraformModel, diags *diag.Diagnostics) hostPoolBaseTerraformModel {
	if state == nil {
		return prior
	}
	prior.ID = types.StringValue(state.ID.String())
	prior.ResourceGroupID = types.StringValue(state.ID.ResourceGroupID().String())
	prior.Name = types.StringValue(state.ID.Name)
	prior.Description = hostPoolStringFromValue(state.Description, prior.Description)
	prior.FriendlyName = hostPoolStringFromValue(state.FriendlyName, prior.FriendlyName)
	prior.HostPoolType = hostPoolKnownString(prior.HostPoolType)
	prior.AppGroupType = hostPoolKnownString(prior.AppGroupType)
	prior.LoadBalancerType = hostPoolKnownString(prior.LoadBalancerType)
	prior.AssignmentType = hostPoolStringFromPtr(state.AssignmentType, prior.AssignmentType)
	prior.MaxSessionLimit = hostPoolInt64FromPtr(state.MaxSessionLimit, prior.MaxSessionLimit)
	prior.ValidationEnv = hostPoolBoolFromPtr(state.ValidationEnv, prior.ValidationEnv)
	prior.StartVMOnConnect = hostPoolBoolFromPtr(state.StartVMOnConnect, prior.StartVMOnConnect)
	prior.AgentUpdate = flattenHostPoolAgentUpdateTerraform(ctx, state.AgentUpdate, prior.AgentUpdate, diags)
	prior.ActiveDirectory = flattenHostPoolADTerraform(ctx, state.AD, prior.ActiveDirectory, diags)
	prior.FSLogix = flattenHostPoolFSLogixTerraform(ctx, state.FSLogix, prior.FSLogix, diags)
	prior.SessionTimeout = flattenHostPoolSessionTimeoutTerraform(ctx, state.SessionTimeout, prior.SessionTimeout, diags)
	prior.Tracking = flattenHostPoolTrackingTerraform(ctx, state.Tracking, prior.Tracking, diags)
	prior.Backup = flattenHostPoolBackupTerraform(ctx, state.Backup, prior.Backup, diags)
	prior.ConsoleConnect = flattenHostPoolConsoleConnectTerraform(ctx, state.ConsoleConnect, prior.ConsoleConnect, diags)
	prior.ScriptedActions = flattenHostPoolScriptedActionsTerraform(ctx, state.ScriptedActions, prior.ScriptedActions, diags)
	prior.VMDeployment = flattenHostPoolVMDeploymentTerraform(ctx, state.VMDeployment, prior.VMDeployment, diags)
	return prior
}

func flattenHostPoolADTerraform(ctx context.Context, config hostPoolADConfig, prior types.Object, diags *diag.Diagnostics) types.Object {
	if config.PredefinedProfileID == nil {
		if prior.IsNull() || prior.IsUnknown() {
			return types.ObjectNull(hostPoolADAttrTypes())
		}
		return flattenObject(ctx, hostPoolADAttrTypes(), &hostPoolADTerraformModel{ID: types.Int64Null()}, diags)
	}
	return flattenObject(ctx, hostPoolADAttrTypes(), &hostPoolADTerraformModel{ID: types.Int64Value(int64(*config.PredefinedProfileID))}, diags)
}

func flattenHostPoolFSLogixTerraform(ctx context.Context, config hostPoolFSLogixConfig, prior types.Object, diags *diag.Diagnostics) types.Object {
	if !config.Configured || !config.Enabled {
		if prior.IsNull() || prior.IsUnknown() {
			return types.ObjectNull(hostPoolFSLogixAttrTypes())
		}
		return flattenObject(ctx, hostPoolFSLogixAttrTypes(), &hostPoolFSLogixTerraformModel{
			Enabled: types.BoolValue(false),
			ID:      types.StringNull(),
		}, diags)
	}

	profileID := types.StringNull()
	if config.PredefinedProfileID != nil {
		profileID = types.StringValue(strconv.FormatInt(int64(*config.PredefinedProfileID), 10))
	}
	return flattenObject(ctx, hostPoolFSLogixAttrTypes(), &hostPoolFSLogixTerraformModel{
		Enabled: types.BoolValue(true),
		ID:      profileID,
	}, diags)
}

func flattenHostPoolAutoScaleTerraform(config hostPoolAutoScaleConfig, prior hostPoolAutoScaleTerraformModel) hostPoolAutoScaleTerraformModel {
	prior.Enabled = types.BoolValue(config.Enabled)
	prior.ProfileID = types.StringValue(strconv.FormatInt(int64(config.ProfileID), 10))
	if strings.TrimSpace(config.TimezoneID) != "" {
		prior.TimezoneID = types.StringValue(config.TimezoneID)
	}
	prior.VMTemplate = flattenHostPoolVMTemplateTerraform(config.VMTemplate, prior.VMTemplate)
	return prior
}

func flattenHostPoolVMTemplateTerraform(template hostPoolVMTemplate, prior hostPoolVMTemplateTerraformModel) hostPoolVMTemplateTerraformModel {
	if template.Prefix != "" {
		prior.Prefix = types.StringValue(template.Prefix)
	}
	if template.Size != "" {
		prior.Size = types.StringValue(template.Size)
	}
	if template.Image != "" {
		prior.Image = types.StringValue(template.Image)
	}
	if template.StorageType != "" {
		prior.StorageType = types.StringValue(template.StorageType)
	}
	if template.ResourceGroupID != "" {
		prior.ResourceGroupID = types.StringValue(template.ResourceGroupID)
	}
	if template.NetworkID != "" && template.Subnet != "" {
		parsedNetworkID, err := parseARMVirtualNetworkID(template.NetworkID)
		if err == nil {
			prior.LinkedNetworkID = types.StringValue(parsedNetworkID.SubnetID(template.Subnet).String())
		}
	}
	if template.DiskSize != nil {
		prior.DiskSize = types.Int64Value(int64(*template.DiskSize))
	}
	if template.DiskPerformanceTier != "" {
		prior.DiskPerformanceTier = types.StringValue(template.DiskPerformanceTier)
	}
	if template.HasEphemeralOSDisk != nil {
		prior.HasEphemeralOSDisk = types.BoolValue(*template.HasEphemeralOSDisk)
	}
	if template.EphemeralOSDiskPlacement != "" {
		prior.EphemeralOSDiskPlacement = types.StringValue(template.EphemeralOSDiskPlacement)
	}
	return prior
}

func expandHostPoolSessionTimeoutTerraform(ctx context.Context, value types.Object, diags *diag.Diagnostics) *hostPoolSessionTimeoutConfig {
	model, ok := expandObject[hostPoolSessionTimeoutTerraformModel](ctx, value, diags)
	if !ok {
		return nil
	}
	return &hostPoolSessionTimeoutConfig{
		Enabled:                  model.Enabled.ValueBool(),
		FresetBroken:             hostPoolOptionalInt32Raw(model.FresetBroken),
		MaxIdleTime:              hostPoolOptionalInt32Raw(model.MaxIdleTime),
		MaxConnectionTime:        hostPoolOptionalInt32Raw(model.MaxConnectionTime),
		MaxDisconnectionTime:     hostPoolOptionalInt32Raw(model.MaxDisconnectionTime),
		RemoteAppLogoffTimeLimit: hostPoolOptionalInt32Raw(model.RemoteAppLogoffTimeLimit),
	}
}

func expandHostPoolTrackingTerraform(ctx context.Context, value types.Object, diags *diag.Diagnostics) *hostPoolTrackingConfig {
	model, ok := expandObject[hostPoolTrackingTerraformModel](ctx, value, diags)
	if !ok {
		return nil
	}
	return &hostPoolTrackingConfig{
		CPUUsage:              hostPoolOptionalBool(model.CPUUsage),
		RAMUsage:              hostPoolOptionalBool(model.RAMUsage),
		AverageActiveSessions: hostPoolOptionalBool(model.AverageActiveSessions),
		UsageViaLogAnalytics:  hostPoolOptionalBool(model.UsageViaLogAnalytics),
	}
}

func expandHostPoolBackupTerraform(ctx context.Context, value types.Object, diags *diag.Diagnostics) *hostPoolBackupConfig {
	model, ok := expandObject[hostPoolBackupTerraformModel](ctx, value, diags)
	if !ok {
		return nil
	}
	return &hostPoolBackupConfig{
		Mode:     hostPoolStringValue(model.Mode),
		PolicyID: hostPoolStringValue(model.PolicyID),
	}
}

func expandHostPoolConsoleConnectTerraform(ctx context.Context, value types.Object, diags *diag.Diagnostics) *hostPoolConsoleConnectConfig {
	model, ok := expandObject[hostPoolConsoleConnectTerraformModel](ctx, value, diags)
	if !ok {
		return nil
	}
	return &hostPoolConsoleConnectConfig{
		Enabled: model.Enabled.ValueBool(),
		Region:  hostPoolStringValue(model.Region),
	}
}

func expandHostPoolScriptedActionsTerraform(ctx context.Context, value types.Object, diags *diag.Diagnostics) *hostPoolScriptedActionsConfig {
	model, ok := expandObject[hostPoolScriptedActionsTerraformModel](ctx, value, diags)
	if !ok {
		return nil
	}
	return &hostPoolScriptedActionsConfig{
		ProfileID: hostPoolRequiredStringInt32(model.ProfileID, path.Root("scripted_actions").AtName("profile_id"), diags),
	}
}

func expandHostPoolVMDeploymentTerraform(ctx context.Context, value types.Object, diags *diag.Diagnostics) *hostPoolVMDeploymentConfig {
	model, ok := expandObject[hostPoolVMDeploymentTerraformModel](ctx, value, diags)
	if !ok {
		return nil
	}
	return &hostPoolVMDeploymentConfig{
		AcceleratedNetworkingEnabled: hostPoolOptionalBool(model.AcceleratedNetworkingEnabled),
		ForceVMRestart:               hostPoolOptionalBool(model.ForceVMRestart),
		EnableTimezoneRedirection:    hostPoolOptionalBool(model.EnableTimezoneRedirection),
		VMTimezone:                   hostPoolOptionalString(model.VMTimezone),
		InstallGPUDrivers:            hostPoolOptionalBool(model.InstallGPUDrivers),
		UseAvailabilityZones:         hostPoolOptionalBool(model.UseAvailabilityZones),
		ShadowUserAssignments:        expandHostPoolShadowUserAssignmentsTerraform(ctx, model.ShadowUserAssignments, diags),
		IsShadowUsersEnabled:         hostPoolOptionalBool(model.IsShadowUsersEnabled),
		EnableVMDeallocation:         hostPoolOptionalBool(model.EnableVMDeallocation),
		InstallCertificates:          hostPoolOptionalBool(model.InstallCertificates),
		RDPShortpath:                 hostPoolOptionalString(model.RDPShortpath),
		ComplianceEnforcement:        hostPoolOptionalString(model.ComplianceEnforcement),
		ComplianceTimeout:            hostPoolOptionalInt32(model.ComplianceTimeout, path.Root("vm_deployment").AtName("compliance_timeout"), diags),
		EntraIDGroups:                hostPoolOptionalUUIDList(ctx, model.EntraIDGroups, path.Root("vm_deployment").AtName("entra_id_groups"), diags),
		EntraDeviceTimeoutInMinutes:  hostPoolOptionalInt32(model.EntraDeviceTimeoutInMinutes, path.Root("vm_deployment").AtName("entra_device_timeout_in_minutes"), diags),
		PreferredDiskControllerType:  hostPoolOptionalString(model.PreferredDiskControllerType),
		ProximityPlacementGroupIDs:   hostPoolOptionalStringList(ctx, model.ProximityPlacementGroupIDs, diags),
		ApplicationSecurityGroupIDs:  hostPoolOptionalStringList(ctx, model.ApplicationSecurityGroupIDs, diags),
		UserAssignedIdentityIDs:      hostPoolOptionalStringList(ctx, model.UserAssignedIdentityIDs, diags),
		AlwaysPromptForPassword:      hostPoolOptionalBool(model.AlwaysPromptForPassword),
		SecurityType:                 hostPoolOptionalString(model.SecurityType),
		SecureBootEnabled:            hostPoolOptionalBool(model.SecureBootEnabled),
		VTpmEnabled:                  hostPoolOptionalBool(model.VTpmEnabled),
		IntegrityMonitoring:          hostPoolOptionalBool(model.IntegrityMonitoring),
		UseDedicatedHosts:            hostPoolOptionalBool(model.UseDedicatedHosts),
		DedicatedHostGroupID:         hostPoolOptionalString(model.DedicatedHostGroupID),
		DedicatedHostID:              hostPoolOptionalString(model.DedicatedHostID),
		EncryptionAtHost:             hostPoolOptionalBool(model.EncryptionAtHost),
		ConfidentialDiskEncryption:   hostPoolOptionalBool(model.ConfidentialDiskEncryption),
		DiskEncryptionSetIDs:         hostPoolOptionalStringList(ctx, model.DiskEncryptionSetIDs, diags),
		BootDiagnosticsEnabled:       hostPoolOptionalBool(model.BootDiagnosticsEnabled),
		BootDiagnosticsStorageIDs:    hostPoolOptionalStringList(ctx, model.BootDiagnosticsStorageIDs, diags),
		Watermarking:                 expandHostPoolWatermarkingTerraform(ctx, model.Watermarking, diags),
		RunAppPolicies:               hostPoolOptionalBool(model.RunAppPolicies),
		CapacityReservationGroupIDs:  hostPoolOptionalStringList(ctx, model.CapacityReservationGroupIDs, diags),
		PatchOrchestration:           hostPoolOptionalString(model.PatchOrchestration),
		EnableHEVC:                   hostPoolOptionalBool(model.EnableHEVC),
		EnableAppVClientService:      hostPoolOptionalBool(model.EnableAppVClientService),
	}
}

func expandHostPoolShadowUserAssignmentsTerraform(ctx context.Context, value types.List, diags *diag.Diagnostics) []hostPoolShadowUserAssignmentConfig {
	models := expandList[hostPoolShadowUserAssignmentTerraformModel](ctx, value, diags)
	if models == nil {
		return nil
	}
	result := make([]hostPoolShadowUserAssignmentConfig, 0, len(models))
	for _, model := range models {
		result = append(result, hostPoolShadowUserAssignmentConfig{
			ObjectID:   hostPoolStringValue(model.ObjectID),
			ObjectType: hostPoolStringValue(model.ObjectType),
		})
	}
	return result
}

func expandHostPoolWatermarkingTerraform(ctx context.Context, value types.Object, diags *diag.Diagnostics) *hostPoolWatermarkingConfig {
	model, ok := expandObject[hostPoolWatermarkingTerraformModel](ctx, value, diags)
	if !ok {
		return nil
	}
	return &hostPoolWatermarkingConfig{
		Enabled:      hostPoolOptionalBool(model.Enabled),
		Scale:        hostPoolOptionalInt32(model.Scale, path.Root("vm_deployment").AtName("watermarking").AtName("scale"), diags),
		Opacity:      hostPoolOptionalInt32(model.Opacity, path.Root("vm_deployment").AtName("watermarking").AtName("opacity"), diags),
		WidthFactor:  hostPoolOptionalInt32(model.WidthFactor, path.Root("vm_deployment").AtName("watermarking").AtName("width_factor"), diags),
		HeightFactor: hostPoolOptionalInt32(model.HeightFactor, path.Root("vm_deployment").AtName("watermarking").AtName("height_factor"), diags),
	}
}

func expandHostPoolAgentUpdateTerraform(ctx context.Context, value types.Object, diags *diag.Diagnostics) *hostPoolAgentUpdateConfig {
	model, ok := expandObject[hostPoolAgentUpdateTerraformModel](ctx, value, diags)
	if !ok {
		return nil
	}
	return &hostPoolAgentUpdateConfig{
		TimeZone:                        hostPoolStringValue(model.TimeZone),
		Type:                            hostPoolStringValue(model.Type),
		UseSessionHostLocalTime:         hostPoolOptionalBool(model.UseSessionHostLocalTime),
		PowerOnHostsInMaintenanceWindow: hostPoolOptionalBool(model.PowerOnHostsInMaintenanceWindow),
		ExcludeDrainModeHosts:           hostPoolOptionalBool(model.ExcludeDrainModeHosts),
		PrimaryWindow:                   expandHostPoolAgentWindowTerraform(ctx, model.PrimaryWindow, diags),
		SecondaryWindow:                 expandHostPoolAgentWindowTerraform(ctx, model.SecondaryWindow, diags),
	}
}

func expandHostPoolAgentWindowTerraform(ctx context.Context, value types.Object, diags *diag.Diagnostics) *hostPoolAgentWindow {
	model, ok := expandObject[hostPoolAgentWindowTerraformModel](ctx, value, diags)
	if !ok {
		return nil
	}
	return &hostPoolAgentWindow{
		DayOfWeek: int32(model.DayOfWeek.ValueInt64()),
		Hour:      int32(model.Hour.ValueInt64()),
	}
}

func flattenHostPoolSessionTimeoutTerraform(ctx context.Context, config *hostPoolSessionTimeoutConfig, prior types.Object, diags *diag.Diagnostics) types.Object {
	return flattenObjectMerge(ctx, hostPoolSessionTimeoutAttrTypes(), prior, func(model *hostPoolSessionTimeoutTerraformModel) {
		if config == nil {
			return
		}
		model.Enabled = types.BoolValue(config.Enabled)
		model.FresetBroken = hostPoolInt64FromPtr(config.FresetBroken, model.FresetBroken)
		model.MaxIdleTime = hostPoolInt64FromPtr(config.MaxIdleTime, model.MaxIdleTime)
		model.MaxConnectionTime = hostPoolInt64FromPtr(config.MaxConnectionTime, model.MaxConnectionTime)
		model.MaxDisconnectionTime = hostPoolInt64FromPtr(config.MaxDisconnectionTime, model.MaxDisconnectionTime)
		model.RemoteAppLogoffTimeLimit = hostPoolInt64FromPtr(config.RemoteAppLogoffTimeLimit, model.RemoteAppLogoffTimeLimit)
	}, diags)
}

func flattenHostPoolTrackingTerraform(ctx context.Context, config *hostPoolTrackingConfig, prior types.Object, diags *diag.Diagnostics) types.Object {
	return flattenObjectMerge(ctx, hostPoolTrackingAttrTypes(), prior, func(model *hostPoolTrackingTerraformModel) {
		if config == nil {
			return
		}
		model.CPUUsage = hostPoolBoolFromPtr(config.CPUUsage, model.CPUUsage)
		model.RAMUsage = hostPoolBoolFromPtr(config.RAMUsage, model.RAMUsage)
		model.AverageActiveSessions = hostPoolBoolFromPtr(config.AverageActiveSessions, model.AverageActiveSessions)
		model.UsageViaLogAnalytics = hostPoolBoolFromPtr(config.UsageViaLogAnalytics, model.UsageViaLogAnalytics)
	}, diags)
}

func flattenHostPoolBackupTerraform(ctx context.Context, config *hostPoolBackupConfig, prior types.Object, diags *diag.Diagnostics) types.Object {
	return flattenObjectMerge(ctx, hostPoolBackupAttrTypes(), prior, func(model *hostPoolBackupTerraformModel) {
		if config == nil {
			return
		}
		model.Mode = hostPoolStringFromValue(config.Mode, model.Mode)
		model.PolicyID = hostPoolStringFromValue(config.PolicyID, model.PolicyID)
	}, diags)
}

func flattenHostPoolConsoleConnectTerraform(ctx context.Context, config *hostPoolConsoleConnectConfig, prior types.Object, diags *diag.Diagnostics) types.Object {
	return flattenObjectMerge(ctx, hostPoolConsoleConnectAttrTypes(), prior, func(model *hostPoolConsoleConnectTerraformModel) {
		if config == nil {
			return
		}
		model.Enabled = types.BoolValue(config.Enabled)
		model.Region = hostPoolStringFromValue(config.Region, model.Region)
	}, diags)
}

func flattenHostPoolScriptedActionsTerraform(ctx context.Context, config *hostPoolScriptedActionsConfig, prior types.Object, diags *diag.Diagnostics) types.Object {
	if config == nil || config.ProfileID == 0 {
		return types.ObjectNull(hostPoolScriptedActionsAttrTypes())
	}
	return flattenObject(ctx, hostPoolScriptedActionsAttrTypes(), &hostPoolScriptedActionsTerraformModel{
		ProfileID: types.StringValue(strconv.FormatInt(int64(config.ProfileID), 10)),
	}, diags)
}

func flattenHostPoolVMDeploymentTerraform(ctx context.Context, config *hostPoolVMDeploymentConfig, prior types.Object, diags *diag.Diagnostics) types.Object {
	return flattenObjectMerge(ctx, hostPoolVMDeploymentAttrTypes(), prior, func(model *hostPoolVMDeploymentTerraformModel) {
		if config == nil {
			return
		}
		model.AcceleratedNetworkingEnabled = hostPoolBoolFromPtrIfManaged(config.AcceleratedNetworkingEnabled, model.AcceleratedNetworkingEnabled)
		model.ForceVMRestart = hostPoolBoolFromPtrIfManaged(config.ForceVMRestart, model.ForceVMRestart)
		model.EnableTimezoneRedirection = hostPoolBoolFromPtrIfManaged(config.EnableTimezoneRedirection, model.EnableTimezoneRedirection)
		model.VMTimezone = hostPoolStringFromPtrIfManaged(config.VMTimezone, model.VMTimezone)
		model.InstallGPUDrivers = hostPoolBoolFromPtrIfManaged(config.InstallGPUDrivers, model.InstallGPUDrivers)
		model.UseAvailabilityZones = hostPoolBoolFromPtrIfManaged(config.UseAvailabilityZones, model.UseAvailabilityZones)
		model.ShadowUserAssignments = hostPoolShadowUserAssignmentsIfManaged(ctx, config.ShadowUserAssignments, model.ShadowUserAssignments, diags)
		model.IsShadowUsersEnabled = hostPoolBoolFromPtrIfManaged(config.IsShadowUsersEnabled, model.IsShadowUsersEnabled)
		model.EnableVMDeallocation = hostPoolBoolFromPtrIfManaged(config.EnableVMDeallocation, model.EnableVMDeallocation)
		model.InstallCertificates = hostPoolBoolFromPtrIfManaged(config.InstallCertificates, model.InstallCertificates)
		model.RDPShortpath = hostPoolStringFromPtrIfManaged(config.RDPShortpath, model.RDPShortpath)
		model.ComplianceEnforcement = hostPoolStringFromPtrIfManaged(config.ComplianceEnforcement, model.ComplianceEnforcement)
		model.ComplianceTimeout = hostPoolInt64FromPtrIfManaged(config.ComplianceTimeout, model.ComplianceTimeout)
		model.EntraIDGroups = hostPoolUUIDListIfManaged(ctx, config.EntraIDGroups, model.EntraIDGroups, diags)
		model.EntraDeviceTimeoutInMinutes = hostPoolInt64FromPtrIfManaged(config.EntraDeviceTimeoutInMinutes, model.EntraDeviceTimeoutInMinutes)
		model.PreferredDiskControllerType = hostPoolStringFromPtrIfManaged(config.PreferredDiskControllerType, model.PreferredDiskControllerType)
		model.ProximityPlacementGroupIDs = hostPoolStringListIfManaged(ctx, config.ProximityPlacementGroupIDs, model.ProximityPlacementGroupIDs, diags)
		model.ApplicationSecurityGroupIDs = hostPoolStringListIfManaged(ctx, config.ApplicationSecurityGroupIDs, model.ApplicationSecurityGroupIDs, diags)
		model.UserAssignedIdentityIDs = hostPoolStringListIfManaged(ctx, config.UserAssignedIdentityIDs, model.UserAssignedIdentityIDs, diags)
		model.AlwaysPromptForPassword = hostPoolBoolFromPtrIfManaged(config.AlwaysPromptForPassword, model.AlwaysPromptForPassword)
		model.SecurityType = hostPoolStringFromPtrIfManaged(config.SecurityType, model.SecurityType)
		model.SecureBootEnabled = hostPoolBoolFromPtrIfManaged(config.SecureBootEnabled, model.SecureBootEnabled)
		model.VTpmEnabled = hostPoolBoolFromPtrIfManaged(config.VTpmEnabled, model.VTpmEnabled)
		model.IntegrityMonitoring = hostPoolBoolFromPtrIfManaged(config.IntegrityMonitoring, model.IntegrityMonitoring)
		model.UseDedicatedHosts = hostPoolBoolFromPtrIfManaged(config.UseDedicatedHosts, model.UseDedicatedHosts)
		model.DedicatedHostGroupID = hostPoolStringFromPtrIfManaged(config.DedicatedHostGroupID, model.DedicatedHostGroupID)
		model.DedicatedHostID = hostPoolStringFromPtrIfManaged(config.DedicatedHostID, model.DedicatedHostID)
		model.EncryptionAtHost = hostPoolBoolFromPtrIfManaged(config.EncryptionAtHost, model.EncryptionAtHost)
		model.ConfidentialDiskEncryption = hostPoolBoolFromPtrIfManaged(config.ConfidentialDiskEncryption, model.ConfidentialDiskEncryption)
		model.DiskEncryptionSetIDs = hostPoolStringListIfManaged(ctx, config.DiskEncryptionSetIDs, model.DiskEncryptionSetIDs, diags)
		model.BootDiagnosticsEnabled = hostPoolBoolFromPtrIfManaged(config.BootDiagnosticsEnabled, model.BootDiagnosticsEnabled)
		model.BootDiagnosticsStorageIDs = hostPoolStringListIfManaged(ctx, config.BootDiagnosticsStorageIDs, model.BootDiagnosticsStorageIDs, diags)
		model.Watermarking = flattenHostPoolWatermarkingTerraform(ctx, config.Watermarking, model.Watermarking, diags)
		model.RunAppPolicies = hostPoolBoolFromPtrIfManaged(config.RunAppPolicies, model.RunAppPolicies)
		model.CapacityReservationGroupIDs = hostPoolStringListIfManaged(ctx, config.CapacityReservationGroupIDs, model.CapacityReservationGroupIDs, diags)
		model.PatchOrchestration = hostPoolStringFromPtrIfManaged(config.PatchOrchestration, model.PatchOrchestration)
		model.EnableHEVC = hostPoolBoolFromPtrIfManaged(config.EnableHEVC, model.EnableHEVC)
		model.EnableAppVClientService = hostPoolBoolFromPtrIfManaged(config.EnableAppVClientService, model.EnableAppVClientService)
	}, diags)
}

func hostPoolShadowUserAssignmentsIfManaged(ctx context.Context, values []hostPoolShadowUserAssignmentConfig, prior types.List, diags *diag.Diagnostics) types.List {
	if prior.IsNull() || prior.IsUnknown() || values == nil {
		return prior
	}
	models := make([]hostPoolShadowUserAssignmentTerraformModel, 0, len(values))
	for _, value := range values {
		models = append(models, hostPoolShadowUserAssignmentTerraformModel{
			ObjectID:   types.StringValue(value.ObjectID),
			ObjectType: types.StringValue(value.ObjectType),
		})
	}
	listValue, listDiags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: hostPoolShadowUserAssignmentAttrTypes()}, models)
	diags.Append(listDiags...)
	if listDiags.HasError() {
		return prior
	}
	return listValue
}

func flattenHostPoolWatermarkingTerraform(ctx context.Context, config *hostPoolWatermarkingConfig, prior types.Object, diags *diag.Diagnostics) types.Object {
	return flattenObjectMerge(ctx, hostPoolWatermarkingAttrTypes(), prior, func(model *hostPoolWatermarkingTerraformModel) {
		if config == nil {
			return
		}
		model.Enabled = hostPoolBoolFromPtrIfManaged(config.Enabled, model.Enabled)
		model.Scale = hostPoolInt64FromPtrIfManaged(config.Scale, model.Scale)
		model.Opacity = hostPoolInt64FromPtrIfManaged(config.Opacity, model.Opacity)
		model.WidthFactor = hostPoolInt64FromPtrIfManaged(config.WidthFactor, model.WidthFactor)
		model.HeightFactor = hostPoolInt64FromPtrIfManaged(config.HeightFactor, model.HeightFactor)
	}, diags)
}

func flattenHostPoolAgentUpdateTerraform(ctx context.Context, config *hostPoolAgentUpdateConfig, prior types.Object, diags *diag.Diagnostics) types.Object {
	return flattenObjectMerge(ctx, hostPoolAgentUpdateAttrTypes(), prior, func(model *hostPoolAgentUpdateTerraformModel) {
		if config == nil {
			return
		}
		model.TimeZone = hostPoolStringFromValue(config.TimeZone, model.TimeZone)
		model.Type = hostPoolStringFromValue(config.Type, model.Type)
		model.UseSessionHostLocalTime = hostPoolBoolFromPtr(config.UseSessionHostLocalTime, model.UseSessionHostLocalTime)
		model.PowerOnHostsInMaintenanceWindow = hostPoolBoolFromPtr(config.PowerOnHostsInMaintenanceWindow, model.PowerOnHostsInMaintenanceWindow)
		model.ExcludeDrainModeHosts = hostPoolBoolFromPtr(config.ExcludeDrainModeHosts, model.ExcludeDrainModeHosts)
		model.PrimaryWindow = flattenHostPoolAgentWindowTerraform(ctx, config.PrimaryWindow, model.PrimaryWindow, diags)
		model.SecondaryWindow = flattenHostPoolAgentWindowTerraform(ctx, config.SecondaryWindow, model.SecondaryWindow, diags)
	}, diags)
}

func flattenHostPoolAgentWindowTerraform(ctx context.Context, config *hostPoolAgentWindow, prior types.Object, diags *diag.Diagnostics) types.Object {
	return flattenObjectMerge(ctx, hostPoolAgentWindowAttrTypes(), prior, func(model *hostPoolAgentWindowTerraformModel) {
		if config == nil {
			return
		}
		model.DayOfWeek = types.Int64Value(int64(config.DayOfWeek))
		model.Hour = types.Int64Value(int64(config.Hour))
	}, diags)
}

func hostPoolSessionTimeoutAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"enabled":                      types.BoolType,
		"freset_broken":                types.Int64Type,
		"max_idle_time":                types.Int64Type,
		"max_connection_time":          types.Int64Type,
		"max_disconnection_time":       types.Int64Type,
		"remote_app_logoff_time_limit": types.Int64Type,
	}
}

func hostPoolTrackingAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"cpu_usage":               types.BoolType,
		"ram_usage":               types.BoolType,
		"average_active_sessions": types.BoolType,
		"usage_via_log_analytics": types.BoolType,
	}
}

func hostPoolBackupAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"mode":      types.StringType,
		"policy_id": types.StringType,
	}
}

func hostPoolConsoleConnectAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"enabled": types.BoolType,
		"region":  types.StringType,
	}
}

func hostPoolScriptedActionsAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"profile_id": types.StringType,
	}
}

func hostPoolVMDeploymentAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"accelerated_networking_enabled":  types.BoolType,
		"force_vm_restart":                types.BoolType,
		"enable_timezone_redirection":     types.BoolType,
		"vm_timezone":                     types.StringType,
		"install_gpu_drivers":             types.BoolType,
		"use_availability_zones":          types.BoolType,
		"shadow_user_assignments":         types.ListType{ElemType: types.ObjectType{AttrTypes: hostPoolShadowUserAssignmentAttrTypes()}},
		"is_shadow_users_enabled":         types.BoolType,
		"enable_vm_deallocation":          types.BoolType,
		"install_certificates":            types.BoolType,
		"rdp_shortpath":                   types.StringType,
		"compliance_enforcement":          types.StringType,
		"compliance_timeout":              types.Int64Type,
		"entra_id_groups":                 types.ListType{ElemType: types.StringType},
		"entra_device_timeout_in_minutes": types.Int64Type,
		"preferred_disk_controller_type":  types.StringType,
		"proximity_placement_group_ids":   types.ListType{ElemType: types.StringType},
		"application_security_group_ids":  types.ListType{ElemType: types.StringType},
		"user_assigned_identity_ids":      types.ListType{ElemType: types.StringType},
		"always_prompt_for_password":      types.BoolType,
		"security_type":                   types.StringType,
		"secure_boot_enabled":             types.BoolType,
		"vtpm_enabled":                    types.BoolType,
		"integrity_monitoring":            types.BoolType,
		"use_dedicated_hosts":             types.BoolType,
		"dedicated_host_group_id":         types.StringType,
		"dedicated_host_id":               types.StringType,
		"encryption_at_host":              types.BoolType,
		"confidential_disk_encryption":    types.BoolType,
		"disk_encryption_set_ids":         types.ListType{ElemType: types.StringType},
		"boot_diagnostics_enabled":        types.BoolType,
		"boot_diagnostics_storage_ids":    types.ListType{ElemType: types.StringType},
		"watermarking":                    types.ObjectType{AttrTypes: hostPoolWatermarkingAttrTypes()},
		"run_app_policies":                types.BoolType,
		"capacity_reservation_group_ids":  types.ListType{ElemType: types.StringType},
		"patch_orchestration":             types.StringType,
		"enable_hevc":                     types.BoolType,
		"enable_appv_client_service":      types.BoolType,
	}
}

func hostPoolShadowUserAssignmentAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"object_id":   types.StringType,
		"object_type": types.StringType,
	}
}

func hostPoolWatermarkingAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"enabled":       types.BoolType,
		"scale":         types.Int64Type,
		"opacity":       types.Int64Type,
		"width_factor":  types.Int64Type,
		"height_factor": types.Int64Type,
	}
}

func hostPoolAgentWindowAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"day_of_week": types.Int64Type,
		"hour":        types.Int64Type,
	}
}

func hostPoolAgentUpdateAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"time_zone":                            types.StringType,
		"type":                                 types.StringType,
		"use_session_host_local_time":          types.BoolType,
		"power_on_hosts_in_maintenance_window": types.BoolType,
		"exclude_drain_mode_hosts":             types.BoolType,
		"primary_window":                       types.ObjectType{AttrTypes: hostPoolAgentWindowAttrTypes()},
		"secondary_window":                     types.ObjectType{AttrTypes: hostPoolAgentWindowAttrTypes()},
	}
}

func hostPoolInt64FromPtr(v *int32, prior types.Int64) types.Int64 {
	if v == nil {
		return hostPoolKnownInt64(prior)
	}
	return types.Int64Value(int64(*v))
}

func hostPoolBoolFromPtr(v *bool, prior types.Bool) types.Bool {
	if v == nil {
		return hostPoolKnownBool(prior)
	}
	return types.BoolValue(*v)
}

func hostPoolStringFromValue(v string, prior types.String) types.String {
	if strings.TrimSpace(v) == "" {
		return hostPoolKnownString(prior)
	}
	return types.StringValue(v)
}

func hostPoolStringFromPtr(v *string, prior types.String) types.String {
	if v == nil {
		return hostPoolKnownString(prior)
	}
	return types.StringValue(*v)
}

func hostPoolBoolFromPtrIfManaged(v *bool, prior types.Bool) types.Bool {
	if prior.IsNull() || prior.IsUnknown() || v == nil {
		return hostPoolKnownBool(prior)
	}
	return types.BoolValue(*v)
}

func hostPoolInt64FromPtrIfManaged(v *int32, prior types.Int64) types.Int64 {
	if prior.IsNull() || prior.IsUnknown() || v == nil {
		return hostPoolKnownInt64(prior)
	}
	return types.Int64Value(int64(*v))
}

func hostPoolStringFromPtrIfManaged(v *string, prior types.String) types.String {
	if prior.IsNull() || prior.IsUnknown() || v == nil {
		return hostPoolKnownString(prior)
	}
	return types.StringValue(*v)
}

func hostPoolStringListIfManaged(ctx context.Context, values []string, prior types.List, diags *diag.Diagnostics) types.List {
	if prior.IsNull() || prior.IsUnknown() || values == nil {
		return prior
	}
	return stringListValue(ctx, values, diags)
}

func hostPoolUUIDListIfManaged(ctx context.Context, values []uuid.UUID, prior types.List, diags *diag.Diagnostics) types.List {
	if prior.IsNull() || prior.IsUnknown() || values == nil {
		return prior
	}
	stringValues := make([]string, 0, len(values))
	for _, value := range values {
		stringValues = append(stringValues, value.String())
	}
	return stringListValue(ctx, stringValues, diags)
}

func hostPoolKnownInt64(value types.Int64) types.Int64 {
	if value.IsUnknown() {
		return types.Int64Null()
	}
	return value
}

func hostPoolKnownBool(value types.Bool) types.Bool {
	if value.IsUnknown() {
		return types.BoolNull()
	}
	return value
}

func hostPoolKnownString(value types.String) types.String {
	if value.IsUnknown() {
		return types.StringNull()
	}
	return value
}

func hostPoolOptionalString(value types.String) *string {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}
	result := strings.TrimSpace(value.ValueString())
	return &result
}

func hostPoolOptionalStringList(ctx context.Context, value types.List, diags *diag.Diagnostics) []string {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}
	return stringSlice(ctx, value, diags)
}

func hostPoolOptionalUUIDList(ctx context.Context, value types.List, attrPath path.Path, diags *diag.Diagnostics) []uuid.UUID {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}
	stringValues := stringSlice(ctx, value, diags)
	result := make([]uuid.UUID, 0, len(stringValues))
	for _, raw := range stringValues {
		parsed, err := uuid.Parse(strings.TrimSpace(raw))
		if err != nil {
			diags.AddAttributeError(attrPath, "Invalid UUID", fmt.Sprintf("%q is not a valid UUID.", raw))
			continue
		}
		result = append(result, parsed)
	}
	return result
}

func hostPoolOptionalInt32Raw(value types.Int64) *int32 {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}
	result := int32(value.ValueInt64())
	return &result
}

func hostPoolADAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{"id": types.Int64Type}
}

func hostPoolFSLogixAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"enabled": types.BoolType,
		"id":      types.StringType,
	}
}

func hostPoolStringValue(value types.String) string {
	if value.IsNull() || value.IsUnknown() {
		return ""
	}
	return strings.TrimSpace(value.ValueString())
}

func hostPoolOptionalBool(value types.Bool) *bool {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}
	result := value.ValueBool()
	return &result
}

func hostPoolOptionalInt32(value types.Int64, attrPath path.Path, diags *diag.Diagnostics) *int32 {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}
	result := hostPoolRequiredInt32(value, attrPath, diags)
	return &result
}

func hostPoolRequiredInt32(value types.Int64, attrPath path.Path, diags *diag.Diagnostics) int32 {
	if value.IsNull() || value.IsUnknown() {
		diags.AddAttributeError(attrPath, "Missing profile ID", "A profile ID must be set.")
		return 0
	}
	int64Value := value.ValueInt64()
	if int64Value < 1 || int64Value > math.MaxInt32 {
		diags.AddAttributeError(
			attrPath,
			"Invalid profile ID",
			fmt.Sprintf("Profile ID must be between 1 and %d.", math.MaxInt32),
		)
		return 0
	}
	return int32(int64Value)
}

func hostPoolOptionalStringInt32(value types.String, attrPath path.Path, diags *diag.Diagnostics) *int32 {
	if value.IsNull() || value.IsUnknown() || strings.TrimSpace(value.ValueString()) == "" {
		return nil
	}
	result := hostPoolRequiredStringInt32(value, attrPath, diags)
	return &result
}

func hostPoolRequiredStringInt32(value types.String, attrPath path.Path, diags *diag.Diagnostics) int32 {
	if value.IsNull() || value.IsUnknown() || strings.TrimSpace(value.ValueString()) == "" {
		diags.AddAttributeError(attrPath, "Missing profile ID", "A profile ID must be set.")
		return 0
	}

	int64Value, err := strconv.ParseInt(strings.TrimSpace(value.ValueString()), 10, 32)
	if err != nil || int64Value < 1 || int64Value > math.MaxInt32 {
		diags.AddAttributeError(
			attrPath,
			"Invalid profile ID",
			fmt.Sprintf("Profile ID must be a number between 1 and %d.", math.MaxInt32),
		)
		return 0
	}
	return int32(int64Value)
}

func azureHostPoolIdFromModel(model hostPoolBaseTerraformModel) azureHostPoolID {
	resourceGroupID, err := parseARMResourceGroupID(model.ResourceGroupID.ValueString())
	if err != nil {
		return azureHostPoolID{Name: strings.TrimSpace(model.Name.ValueString())}
	}
	return azureHostPoolID{
		SubscriptionID: resourceGroupID.SubscriptionID,
		ResourceGroup:  resourceGroupID.ResourceGroup,
		Name:           strings.TrimSpace(model.Name.ValueString()),
	}
}
