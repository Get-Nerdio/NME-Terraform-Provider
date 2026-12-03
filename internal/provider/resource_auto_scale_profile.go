package provider

import (
	"context"
	"errors"
	"fmt"
	"strconv"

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

var _ resource.Resource = (*autoScaleProfileResource)(nil)
var _ resource.ResourceWithConfigure = (*autoScaleProfileResource)(nil)
var _ resource.ResourceWithImportState = (*autoScaleProfileResource)(nil)

type autoScaleProfileResource struct {
	client *nmeapi.Client
}

// --- Terraform models ---

type autoScaleProfileModel struct {
	ID           types.String `tfsdk:"id"`
	Mode         types.String `tfsdk:"mode"`
	Name         types.String `tfsdk:"name"`
	Description  types.String `tfsdk:"description"`
	Default      types.Object `tfsdk:"default"`
	UserDriven   types.Object `tfsdk:"user_driven"`
	WorkingHours types.Object `tfsdk:"working_hours"`
}

type autoScaleDefaultConfigModel struct {
	AutoScaleMethod  types.String              `tfsdk:"auto_scale_method"`
	AvdProperties    sharedAvdPropertiesModel  `tfsdk:"avd_properties"`
	Size             hostPoolSizeModel         `tfsdk:"size"`
	Triggers         []dynamicPoolTriggerModel `tfsdk:"triggers"`
	ScaleInPolicy    scaleInPolicyModel        `tfsdk:"scale_in_policy"`
	RollingDrainMode rollingDrainModeModel     `tfsdk:"rolling_drain_mode"`
	PreStage         preStageHostsConfigModel  `tfsdk:"pre_stage"`
	AutoHeal         autoHealConfigModel       `tfsdk:"auto_heal"`
}

type autoScaleUserDrivenConfigModel struct {
	AvdProperties  persistentAvdPropertiesModel `tfsdk:"avd_properties"`
	Triggers       []dynamicPoolTriggerModel    `tfsdk:"triggers"`
	AutoHeal       autoHealConfigModel          `tfsdk:"auto_heal"`
	WorkingHours   types.Object                 `tfsdk:"working_hours"`
	OsDiskPreStage osDiskPreStageModel          `tfsdk:"os_disk_pre_stage"`
	PreStageHosts  types.Object                 `tfsdk:"pre_stage_hosts"`
}

type autoScaleWorkingHoursConfigModel struct {
	AvdProperties  persistentAvdPropertiesModel `tfsdk:"avd_properties"`
	Triggers       []dynamicPoolTriggerModel    `tfsdk:"triggers"`
	ScaleInPolicy  workingHoursScaleInModel     `tfsdk:"scale_in_policy"`
	AutoHeal       autoHealConfigModel          `tfsdk:"auto_heal"`
	WorkingHours   workingHoursModel            `tfsdk:"working_hours"`
	OsDiskPreStage osDiskPreStageModel          `tfsdk:"os_disk_pre_stage"`
	PowerTiming    powerTimingModel             `tfsdk:"power_timing"`
}

type sharedAvdPropertiesModel struct {
	StartVmOnConnect   types.Bool   `tfsdk:"start_vm_on_connect"`
	MaxSessionsPerHost types.Int64  `tfsdk:"max_sessions_per_host"`
	LoadBalancing      types.String `tfsdk:"load_balancing"`
}

type persistentAvdPropertiesModel struct {
	StartVmOnConnect types.Bool `tfsdk:"start_vm_on_connect"`
}

type hostPoolSizeModel struct {
	ActiveHostType      types.String `tfsdk:"active_host_type"`
	HostPoolCapacity    types.Int64  `tfsdk:"host_pool_capacity"`
	MinActiveHostsCount types.Int64  `tfsdk:"min_active_hosts_count"`
	BurstCapacity       types.Int64  `tfsdk:"burst_capacity"`
}

type dynamicPoolTriggerModel struct {
	TriggerType        types.String `tfsdk:"trigger_type"`
	AverageSessions    types.Object `tfsdk:"average_sessions"`
	AvailableSessions  types.Object `tfsdk:"available_sessions"`
	CPU                types.Object `tfsdk:"cpu"`
	RAM                types.Object `tfsdk:"ram"`
	UserDriven         types.Object `tfsdk:"user_driven"`
	PersonalAutoGrow   types.Object `tfsdk:"personal_auto_grow"`
	PersonalAutoShrink types.Object `tfsdk:"personal_auto_shrink"`
}

type activeSessionsConfigModel struct {
	ScaleOut hostChangeModel `tfsdk:"scale_out"`
	ScaleIn  hostChangeModel `tfsdk:"scale_in"`
}

type hostChangeModel struct {
	HostChangeCount types.Int64   `tfsdk:"host_change_count"`
	Value           types.Float64 `tfsdk:"value"`
}

type availableUserSessionsConfigModel struct {
	MinAvailableUserSessions    types.Int64  `tfsdk:"min_available_user_sessions"`
	MaxAvailableUserSessions    types.Int64  `tfsdk:"max_available_user_sessions"`
	AvailableSessionRestriction types.String `tfsdk:"available_session_restriction"`
	OutsideWorkHoursSessions    types.Int64  `tfsdk:"outside_work_hours_sessions"`
	EndWorkHours                types.String `tfsdk:"end_work_hours"`
}

type hostUsageConfigModel struct {
	ScaleOut hostUsageModel `tfsdk:"scale_out"`
	ScaleIn  hostUsageModel `tfsdk:"scale_in"`
}

type hostUsageModel struct {
	HostChangeCount           types.Int64   `tfsdk:"host_change_count"`
	Value                     types.Float64 `tfsdk:"value"`
	AverageTimeRangeInMinutes types.Int64   `tfsdk:"average_time_range_in_minutes"`
}

type userDrivenTriggerConfigModel struct {
	StopDelayMinutes     types.Int64 `tfsdk:"stop_delay_minutes"`
	MinAvailableSessions types.Int64 `tfsdk:"min_available_sessions"`
	BypassDrainMode      types.Bool  `tfsdk:"bypass_drain_mode"`
}

type personalAutoGrowConfigModel struct {
	Unit                types.Int64 `tfsdk:"unit"`
	UnassignedThreshold types.Int64 `tfsdk:"unassigned_threshold"`
}

type autoScaleAdObjectModel struct {
	ObjectID   types.String `tfsdk:"object_id"`
	ObjectType types.String `tfsdk:"object_type"`
}

type personalAutoShrinkConfigModel struct {
	SessionType                      types.String `tfsdk:"session_type"`
	Action                           types.String `tfsdk:"action"`
	HostIdleDaysThreshold            types.Int64  `tfsdk:"host_idle_days_threshold"`
	DeletionDelay                    types.Int64  `tfsdk:"deletion_delay"`
	ExcludedObjects                  types.List   `tfsdk:"excluded_objects"`
	IsNotificationsEnabled           types.Bool   `tfsdk:"is_notifications_enabled"`
	ExcludeUnassigned                types.Bool   `tfsdk:"exclude_unassigned"`
	NotificationMailbox              types.String `tfsdk:"notification_mailbox"`
	AdminNotificationEmails          types.List   `tfsdk:"admin_notification_emails"`
	NotificationSubjectTemplate      types.String `tfsdk:"notification_subject_template"`
	NotificationTemplate             types.String `tfsdk:"notification_template"`
	NotificationFrequency            types.Int64  `tfsdk:"notification_frequency"`
	AdminNotificationTemplate        types.String `tfsdk:"admin_notification_template"`
	AdminNotificationSubjectTemplate types.String `tfsdk:"admin_notification_subject_template"`
}

type scaleInPolicyModel struct {
	Restriction    scaleInTimeRestrictionModel `tfsdk:"restriction"`
	Aggressiveness types.String                `tfsdk:"aggressiveness"`
	Messaging      warningMessageModel         `tfsdk:"messaging"`
}

type workingHoursScaleInModel struct {
	Aggressiveness types.String        `tfsdk:"aggressiveness"`
	Messaging      warningMessageModel `tfsdk:"messaging"`
}

type scaleInTimeRestrictionModel struct {
	Enable         types.Bool   `tfsdk:"enable"`
	TimeRange      types.Object `tfsdk:"time_range"`
	PutToDrainMode types.Bool   `tfsdk:"put_to_drain_mode"`
}

type timeRangeModel struct {
	StartHour    types.Int64 `tfsdk:"start_hour"`
	StartMinutes types.Int64 `tfsdk:"start_minutes"`
	EndHour      types.Int64 `tfsdk:"end_hour"`
	EndMinutes   types.Int64 `tfsdk:"end_minutes"`
}

type warningMessageModel struct {
	MinutesBeforeRemove types.Int64  `tfsdk:"minutes_before_remove"`
	Message             types.String `tfsdk:"message"`
}

type rollingDrainModeModel struct {
	IsEnabled types.Bool                    `tfsdk:"is_enabled"`
	Windows   []rollingDrainModeWindowModel `tfsdk:"windows"`
}

type rollingDrainModeWindowModel struct {
	Name                  types.String `tfsdk:"name"`
	StartTime             types.String `tfsdk:"start_time"`
	Percent               types.Int64  `tfsdk:"percent"`
	LoadBalancing         types.String `tfsdk:"load_balancing"`
	ScaleInAggressiveness types.String `tfsdk:"scale_in_aggressiveness"`
}

type preStageHostsConfigModel struct {
	Enable                  types.Bool   `tfsdk:"enable"`
	Config                  types.Object `tfsdk:"config"`
	IsMultipleConfigsMode   types.Bool   `tfsdk:"is_multiple_configs_mode"`
	Configs                 types.List   `tfsdk:"configs"`
	IntelligentPrestageMode types.String `tfsdk:"intelligent_prestage_mode"`
}

type preStageHostsConfigItemModel struct {
	Days                      types.List        `tfsdk:"days"`
	StartWork                 timeIntervalModel `tfsdk:"start_work"`
	HostsToBeReadyMeasureType types.String      `tfsdk:"hosts_to_be_ready_measure_type"`
	HostsToBeReady            types.Int64       `tfsdk:"hosts_to_be_ready"`
	PreStageDiskType          types.Bool        `tfsdk:"pre_stage_disk_type"`
	PreStageUnassigned        types.Bool        `tfsdk:"pre_stage_unassigned"`
	PreStageUnassignedHosts   types.Bool        `tfsdk:"pre_stage_unassigned_hosts"`
}

type timeIntervalModel struct {
	Hour     types.Int64 `tfsdk:"hour"`
	Minutes  types.Int64 `tfsdk:"minutes"`
	Duration types.Int64 `tfsdk:"duration"`
}

type autoHealConfigModel struct {
	Enable  types.Bool `tfsdk:"enable"`
	Configs types.List `tfsdk:"configs"`
}

type autoHealConfigItemModel struct {
	WvdStatuses                  types.List   `tfsdk:"wvd_statuses"`
	SessionCriteria              types.String `tfsdk:"session_criteria"`
	StaleHeartbeatMinutes        types.Int64  `tfsdk:"stale_heartbeat_minutes"`
	WaitMinutesBeforeFirstAction types.Int64  `tfsdk:"wait_minutes_before_first_action"`
	WaitMinutes                  types.Int64  `tfsdk:"wait_minutes"`
	Actions                      types.List   `tfsdk:"actions"`
}

type autoHealActionModel struct {
	Type             types.String `tfsdk:"type"`
	ScriptedActionID types.Int64  `tfsdk:"scripted_action_id"`
}

type workingHoursModel struct {
	Days         types.List        `tfsdk:"days"`
	TimeInterval timeIntervalModel `tfsdk:"time_interval"`
}

type osDiskPreStageModel struct {
	Mode   types.String `tfsdk:"mode"`
	Target types.String `tfsdk:"target"`
}

type userDrivenPreStageHostsConfigModel struct {
	Enable               types.Bool                               `tfsdk:"enable"`
	Configs              []userDrivenPreStageHostsConfigItemModel `tfsdk:"configs"`
	PreStageIfUnassigned types.Bool                               `tfsdk:"pre_stage_if_unassigned"`
}

type userDrivenPreStageHostsConfigItemModel struct {
	Days            types.List   `tfsdk:"days"`
	StartWork       types.String `tfsdk:"start_work"`
	DurationMinutes types.Int64  `tfsdk:"duration_minutes"`
}

type powerTimingModel struct {
	PowerOnTiming  types.String `tfsdk:"power_on_timing"`
	PowerOffTiming types.String `tfsdk:"power_off_timing"`
	TargetHosts    types.String `tfsdk:"target_hosts"`
}

func NewAutoScaleProfileResource() resource.Resource {
	return &autoScaleProfileResource{}
}

func (r *autoScaleProfileResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_auto_scale_profile"
}

func (r *autoScaleProfileResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages an NME Auto Scale profile.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Auto Scale profile ID.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"mode": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Scaling mode. Changing this forces a new resource.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
				Validators: []validator.String{
					stringvalidator.OneOf(string(nmeapi.ScalingModeEnumDefault), string(nmeapi.ScalingModeEnumWorkingHours), string(nmeapi.ScalingModeEnumUserDriven)),
				},
			},
			"name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Auto Scale profile name.",
			},
			"description": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Auto Scale profile description.",
			},
			"default":       autoScaleDefaultConfigSchema(),
			"user_driven":   autoScaleUserDrivenConfigSchema(),
			"working_hours": autoScaleWorkingHoursConfigSchema(),
		},
	}
}

// --- Schema helpers ---

func autoScaleDefaultConfigSchema() schema.SingleNestedAttribute {
	return schema.SingleNestedAttribute{
		Optional:            true,
		Computed:            true,
		MarkdownDescription: "Configuration for Default scaling mode.",
		Attributes: map[string]schema.Attribute{
			"auto_scale_method": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Auto-scale method: Dynamic or PowerManagement.",
				Validators: []validator.String{
					stringvalidator.OneOf(string(nmeapi.AutoScaleMethodDynamic), string(nmeapi.AutoScaleMethodPowerManagement)),
				},
			},
			"avd_properties":     sharedAvdPropertiesSchema(),
			"size":               hostPoolSizeSchema(),
			"triggers":           triggersSchema(),
			"scale_in_policy":    scaleInPolicySchema(),
			"rolling_drain_mode": rollingDrainModeSchema(),
			"pre_stage":          preStageHostsConfigSchema(),
			"auto_heal":          autoHealConfigSchema(),
		},
	}
}

func autoScaleUserDrivenConfigSchema() schema.SingleNestedAttribute {
	return schema.SingleNestedAttribute{
		Optional:            true,
		Computed:            true,
		MarkdownDescription: "Configuration for UserDriven scaling mode.",
		Attributes: map[string]schema.Attribute{
			"avd_properties":    persistentAvdPropertiesSchema(),
			"triggers":          triggersSchema(),
			"auto_heal":         autoHealConfigSchema(),
			"working_hours":     workingHoursSchema(true),
			"os_disk_pre_stage": osDiskPreStageSchema(),
			"pre_stage_hosts":   userDrivenPreStageHostsSchema(),
		},
	}
}

func autoScaleWorkingHoursConfigSchema() schema.SingleNestedAttribute {
	return schema.SingleNestedAttribute{
		Optional:            true,
		Computed:            true,
		MarkdownDescription: "Configuration for WorkingHours scaling mode.",
		Attributes: map[string]schema.Attribute{
			"avd_properties":    persistentAvdPropertiesSchema(),
			"triggers":          triggersSchema(),
			"scale_in_policy":   workingHoursScaleInPolicySchema(),
			"auto_heal":         autoHealConfigSchema(),
			"working_hours":     workingHoursSchema(false),
			"os_disk_pre_stage": osDiskPreStageSchema(),
			"power_timing":      powerTimingSchema(),
		},
	}
}

func sharedAvdPropertiesSchema() schema.SingleNestedAttribute {
	return schema.SingleNestedAttribute{
		Required:            true,
		MarkdownDescription: "AVD properties for shared (pooled) host pools.",
		Attributes: map[string]schema.Attribute{
			"start_vm_on_connect": schema.BoolAttribute{
				Required:            true,
				MarkdownDescription: "Whether to start VMs on connect.",
			},
			"max_sessions_per_host": schema.Int64Attribute{
				Required:            true,
				MarkdownDescription: "Maximum sessions per host.",
			},
			"load_balancing": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Load balancing algorithm.",
				Validators: []validator.String{
					stringvalidator.OneOf(
						string(nmeapi.HostLoadBalancingEnumBreadthFirst),
						string(nmeapi.HostLoadBalancingEnumDepthFirst),
						string(nmeapi.HostLoadBalancingEnumPersistent),
						string(nmeapi.HostLoadBalancingEnumMultiplePersistent),
					),
				},
			},
		},
	}
}

func persistentAvdPropertiesSchema() schema.SingleNestedAttribute {
	return schema.SingleNestedAttribute{
		Required:            true,
		MarkdownDescription: "AVD properties for persistent host pools.",
		Attributes: map[string]schema.Attribute{
			"start_vm_on_connect": schema.BoolAttribute{
				Required:            true,
				MarkdownDescription: "Whether to start VMs on connect.",
			},
		},
	}
}

func hostPoolSizeSchema() schema.SingleNestedAttribute {
	return schema.SingleNestedAttribute{
		Required:            true,
		MarkdownDescription: "Host pool size configuration.",
		Attributes: map[string]schema.Attribute{
			"active_host_type": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "How active hosts are counted.",
				Validators: []validator.String{
					stringvalidator.OneOf(string(nmeapi.ActiveHostTypeRunning), string(nmeapi.ActiveHostTypeAvailableForConnection)),
				},
			},
			"host_pool_capacity": schema.Int64Attribute{
				Required:            true,
				MarkdownDescription: "Total host pool capacity.",
			},
			"min_active_hosts_count": schema.Int64Attribute{
				Required:            true,
				MarkdownDescription: "Minimum number of active hosts.",
			},
			"burst_capacity": schema.Int64Attribute{
				Required:            true,
				MarkdownDescription: "Burst capacity beyond pool capacity.",
			},
		},
	}
}

func triggersSchema() schema.ListNestedAttribute {
	return schema.ListNestedAttribute{
		Required:            true,
		MarkdownDescription: "Auto-scale triggers.",
		NestedObject: schema.NestedAttributeObject{
			Attributes: map[string]schema.Attribute{
				"trigger_type": schema.StringAttribute{
					Required:            true,
					MarkdownDescription: "Type of trigger.",
					Validators: []validator.String{
						stringvalidator.OneOf(
							string(nmeapi.AutoScaleCriteriaTypeCPUUsage),
							string(nmeapi.AutoScaleCriteriaTypeRAMUsage),
							string(nmeapi.AutoScaleCriteriaTypeAvgActiveSessions),
							string(nmeapi.AutoScaleCriteriaTypeAvailableUserSessionSingle),
							string(nmeapi.AutoScaleCriteriaTypeAvailableUserSessions),
							string(nmeapi.AutoScaleCriteriaTypeUserDriven),
							string(nmeapi.AutoScaleCriteriaTypePersonalAutoGrow),
							string(nmeapi.AutoScaleCriteriaTypePersonalAutoShrink),
						),
					},
				},
				"average_sessions": schema.SingleNestedAttribute{
					Optional:            true,
					Computed:            true,
					MarkdownDescription: "Average sessions trigger configuration.",
					Attributes: map[string]schema.Attribute{
						"scale_out": hostChangeSchema(),
						"scale_in":  hostChangeSchema(),
					},
				},
				"available_sessions": schema.SingleNestedAttribute{
					Optional:            true,
					Computed:            true,
					MarkdownDescription: "Available user sessions trigger configuration.",
					Attributes: map[string]schema.Attribute{
						"min_available_user_sessions": schema.Int64Attribute{
							Required:            true,
							MarkdownDescription: "Minimum available user sessions before scale-out.",
						},
						"max_available_user_sessions": schema.Int64Attribute{
							Required:            true,
							MarkdownDescription: "Maximum available user sessions before scale-in.",
						},
						"available_session_restriction": schema.StringAttribute{
							Required:            true,
							MarkdownDescription: "When available session restriction applies.",
							Validators: []validator.String{
								stringvalidator.OneOf(string(nmeapi.AvailableSessionRestrictionEnumAlways), string(nmeapi.AvailableSessionRestrictionEnumDuringWorkHours)),
							},
						},
						"outside_work_hours_sessions": schema.Int64Attribute{
							Optional:            true,
							Computed:            true,
							MarkdownDescription: "Available sessions outside work hours.",
						},
						"end_work_hours": schema.StringAttribute{
							Optional:            true,
							Computed:            true,
							MarkdownDescription: "End of work hours time span.",
						},
					},
				},
				"cpu": hostUsageConfigSchema("CPU usage trigger configuration."),
				"ram": hostUsageConfigSchema("RAM usage trigger configuration."),
				"user_driven": schema.SingleNestedAttribute{
					Optional:            true,
					Computed:            true,
					MarkdownDescription: "User-driven trigger configuration.",
					Attributes: map[string]schema.Attribute{
						"stop_delay_minutes": schema.Int64Attribute{
							Required:            true,
							MarkdownDescription: "Minutes to delay before stopping a host.",
						},
						"min_available_sessions": schema.Int64Attribute{
							Required:            true,
							MarkdownDescription: "Minimum available sessions.",
						},
						"bypass_drain_mode": schema.BoolAttribute{
							Required:            true,
							MarkdownDescription: "Whether to bypass drain mode.",
						},
					},
				},
				"personal_auto_grow":   personalAutoGrowConfigSchema(),
				"personal_auto_shrink": personalAutoShrinkConfigSchema(),
			},
		},
	}
}

func personalAutoGrowConfigSchema() schema.SingleNestedAttribute {
	return schema.SingleNestedAttribute{
		Optional:            true,
		Computed:            true,
		MarkdownDescription: "Personal auto-grow trigger configuration.",
		Attributes: map[string]schema.Attribute{
			"unit": schema.Int64Attribute{
				Required:            true,
				MarkdownDescription: "Growth unit (0 or 1).",
			},
			"unassigned_threshold": schema.Int64Attribute{
				Required:            true,
				MarkdownDescription: "Unassigned host threshold.",
			},
		},
	}
}

func personalAutoShrinkConfigSchema() schema.SingleNestedAttribute {
	return schema.SingleNestedAttribute{
		Optional:            true,
		Computed:            true,
		MarkdownDescription: "Personal auto-shrink trigger configuration.",
		Attributes: map[string]schema.Attribute{
			"session_type": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Sessions considered when shrinking: All or Active.",
				Validators: []validator.String{
					stringvalidator.OneOf(string(nmeapi.PersonalAutoShrinkSessionTypeAll), string(nmeapi.PersonalAutoShrinkSessionTypeActive)),
				},
			},
			"action": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Shrink action.",
				Validators: []validator.String{
					stringvalidator.OneOf(string(nmeapi.PersonalAutoShrinkActionDeleteVm)),
				},
			},
			"host_idle_days_threshold": schema.Int64Attribute{
				Required:            true,
				MarkdownDescription: "Host idle days threshold.",
			},
			"deletion_delay": schema.Int64Attribute{
				Required:            true,
				MarkdownDescription: "Deletion delay in days.",
			},
			"excluded_objects": schema.ListNestedAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Objects excluded from personal auto-shrink.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"object_id": schema.StringAttribute{
							Required:            true,
							MarkdownDescription: "Directory object ID.",
						},
						"object_type": schema.StringAttribute{
							Required:            true,
							MarkdownDescription: "Directory object type.",
							Validators: []validator.String{
								stringvalidator.OneOf(string(nmeapi.HostPoolAdObjectTypeUser), string(nmeapi.HostPoolAdObjectTypeGroup)),
							},
						},
					},
				},
			},
			"is_notifications_enabled": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Whether notifications are enabled.",
			},
			"exclude_unassigned": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Whether unassigned hosts are excluded.",
			},
			"notification_mailbox": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Notification mailbox.",
			},
			"admin_notification_emails": schema.ListAttribute{
				Optional:            true,
				Computed:            true,
				ElementType:         types.StringType,
				MarkdownDescription: "Admin notification email addresses.",
			},
			"notification_subject_template": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "User notification subject template.",
			},
			"notification_template": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "User notification template.",
			},
			"notification_frequency": schema.Int64Attribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Notification frequency.",
			},
			"admin_notification_template": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Admin notification template.",
			},
			"admin_notification_subject_template": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Admin notification subject template.",
			},
		},
	}
}

func hostChangeSchema() schema.SingleNestedAttribute {
	return schema.SingleNestedAttribute{
		Required:            true,
		MarkdownDescription: "Host change threshold.",
		Attributes: map[string]schema.Attribute{
			"host_change_count": schema.Int64Attribute{
				Required:            true,
				MarkdownDescription: "Number of hosts to add or remove.",
			},
			"value": schema.Float64Attribute{
				Required:            true,
				MarkdownDescription: "Threshold value.",
			},
		},
	}
}

func hostUsageConfigSchema(description string) schema.SingleNestedAttribute {
	return schema.SingleNestedAttribute{
		Optional:            true,
		Computed:            true,
		MarkdownDescription: description,
		Attributes: map[string]schema.Attribute{
			"scale_out": hostUsageSchema(),
			"scale_in":  hostUsageSchema(),
		},
	}
}

func hostUsageSchema() schema.SingleNestedAttribute {
	return schema.SingleNestedAttribute{
		Required:            true,
		MarkdownDescription: "Host usage threshold.",
		Attributes: map[string]schema.Attribute{
			"host_change_count": schema.Int64Attribute{
				Required:            true,
				MarkdownDescription: "Number of hosts to add or remove.",
			},
			"value": schema.Float64Attribute{
				Required:            true,
				MarkdownDescription: "Usage percentage threshold.",
			},
			"average_time_range_in_minutes": schema.Int64Attribute{
				Required:            true,
				MarkdownDescription: "Time range in minutes for averaging.",
			},
		},
	}
}

func scaleInPolicySchema() schema.SingleNestedAttribute {
	return schema.SingleNestedAttribute{
		Required:            true,
		MarkdownDescription: "Scale-in policy configuration.",
		Attributes: map[string]schema.Attribute{
			"restriction": schema.SingleNestedAttribute{
				Required:            true,
				MarkdownDescription: "Time restriction for scale-in.",
				Attributes: map[string]schema.Attribute{
					"enable": schema.BoolAttribute{
						Required:            true,
						MarkdownDescription: "Whether scale-in time restriction is enabled.",
					},
					"time_range": schema.SingleNestedAttribute{
						Optional:            true,
						Computed:            true,
						MarkdownDescription: "Time range during which scale-in is restricted.",
						Attributes: map[string]schema.Attribute{
							"start_hour": schema.Int64Attribute{
								Required: true,
							},
							"start_minutes": schema.Int64Attribute{
								Required: true,
							},
							"end_hour": schema.Int64Attribute{
								Required: true,
							},
							"end_minutes": schema.Int64Attribute{
								Required: true,
							},
						},
					},
					"put_to_drain_mode": schema.BoolAttribute{
						Required:            true,
						MarkdownDescription: "Whether to put hosts in drain mode when restricted.",
					},
				},
			},
			"aggressiveness": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Scale-in aggressiveness level.",
				Validators: []validator.String{
					stringvalidator.OneOf(
						string(nmeapi.HostProcessingAggressivenessEnumHigh),
						string(nmeapi.HostProcessingAggressivenessEnumMedium),
						string(nmeapi.HostProcessingAggressivenessEnumLow),
					),
				},
			},
			"messaging": warningMessageSchema(),
		},
	}
}

func workingHoursScaleInPolicySchema() schema.SingleNestedAttribute {
	return schema.SingleNestedAttribute{
		Required:            true,
		MarkdownDescription: "Working hours scale-in policy.",
		Attributes: map[string]schema.Attribute{
			"aggressiveness": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Scale-in aggressiveness level.",
				Validators: []validator.String{
					stringvalidator.OneOf(
						string(nmeapi.HostProcessingAggressivenessEnumHigh),
						string(nmeapi.HostProcessingAggressivenessEnumMedium),
						string(nmeapi.HostProcessingAggressivenessEnumLow),
					),
				},
			},
			"messaging": warningMessageSchema(),
		},
	}
}

func warningMessageSchema() schema.SingleNestedAttribute {
	return schema.SingleNestedAttribute{
		Required:            true,
		MarkdownDescription: "Warning message settings for users before host removal.",
		Attributes: map[string]schema.Attribute{
			"minutes_before_remove": schema.Int64Attribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Minutes before removal to send warning.",
			},
			"message": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Warning message text.",
			},
		},
	}
}

func rollingDrainModeSchema() schema.SingleNestedAttribute {
	return schema.SingleNestedAttribute{
		Required:            true,
		MarkdownDescription: "Rolling drain mode configuration.",
		Attributes: map[string]schema.Attribute{
			"is_enabled": schema.BoolAttribute{
				Required:            true,
				MarkdownDescription: "Whether rolling drain mode is enabled.",
			},
			"windows": schema.ListNestedAttribute{
				Required:            true,
				MarkdownDescription: "Rolling drain mode windows.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"name": schema.StringAttribute{
							Required:            true,
							MarkdownDescription: "Window name.",
						},
						"start_time": schema.StringAttribute{
							Required:            true,
							MarkdownDescription: "Window start time (time span format).",
						},
						"percent": schema.Int64Attribute{
							Required:            true,
							MarkdownDescription: "Percentage of hosts to drain.",
						},
						"load_balancing": schema.StringAttribute{
							Optional:            true,
							Computed:            true,
							MarkdownDescription: "Load balancing override for this window.",
							Validators: []validator.String{
								stringvalidator.OneOf(
									string(nmeapi.HostLoadBalancingEnumBreadthFirst),
									string(nmeapi.HostLoadBalancingEnumDepthFirst),
									string(nmeapi.HostLoadBalancingEnumPersistent),
									string(nmeapi.HostLoadBalancingEnumMultiplePersistent),
								),
							},
						},
						"scale_in_aggressiveness": schema.StringAttribute{
							Optional:            true,
							Computed:            true,
							MarkdownDescription: "Scale-in aggressiveness override for this window.",
							Validators: []validator.String{
								stringvalidator.OneOf(
									string(nmeapi.HostProcessingAggressivenessEnumHigh),
									string(nmeapi.HostProcessingAggressivenessEnumMedium),
									string(nmeapi.HostProcessingAggressivenessEnumLow),
								),
							},
						},
					},
				},
			},
		},
	}
}

func preStageHostsConfigSchema() schema.SingleNestedAttribute {
	return schema.SingleNestedAttribute{
		Required:            true,
		MarkdownDescription: "Pre-stage hosts configuration.",
		Attributes: map[string]schema.Attribute{
			"enable": schema.BoolAttribute{
				Required:            true,
				MarkdownDescription: "Whether pre-staging is enabled.",
			},
			"config": preStageHostsConfigItemSchema(true),
			"is_multiple_configs_mode": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Whether multiple configs mode is used.",
			},
			"configs": schema.ListNestedAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Multiple pre-stage configurations.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: preStageHostsConfigItemAttributes(),
				},
			},
			"intelligent_prestage_mode": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Intelligent pre-stage mode.",
				Validators: []validator.String{
					stringvalidator.OneOf(string(nmeapi.IntelligentPreStageModeHybrid), string(nmeapi.IntelligentPreStageModeAutomated)),
				},
			},
		},
	}
}

func preStageHostsConfigItemSchema(optional bool) schema.SingleNestedAttribute {
	return schema.SingleNestedAttribute{
		Optional:            optional,
		Computed:            optional,
		MarkdownDescription: "Single pre-stage configuration.",
		Attributes:          preStageHostsConfigItemAttributes(),
	}
}

func preStageHostsConfigItemAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"days": schema.ListAttribute{
			Required:            true,
			ElementType:         types.Int64Type,
			MarkdownDescription: "Days of week (0=Sunday, 6=Saturday).",
		},
		"start_work": timeIntervalSchema(),
		"hosts_to_be_ready_measure_type": schema.StringAttribute{
			Required:            true,
			MarkdownDescription: "Measure type for hosts to be ready.",
			Validators: []validator.String{
				stringvalidator.OneOf(string(nmeapi.HostsMeasureTypeEnumCount), string(nmeapi.HostsMeasureTypeEnumPercent)),
			},
		},
		"hosts_to_be_ready": schema.Int64Attribute{
			Required:            true,
			MarkdownDescription: "Number/percentage of hosts to be ready.",
		},
		"pre_stage_disk_type": schema.BoolAttribute{
			Required:            true,
			MarkdownDescription: "Whether to pre-stage disk type.",
		},
		"pre_stage_unassigned": schema.BoolAttribute{
			Required:            true,
			MarkdownDescription: "Whether to pre-stage unassigned.",
		},
		"pre_stage_unassigned_hosts": schema.BoolAttribute{
			Required:            true,
			MarkdownDescription: "Whether to pre-stage unassigned hosts.",
		},
	}
}

func timeIntervalSchema() schema.SingleNestedAttribute {
	return schema.SingleNestedAttribute{
		Required:            true,
		MarkdownDescription: "Time interval.",
		Attributes: map[string]schema.Attribute{
			"hour": schema.Int64Attribute{
				Required:            true,
				MarkdownDescription: "Hour component.",
			},
			"minutes": schema.Int64Attribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Minutes component.",
			},
			"duration": schema.Int64Attribute{
				Required:            true,
				MarkdownDescription: "Duration in minutes.",
			},
		},
	}
}

func autoHealConfigSchema() schema.SingleNestedAttribute {
	return schema.SingleNestedAttribute{
		Required:            true,
		MarkdownDescription: "Auto-heal configuration.",
		Attributes: map[string]schema.Attribute{
			"enable": schema.BoolAttribute{
				Required:            true,
				MarkdownDescription: "Whether auto-heal is enabled.",
			},
			"configs": schema.ListNestedAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Multiple auto-heal configurations.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: autoHealConfigItemAttributes(),
				},
			},
		},
	}
}

func autoHealConfigItemAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"wvd_statuses": schema.ListAttribute{
			Required:            true,
			ElementType:         types.StringType,
			MarkdownDescription: "WVD statuses to trigger auto-heal.",
		},
		"session_criteria": schema.StringAttribute{
			Required:            true,
			MarkdownDescription: "Session criteria for auto-heal.",
			Validators: []validator.String{
				stringvalidator.OneOf(
					string(nmeapi.AutoHealSessionCriteriaEnumWithoutSessions),
					string(nmeapi.AutoHealSessionCriteriaEnumWithoutActive),
					string(nmeapi.AutoHealSessionCriteriaEnumWithActive),
				),
			},
		},
		"stale_heartbeat_minutes": schema.Int64Attribute{
			Optional:            true,
			Computed:            true,
			MarkdownDescription: "Stale heartbeat threshold in minutes.",
		},
		"wait_minutes_before_first_action": schema.Int64Attribute{
			Optional:            true,
			Computed:            true,
			MarkdownDescription: "Minutes to wait before first action.",
		},
		"wait_minutes": schema.Int64Attribute{
			Required:            true,
			MarkdownDescription: "Minutes to wait between actions.",
		},
		"actions": schema.ListNestedAttribute{
			Optional:            true,
			Computed:            true,
			MarkdownDescription: "Auto-heal actions.",
			NestedObject: schema.NestedAttributeObject{
				Attributes: map[string]schema.Attribute{
					"type": schema.StringAttribute{
						Required:            true,
						MarkdownDescription: "Action type.",
						Validators: []validator.String{
							stringvalidator.OneOf(
								string(nmeapi.AutoHealActionTypeRestartVm),
								string(nmeapi.AutoHealActionTypeScriptedAction),
								string(nmeapi.AutoHealActionTypeRemoveVm),
							),
						},
					},
					"scripted_action_id": schema.Int64Attribute{
						Optional:            true,
						Computed:            true,
						MarkdownDescription: "Scripted action ID (required when type is ScriptedAction).",
					},
				},
			},
		},
	}
}

func workingHoursSchema(optional bool) schema.SingleNestedAttribute {
	return schema.SingleNestedAttribute{
		Optional:            optional,
		Computed:            optional,
		Required:            !optional,
		MarkdownDescription: "Working hours schedule.",
		Attributes: map[string]schema.Attribute{
			"days": schema.ListAttribute{
				Required:            true,
				ElementType:         types.Int64Type,
				MarkdownDescription: "Days of week (0=Sunday, 6=Saturday).",
			},
			"time_interval": timeIntervalSchema(),
		},
	}
}

func osDiskPreStageSchema() schema.SingleNestedAttribute {
	return schema.SingleNestedAttribute{
		Required:            true,
		MarkdownDescription: "OS disk pre-stage configuration.",
		Attributes: map[string]schema.Attribute{
			"mode": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "OS disk pre-stage mode.",
				Validators: []validator.String{
					stringvalidator.OneOf(
						string(nmeapi.OsDiskPreStageModeNone),
						string(nmeapi.OsDiskPreStageModeDefault),
						string(nmeapi.OsDiskPreStageModeHybrid),
						string(nmeapi.OsDiskPreStageModeAutomated),
					),
				},
			},
			"target": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Target hosts for pre-staging.",
				Validators: []validator.String{
					stringvalidator.OneOf(string(nmeapi.AutoScaleTargetHostsAll), string(nmeapi.AutoScaleTargetHostsAssigned)),
				},
			},
		},
	}
}

func userDrivenPreStageHostsSchema() schema.SingleNestedAttribute {
	return schema.SingleNestedAttribute{
		Optional:            true,
		Computed:            true,
		MarkdownDescription: "User-driven pre-stage hosts configuration.",
		Attributes: map[string]schema.Attribute{
			"enable": schema.BoolAttribute{
				Required:            true,
				MarkdownDescription: "Whether pre-stage hosts is enabled.",
			},
			"configs": schema.ListNestedAttribute{
				Required:            true,
				MarkdownDescription: "Pre-stage host configurations.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"days": schema.ListAttribute{
							Required:            true,
							ElementType:         types.Int64Type,
							MarkdownDescription: "Days of week (0=Sunday, 6=Saturday).",
						},
						"start_work": schema.StringAttribute{
							Required:            true,
							MarkdownDescription: "Start work time span.",
						},
						"duration_minutes": schema.Int64Attribute{
							Required:            true,
							MarkdownDescription: "Duration in minutes.",
						},
					},
				},
			},
			"pre_stage_if_unassigned": schema.BoolAttribute{
				Required:            true,
				MarkdownDescription: "Whether to pre-stage if host is unassigned.",
			},
		},
	}
}

func powerTimingSchema() schema.SingleNestedAttribute {
	return schema.SingleNestedAttribute{
		Required:            true,
		MarkdownDescription: "Power timing configuration.",
		Attributes: map[string]schema.Attribute{
			"power_on_timing": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "When to power on hosts.",
				Validators: []validator.String{
					stringvalidator.OneOf(
						string(nmeapi.WorkingHoursScalingBehaviorEnumOneTime),
						string(nmeapi.WorkingHoursScalingBehaviorEnumContinuously),
						string(nmeapi.WorkingHoursScalingBehaviorEnumNever),
					),
				},
			},
			"power_off_timing": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "When to power off hosts.",
				Validators: []validator.String{
					stringvalidator.OneOf(
						string(nmeapi.WorkingHoursScalingBehaviorEnumOneTime),
						string(nmeapi.WorkingHoursScalingBehaviorEnumContinuously),
						string(nmeapi.WorkingHoursScalingBehaviorEnumNever),
					),
				},
			},
			"target_hosts": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Target hosts for power timing.",
				Validators: []validator.String{
					stringvalidator.OneOf(string(nmeapi.AutoScaleTargetHostsAll), string(nmeapi.AutoScaleTargetHostsAssigned)),
				},
			},
		},
	}
}

// --- Configure ---

func (r *autoScaleProfileResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

// --- CRUD ---

func (r *autoScaleProfileResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan autoScaleProfileModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	generatedInput := expandAutoScaleProfileCreate(ctx, plan, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	generatedReq := nmeapi.NmeAutoScaleProfileNewApplicationJSON(generatedInput)

	profile, err := r.client.NmeAutoScaleProfileNew(ctx, &generatedReq)
	if err != nil {
		resp.Diagnostics.AddError("Unable to create Auto Scale profile", generatedClientErrorDetail(err))
		return
	}

	state := flattenAutoScaleProfile(ctx, *profile, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *autoScaleProfileResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state autoScaleProfileModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id, err := strconv.ParseInt(state.ID.ValueString(), 10, 32)
	if err != nil {
		resp.Diagnostics.AddError("Invalid Auto Scale profile ID", err.Error())
		return
	}

	profile, err := getGeneratedAutoScaleByID(ctx, r.client, int32(id))
	if errors.Is(err, errNMEObjectNotFound) || isGeneratedNotFoundError(err) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Unable to read Auto Scale profile", generatedClientErrorDetail(err))
		return
	}

	newState := flattenAutoScaleProfile(ctx, *profile, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &newState)...)
}

func (r *autoScaleProfileResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan autoScaleProfileModel
	var state autoScaleProfileModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id, err := strconv.ParseInt(state.ID.ValueString(), 10, 32)
	if err != nil {
		resp.Diagnostics.AddError("Invalid Auto Scale profile ID", err.Error())
		return
	}

	generatedInput := expandAutoScaleProfileUpdate(ctx, plan, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	generatedReq := nmeapi.NmeAutoScaleProfileUpdateApplicationJSON(generatedInput)

	profile, err := r.client.NmeAutoScaleProfileUpdate(ctx, &generatedReq, nmeapi.NmeAutoScaleProfileUpdateParams{ProfileId: int32(id)})
	if err != nil {
		resp.Diagnostics.AddError("Unable to update Auto Scale profile", generatedClientErrorDetail(err))
		return
	}

	newState := flattenAutoScaleProfile(ctx, *profile, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &newState)...)
}

func (r *autoScaleProfileResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state autoScaleProfileModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id, err := strconv.ParseInt(state.ID.ValueString(), 10, 32)
	if err != nil {
		resp.Diagnostics.AddError("Invalid Auto Scale profile ID", err.Error())
		return
	}

	if err := r.client.NmeAutoScaleProfileRemove(ctx, nmeapi.NmeAutoScaleProfileRemoveParams{ProfileId: int32(id)}); err != nil && !isGeneratedNotFoundError(err) {
		resp.Diagnostics.AddError("Unable to delete Auto Scale profile", generatedClientErrorDetail(err))
	}
}

func (r *autoScaleProfileResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
}

// --- Expand functions (Terraform → API) ---

func expandAutoScaleProfileCreate(ctx context.Context, model autoScaleProfileModel, diags *diag.Diagnostics) nmeapi.AutoScaleProfileCreate {
	result := nmeapi.AutoScaleProfileCreate{
		Mode: nmeapi.ScalingModeEnum(model.Mode.ValueString()),
		Name: model.Name.ValueString(),
	}
	if !model.Description.IsNull() && !model.Description.IsUnknown() {
		result.Description = nmeapi.NewOptNilString(model.Description.ValueString())
	}
	if defaultModel, ok := expandObject[autoScaleDefaultConfigModel](ctx, model.Default, diags); ok {
		result.Default = nmeapi.NewOptNilAutoScaleDefaultConfiguration(expandAutoScaleDefaultConfig(ctx, defaultModel, diags))
	}
	if userDrivenModel, ok := expandObject[autoScaleUserDrivenConfigModel](ctx, model.UserDriven, diags); ok {
		result.UserDriven = nmeapi.NewOptNilAutoScaleUserDrivenConfigurationCreate(expandAutoScaleUserDrivenConfigCreate(ctx, userDrivenModel, diags))
	}
	if workingHoursModelValue, ok := expandObject[autoScaleWorkingHoursConfigModel](ctx, model.WorkingHours, diags); ok {
		result.WorkingHours = nmeapi.NewOptNilAutoScaleWorkingHoursConfiguration(expandAutoScaleWorkingHoursConfig(ctx, workingHoursModelValue, diags))
	}
	return result
}

func expandAutoScaleProfileUpdate(ctx context.Context, model autoScaleProfileModel, diags *diag.Diagnostics) nmeapi.AutoScaleProfileUpdate {
	result := nmeapi.AutoScaleProfileUpdate{
		Name: nmeapi.NewOptNilString(model.Name.ValueString()),
	}
	if !model.Description.IsNull() && !model.Description.IsUnknown() {
		result.Description = nmeapi.NewOptNilString(model.Description.ValueString())
	}
	if defaultModel, ok := expandObject[autoScaleDefaultConfigModel](ctx, model.Default, diags); ok {
		result.Default = nmeapi.NewOptNilAutoScaleDefaultConfigurationUpdate(expandAutoScaleDefaultConfigUpdate(ctx, defaultModel, diags))
	}
	if userDrivenModel, ok := expandObject[autoScaleUserDrivenConfigModel](ctx, model.UserDriven, diags); ok {
		result.UserDriven = nmeapi.NewOptNilAutoScaleUserDrivenConfigurationUpdate(expandAutoScaleUserDrivenConfigUpdate(ctx, userDrivenModel, diags))
	}
	if workingHoursModelValue, ok := expandObject[autoScaleWorkingHoursConfigModel](ctx, model.WorkingHours, diags); ok {
		result.WorkingHours = nmeapi.NewOptNilAutoScaleWorkingHoursConfigurationUpdate(expandAutoScaleWorkingHoursConfigUpdate(ctx, workingHoursModelValue, diags))
	}
	return result
}

func expandAutoScaleDefaultConfig(ctx context.Context, model autoScaleDefaultConfigModel, diags *diag.Diagnostics) nmeapi.AutoScaleDefaultConfiguration {
	return nmeapi.AutoScaleDefaultConfiguration{
		AutoScaleMethod:  optNilAutoScaleMethod(model.AutoScaleMethod),
		AvdProperties:    expandSharedAvdProperties(model.AvdProperties),
		Size:             expandHostPoolSize(model.Size),
		Triggers:         expandTriggers(ctx, model.Triggers, diags),
		ScaleInPolicy:    expandScaleInPolicy(ctx, model.ScaleInPolicy, diags),
		RollingDrainMode: expandRollingDrainMode(model.RollingDrainMode),
		PreStage:         expandPreStageHostsConfig(ctx, model.PreStage, diags),
		AutoHeal:         expandAutoHealConfig(ctx, model.AutoHeal, diags),
	}
}

func expandAutoScaleDefaultConfigUpdate(ctx context.Context, model autoScaleDefaultConfigModel, diags *diag.Diagnostics) nmeapi.AutoScaleDefaultConfigurationUpdate {
	return nmeapi.AutoScaleDefaultConfigurationUpdate{
		AutoScaleMethod:  optNilAutoScaleMethod(model.AutoScaleMethod),
		AvdProperties:    nmeapi.NewOptNilSharedAvdProperties(expandSharedAvdProperties(model.AvdProperties)),
		Size:             nmeapi.NewOptNilHostPoolSize(expandHostPoolSize(model.Size)),
		ScaleInPolicy:    nmeapi.NewOptNilScaleInPolicy(expandScaleInPolicy(ctx, model.ScaleInPolicy, diags)),
		Triggers:         nmeapi.NewOptNilDynamicPoolTriggerInfoArray(expandTriggers(ctx, model.Triggers, diags)),
		RollingDrainMode: nmeapi.NewOptNilRollingDrainModeConfiguration(expandRollingDrainMode(model.RollingDrainMode)),
		PreStage:         nmeapi.NewOptNilPreStageHostsConfiguration(expandPreStageHostsConfig(ctx, model.PreStage, diags)),
		AutoHeal:         nmeapi.NewOptNilAutoHealConfiguration(expandAutoHealConfig(ctx, model.AutoHeal, diags)),
	}
}

func expandAutoScaleUserDrivenConfigCreate(ctx context.Context, model autoScaleUserDrivenConfigModel, diags *diag.Diagnostics) nmeapi.AutoScaleUserDrivenConfigurationCreate {
	result := nmeapi.AutoScaleUserDrivenConfigurationCreate{
		AvdProperties:  expandPersistentAvdProperties(model.AvdProperties),
		Triggers:       expandTriggers(ctx, model.Triggers, diags),
		AutoHeal:       expandAutoHealConfig(ctx, model.AutoHeal, diags),
		OsDiskPreStage: expandOsDiskPreStage(model.OsDiskPreStage),
	}
	if workingHoursModelValue, ok := expandObject[workingHoursModel](ctx, model.WorkingHours, diags); ok {
		result.WorkingHours = nmeapi.NewOptNilWorkingHours(expandWorkingHours(ctx, workingHoursModelValue, diags))
	}
	if preStageHostsModel, ok := expandObject[userDrivenPreStageHostsConfigModel](ctx, model.PreStageHosts, diags); ok {
		result.PreStageHosts = nmeapi.NewOptNilUserDrivenPreStageHostsConfiguration(expandUserDrivenPreStageHosts(ctx, preStageHostsModel, diags))
	}
	return result
}

func expandAutoScaleUserDrivenConfigUpdate(ctx context.Context, model autoScaleUserDrivenConfigModel, diags *diag.Diagnostics) nmeapi.AutoScaleUserDrivenConfigurationUpdate {
	result := nmeapi.AutoScaleUserDrivenConfigurationUpdate{
		AvdProperties:  nmeapi.NewOptNilPersistentAvdProperties(expandPersistentAvdProperties(model.AvdProperties)),
		Triggers:       nmeapi.NewOptNilDynamicPoolTriggerInfoArray(expandTriggers(ctx, model.Triggers, diags)),
		AutoHeal:       nmeapi.NewOptNilAutoHealConfiguration(expandAutoHealConfig(ctx, model.AutoHeal, diags)),
		OsDiskPreStage: nmeapi.NewOptNilOsDiskPreStage(expandOsDiskPreStage(model.OsDiskPreStage)),
	}
	if workingHoursModelValue, ok := expandObject[workingHoursModel](ctx, model.WorkingHours, diags); ok {
		result.WorkingHours = nmeapi.NewOptNilWorkingHours(expandWorkingHours(ctx, workingHoursModelValue, diags))
	}
	if preStageHostsModel, ok := expandObject[userDrivenPreStageHostsConfigModel](ctx, model.PreStageHosts, diags); ok {
		result.PreStageHosts = nmeapi.NewOptNilUserDrivenPreStageHostsConfiguration(expandUserDrivenPreStageHosts(ctx, preStageHostsModel, diags))
	}
	return result
}

func expandAutoScaleWorkingHoursConfig(ctx context.Context, model autoScaleWorkingHoursConfigModel, diags *diag.Diagnostics) nmeapi.AutoScaleWorkingHoursConfiguration {
	return nmeapi.AutoScaleWorkingHoursConfiguration{
		AvdProperties:  expandPersistentAvdProperties(model.AvdProperties),
		Triggers:       expandTriggers(ctx, model.Triggers, diags),
		ScaleInPolicy:  expandWorkingHoursScaleInPolicy(model.ScaleInPolicy),
		AutoHeal:       expandAutoHealConfig(ctx, model.AutoHeal, diags),
		WorkingHours:   expandWorkingHours(ctx, model.WorkingHours, diags),
		OsDiskPreStage: expandOsDiskPreStage(model.OsDiskPreStage),
		PowerTiming:    expandPowerTiming(model.PowerTiming),
	}
}

func expandAutoScaleWorkingHoursConfigUpdate(ctx context.Context, model autoScaleWorkingHoursConfigModel, diags *diag.Diagnostics) nmeapi.AutoScaleWorkingHoursConfigurationUpdate {
	return nmeapi.AutoScaleWorkingHoursConfigurationUpdate{
		AvdProperties:  nmeapi.NewOptNilPersistentAvdProperties(expandPersistentAvdProperties(model.AvdProperties)),
		Triggers:       nmeapi.NewOptNilDynamicPoolTriggerInfoArray(expandTriggers(ctx, model.Triggers, diags)),
		ScaleInPolicy:  nmeapi.NewOptNilWorkingHoursScaleInPolicy(expandWorkingHoursScaleInPolicy(model.ScaleInPolicy)),
		AutoHeal:       nmeapi.NewOptNilAutoHealConfiguration(expandAutoHealConfig(ctx, model.AutoHeal, diags)),
		WorkingHours:   nmeapi.NewOptNilWorkingHours(expandWorkingHours(ctx, model.WorkingHours, diags)),
		OsDiskPreStage: nmeapi.NewOptNilOsDiskPreStage(expandOsDiskPreStage(model.OsDiskPreStage)),
		PowerTiming:    nmeapi.NewOptNilPowerTimingConfiguration(expandPowerTiming(model.PowerTiming)),
	}
}

func expandSharedAvdProperties(model sharedAvdPropertiesModel) nmeapi.SharedAvdProperties {
	return nmeapi.SharedAvdProperties{
		StartVmOnConnect:   model.StartVmOnConnect.ValueBool(),
		MaxSessionsPerHost: int32(model.MaxSessionsPerHost.ValueInt64()),
		LoadBalancing:      nmeapi.HostLoadBalancingEnum(model.LoadBalancing.ValueString()),
	}
}

func expandPersistentAvdProperties(model persistentAvdPropertiesModel) nmeapi.PersistentAvdProperties {
	return nmeapi.PersistentAvdProperties{
		StartVmOnConnect: model.StartVmOnConnect.ValueBool(),
	}
}

func expandHostPoolSize(model hostPoolSizeModel) nmeapi.HostPoolSize {
	return nmeapi.HostPoolSize{
		ActiveHostType:      nmeapi.ActiveHostType(model.ActiveHostType.ValueString()),
		HostPoolCapacity:    int32(model.HostPoolCapacity.ValueInt64()),
		MinActiveHostsCount: int32(model.MinActiveHostsCount.ValueInt64()),
		BurstCapacity:       int32(model.BurstCapacity.ValueInt64()),
	}
}

func expandTriggers(ctx context.Context, models []dynamicPoolTriggerModel, diags *diag.Diagnostics) []nmeapi.DynamicPoolTriggerInfo {
	if models == nil {
		return nil
	}
	triggers := make([]nmeapi.DynamicPoolTriggerInfo, len(models))
	for i, m := range models {
		triggers[i] = expandTrigger(ctx, m, diags)
	}
	return triggers
}

func expandTrigger(ctx context.Context, model dynamicPoolTriggerModel, diags *diag.Diagnostics) nmeapi.DynamicPoolTriggerInfo {
	trigger := nmeapi.DynamicPoolTriggerInfo{
		TriggerType: nmeapi.AutoScaleCriteriaType(model.TriggerType.ValueString()),
	}
	if averageSessionsModel, ok := expandObject[activeSessionsConfigModel](ctx, model.AverageSessions, diags); ok {
		trigger.AverageSessions = nmeapi.NewOptNilActiveSessionsConfiguration(nmeapi.ActiveSessionsConfiguration{
			ScaleOut: expandHostChange(averageSessionsModel.ScaleOut),
			ScaleIn:  expandHostChange(averageSessionsModel.ScaleIn),
		})
	}
	if availableSessionsModel, ok := expandObject[availableUserSessionsConfigModel](ctx, model.AvailableSessions, diags); ok {
		cfg := nmeapi.AvailableUserSessionsConfiguration{
			MinAvailableUserSessions:    int32(availableSessionsModel.MinAvailableUserSessions.ValueInt64()),
			MaxAvailableUserSessions:    int32(availableSessionsModel.MaxAvailableUserSessions.ValueInt64()),
			AvailableSessionRestriction: nmeapi.AvailableSessionRestrictionEnum(availableSessionsModel.AvailableSessionRestriction.ValueString()),
			OutsideWorkHoursSessions:    optNilInt32(availableSessionsModel.OutsideWorkHoursSessions),
			EndWorkHours:                optNilString(availableSessionsModel.EndWorkHours),
		}
		trigger.AvailableSessions = nmeapi.NewOptNilAvailableUserSessionsConfiguration(cfg)
	}
	if cpuModel, ok := expandObject[hostUsageConfigModel](ctx, model.CPU, diags); ok {
		trigger.CPU = nmeapi.NewOptNilHostUsageConfiguration(nmeapi.HostUsageConfiguration{
			ScaleOut: expandHostUsage(cpuModel.ScaleOut),
			ScaleIn:  expandHostUsage(cpuModel.ScaleIn),
		})
	}
	if ramModel, ok := expandObject[hostUsageConfigModel](ctx, model.RAM, diags); ok {
		trigger.RAM = nmeapi.NewOptNilHostUsageConfiguration(nmeapi.HostUsageConfiguration{
			ScaleOut: expandHostUsage(ramModel.ScaleOut),
			ScaleIn:  expandHostUsage(ramModel.ScaleIn),
		})
	}
	if userDrivenModel, ok := expandObject[userDrivenTriggerConfigModel](ctx, model.UserDriven, diags); ok {
		trigger.UserDriven = nmeapi.NewOptNilUserDrivenConfiguration(nmeapi.UserDrivenConfiguration{
			StopDelayMinutes:     int32(userDrivenModel.StopDelayMinutes.ValueInt64()),
			MinAvailableSessions: int32(userDrivenModel.MinAvailableSessions.ValueInt64()),
			BypassDrainMode:      userDrivenModel.BypassDrainMode.ValueBool(),
		})
	}
	if personalAutoGrowModel, ok := expandObject[personalAutoGrowConfigModel](ctx, model.PersonalAutoGrow, diags); ok {
		trigger.PersonalAutoGrow = nmeapi.NewOptNilPersonalAutoGrowConfiguration(nmeapi.PersonalAutoGrowConfiguration{
			Unit:                nmeapi.PersonalAutoGrowUnit(personalAutoGrowModel.Unit.ValueInt64()),
			UnassignedThreshold: int32(personalAutoGrowModel.UnassignedThreshold.ValueInt64()),
		})
	}
	if personalAutoShrinkModel, ok := expandObject[personalAutoShrinkConfigModel](ctx, model.PersonalAutoShrink, diags); ok {
		cfg := nmeapi.PersonalAutoShrinkConfiguration{
			SessionType:                      nmeapi.PersonalAutoShrinkSessionType(personalAutoShrinkModel.SessionType.ValueString()),
			Action:                           nmeapi.PersonalAutoShrinkAction(personalAutoShrinkModel.Action.ValueString()),
			HostIdleDaysThreshold:            int32(personalAutoShrinkModel.HostIdleDaysThreshold.ValueInt64()),
			DeletionDelay:                    int32(personalAutoShrinkModel.DeletionDelay.ValueInt64()),
			IsNotificationsEnabled:           optNilBool(personalAutoShrinkModel.IsNotificationsEnabled),
			ExcludeUnassigned:                optNilBool(personalAutoShrinkModel.ExcludeUnassigned),
			NotificationMailbox:              optNilString(personalAutoShrinkModel.NotificationMailbox),
			AdminNotificationEmails:          optNilStringArray(ctx, personalAutoShrinkModel.AdminNotificationEmails, diags),
			NotificationSubjectTemplate:      optNilString(personalAutoShrinkModel.NotificationSubjectTemplate),
			NotificationTemplate:             optNilString(personalAutoShrinkModel.NotificationTemplate),
			NotificationFrequency:            optNilInt32(personalAutoShrinkModel.NotificationFrequency),
			AdminNotificationTemplate:        optNilString(personalAutoShrinkModel.AdminNotificationTemplate),
			AdminNotificationSubjectTemplate: optNilString(personalAutoShrinkModel.AdminNotificationSubjectTemplate),
		}
		if !personalAutoShrinkModel.ExcludedObjects.IsNull() && !personalAutoShrinkModel.ExcludedObjects.IsUnknown() {
			cfg.ExludedObjects = nmeapi.NewOptNilAutoScaleAdObjectArray(autoScaleAdObjectListFromTerraform(ctx, personalAutoShrinkModel.ExcludedObjects, diags))
		}

		trigger.PersonalAutoShrink = nmeapi.NewOptNilPersonalAutoShrinkConfiguration(cfg)
	}
	return trigger
}

func expandHostChange(model hostChangeModel) nmeapi.HostChange {
	return nmeapi.HostChange{
		HostChangeCount: int32(model.HostChangeCount.ValueInt64()),
		Value:           float32(model.Value.ValueFloat64()),
	}
}

func expandHostUsage(model hostUsageModel) nmeapi.HostUsage {
	return nmeapi.HostUsage{
		HostChangeCount:           int32(model.HostChangeCount.ValueInt64()),
		Value:                     float32(model.Value.ValueFloat64()),
		AverageTimeRangeInMinutes: int32(model.AverageTimeRangeInMinutes.ValueInt64()),
	}
}

func expandScaleInPolicy(ctx context.Context, model scaleInPolicyModel, diags *diag.Diagnostics) nmeapi.ScaleInPolicy {
	return nmeapi.ScaleInPolicy{
		Restriction:    expandScaleInTimeRestriction(ctx, model.Restriction, diags),
		Aggressiveness: nmeapi.HostProcessingAggressivenessEnum(model.Aggressiveness.ValueString()),
		Messaging:      expandWarningMessage(model.Messaging),
	}
}

func expandWorkingHoursScaleInPolicy(model workingHoursScaleInModel) nmeapi.WorkingHoursScaleInPolicy {
	return nmeapi.WorkingHoursScaleInPolicy{
		Aggressiveness: nmeapi.HostProcessingAggressivenessEnum(model.Aggressiveness.ValueString()),
		Messaging:      expandWarningMessage(model.Messaging),
	}
}

func expandScaleInTimeRestriction(ctx context.Context, model scaleInTimeRestrictionModel, diags *diag.Diagnostics) nmeapi.ScaleInTimeRestrictionConfiguration {
	result := nmeapi.ScaleInTimeRestrictionConfiguration{
		Enable:         model.Enable.ValueBool(),
		PutToDrainMode: model.PutToDrainMode.ValueBool(),
	}
	if timeRangeModelValue, ok := expandObject[timeRangeModel](ctx, model.TimeRange, diags); ok {
		result.TimeRange = nmeapi.NewOptNilTimeRange(nmeapi.TimeRange{
			StartHour:    int32(timeRangeModelValue.StartHour.ValueInt64()),
			StartMinutes: int32(timeRangeModelValue.StartMinutes.ValueInt64()),
			EndHour:      int32(timeRangeModelValue.EndHour.ValueInt64()),
			EndMinutes:   int32(timeRangeModelValue.EndMinutes.ValueInt64()),
		})
	}
	return result
}

func expandWarningMessage(model warningMessageModel) nmeapi.WarningMessageSettings {
	return nmeapi.WarningMessageSettings{
		MinutesBeforeRemove: optNilInt32(model.MinutesBeforeRemove),
		Message:             optNilString(model.Message),
	}
}

func expandRollingDrainMode(model rollingDrainModeModel) nmeapi.RollingDrainModeConfiguration {
	windows := make([]nmeapi.RollingDrainModeWindow, len(model.Windows))
	for i, w := range model.Windows {
		windows[i] = nmeapi.RollingDrainModeWindow{
			Name:      w.Name.ValueString(),
			StartTime: w.StartTime.ValueString(),
			Percent:   int32(w.Percent.ValueInt64()),
		}
		if !w.LoadBalancing.IsNull() && !w.LoadBalancing.IsUnknown() {
			windows[i].LoadBalancing = nmeapi.NewOptNilHostLoadBalancingEnum(nmeapi.HostLoadBalancingEnum(w.LoadBalancing.ValueString()))
		}
		if !w.ScaleInAggressiveness.IsNull() && !w.ScaleInAggressiveness.IsUnknown() {
			windows[i].ScaleInAggressiveness = nmeapi.NewOptNilHostProcessingAggressivenessEnum(nmeapi.HostProcessingAggressivenessEnum(w.ScaleInAggressiveness.ValueString()))
		}
	}
	return nmeapi.RollingDrainModeConfiguration{
		IsEnabled: model.IsEnabled.ValueBool(),
		Windows:   windows,
	}
}

func expandPreStageHostsConfig(ctx context.Context, model preStageHostsConfigModel, diags *diag.Diagnostics) nmeapi.PreStageHostsConfiguration {
	result := nmeapi.PreStageHostsConfiguration{
		Enable: model.Enable.ValueBool(),
	}
	if configModel, ok := expandObject[preStageHostsConfigItemModel](ctx, model.Config, diags); ok {
		result.Config = nmeapi.NewOptNilPreStageHostsConfigurationItem(expandPreStageHostsConfigItem(ctx, configModel, diags))
	}
	result.IsMultipleConfigsMode = optNilBool(model.IsMultipleConfigsMode)
	if !model.Configs.IsNull() && !model.Configs.IsUnknown() {
		configModels := expandList[preStageHostsConfigItemModel](ctx, model.Configs, diags)
		configs := make([]nmeapi.PreStageHostsConfigurationItem, len(configModels))
		for i, c := range configModels {
			configs[i] = expandPreStageHostsConfigItem(ctx, c, diags)
		}
		result.Configs = nmeapi.NewOptNilPreStageHostsConfigurationItemArray(configs)
	}
	if !model.IntelligentPrestageMode.IsNull() && !model.IntelligentPrestageMode.IsUnknown() {
		result.IntelligentPrestageMode = nmeapi.NewOptNilIntelligentPreStageMode(nmeapi.IntelligentPreStageMode(model.IntelligentPrestageMode.ValueString()))
	}
	return result
}

func expandPreStageHostsConfigItem(ctx context.Context, model preStageHostsConfigItemModel, diags *diag.Diagnostics) nmeapi.PreStageHostsConfigurationItem {
	return nmeapi.PreStageHostsConfigurationItem{
		Days:                      dayOfWeekListFromTerraformAutoScale(ctx, model.Days, diags),
		StartWork:                 expandTimeInterval(model.StartWork),
		HostsToBeReadyMeasureType: nmeapi.HostsMeasureTypeEnum(model.HostsToBeReadyMeasureType.ValueString()),
		HostsToBeReady:            int32(model.HostsToBeReady.ValueInt64()),
		PreStageDiskType:          model.PreStageDiskType.ValueBool(),
		PreStageUnassigned:        model.PreStageUnassigned.ValueBool(),
		PreStageUnassignedHosts:   model.PreStageUnassignedHosts.ValueBool(),
	}
}

func expandTimeInterval(model timeIntervalModel) nmeapi.TimeInterval {
	return nmeapi.TimeInterval{
		Hour:     int32(model.Hour.ValueInt64()),
		Duration: int32(model.Duration.ValueInt64()),
		Minutes:  optNilInt32(model.Minutes),
	}
}

func expandAutoHealConfig(ctx context.Context, model autoHealConfigModel, diags *diag.Diagnostics) nmeapi.AutoHealConfiguration {
	result := nmeapi.AutoHealConfiguration{
		Enable: model.Enable.ValueBool(),
	}
	if !model.Configs.IsNull() && !model.Configs.IsUnknown() {
		configModels := expandList[autoHealConfigItemModel](ctx, model.Configs, diags)
		configs := make([]nmeapi.AutoHealConfigurationItem, len(configModels))
		for i, c := range configModels {
			configs[i] = expandAutoHealConfigItem(ctx, c, diags)
		}
		result.Configs = nmeapi.NewOptNilAutoHealConfigurationItemArray(configs)
	}
	return result
}

func expandAutoHealConfigItem(ctx context.Context, model autoHealConfigItemModel, diags *diag.Diagnostics) nmeapi.AutoHealConfigurationItem {
	item := nmeapi.AutoHealConfigurationItem{
		WvdStatuses:     sessionHostStatusListFromTerraformAutoScale(ctx, model.WvdStatuses, diags),
		SessionCriteria: nmeapi.AutoHealSessionCriteriaEnum(model.SessionCriteria.ValueString()),
		WaitMinutes:     int32(model.WaitMinutes.ValueInt64()),
	}
	item.StaleHeartbeatMinutes = optNilInt32(model.StaleHeartbeatMinutes)
	item.WaitMinutesBeforeFirstAction = optNilInt32(model.WaitMinutesBeforeFirstAction)
	if !model.Actions.IsNull() && !model.Actions.IsUnknown() {
		actionModels := expandList[autoHealActionModel](ctx, model.Actions, diags)
		actions := make([]nmeapi.AutoHealAction, len(actionModels))
		for i, a := range actionModels {
			actions[i] = nmeapi.AutoHealAction{
				Type:             nmeapi.AutoHealActionType(a.Type.ValueString()),
				ScriptedActionId: optNilInt32(a.ScriptedActionID),
			}
		}
		item.Actions = nmeapi.NewOptNilAutoHealActionArray(actions)
	}
	return item
}

func expandWorkingHours(ctx context.Context, model workingHoursModel, diags *diag.Diagnostics) nmeapi.WorkingHours {
	return nmeapi.WorkingHours{
		Days:         dayOfWeekListFromTerraformAutoScale(ctx, model.Days, diags),
		TimeInterval: expandTimeInterval(model.TimeInterval),
	}
}

func expandOsDiskPreStage(model osDiskPreStageModel) nmeapi.OsDiskPreStage {
	result := nmeapi.OsDiskPreStage{
		Mode: nmeapi.OsDiskPreStageMode(model.Mode.ValueString()),
	}
	if !model.Target.IsNull() && !model.Target.IsUnknown() {
		result.Target = nmeapi.AutoScaleTargetHosts(model.Target.ValueString())
	}
	return result
}

func expandUserDrivenPreStageHosts(ctx context.Context, model userDrivenPreStageHostsConfigModel, diags *diag.Diagnostics) nmeapi.UserDrivenPreStageHostsConfiguration {
	configs := make([]nmeapi.UserDrivenPreStageHostsConfigurationItem, len(model.Configs))
	for i, c := range model.Configs {
		configs[i] = nmeapi.UserDrivenPreStageHostsConfigurationItem{
			Days:            dayOfWeekListFromTerraformAutoScale(ctx, c.Days, diags),
			StartWork:       c.StartWork.ValueString(),
			DurationMinutes: int32(c.DurationMinutes.ValueInt64()),
		}
	}
	return nmeapi.UserDrivenPreStageHostsConfiguration{
		Enable:               model.Enable.ValueBool(),
		Configs:              configs,
		PreStageIfUnassigned: model.PreStageIfUnassigned.ValueBool(),
	}
}

func expandPowerTiming(model powerTimingModel) nmeapi.PowerTimingConfiguration {
	return nmeapi.PowerTimingConfiguration{
		PowerOnTiming:  nmeapi.WorkingHoursScalingBehaviorEnum(model.PowerOnTiming.ValueString()),
		PowerOffTiming: nmeapi.WorkingHoursScalingBehaviorEnum(model.PowerOffTiming.ValueString()),
		TargetHosts:    nmeapi.AutoScaleTargetHosts(model.TargetHosts.ValueString()),
	}
}

func dayOfWeekListFromTerraformAutoScale(ctx context.Context, value types.List, diags *diag.Diagnostics) []nmeapi.DayOfWeek {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}

	var result []int64
	diags.Append(value.ElementsAs(ctx, &result, false)...)
	values := make([]nmeapi.DayOfWeek, len(result))
	for i, v := range result {
		values[i] = nmeapi.DayOfWeek(v)
	}
	return values
}

func sessionHostStatusListFromTerraformAutoScale(ctx context.Context, value types.List, diags *diag.Diagnostics) []nmeapi.SessionHostStatus {
	statuses := stringSlice(ctx, value, diags)
	result := make([]nmeapi.SessionHostStatus, len(statuses))
	for i, status := range statuses {
		result[i] = nmeapi.SessionHostStatus(status)
	}
	return result
}

func autoScaleAdObjectListFromTerraform(ctx context.Context, value types.List, diags *diag.Diagnostics) []nmeapi.AutoScaleAdObject {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}

	var models []autoScaleAdObjectModel
	diags.Append(value.ElementsAs(ctx, &models, false)...)
	if diags.HasError() {
		return nil
	}

	objects := make([]nmeapi.AutoScaleAdObject, len(models))
	for i, model := range models {
		objects[i] = nmeapi.AutoScaleAdObject{
			ObjectId:   model.ObjectID.ValueString(),
			ObjectType: nmeapi.HostPoolAdObjectType(model.ObjectType.ValueString()),
		}
	}

	return objects
}

func autoScaleAdObjectListValue(ctx context.Context, objects []nmeapi.AutoScaleAdObject, diags *diag.Diagnostics) types.List {
	if objects == nil {
		objects = []nmeapi.AutoScaleAdObject{}
	}

	models := make([]autoScaleAdObjectModel, len(objects))
	for i, object := range objects {
		models[i] = autoScaleAdObjectModel{
			ObjectID:   types.StringValue(object.ObjectId),
			ObjectType: types.StringValue(string(object.ObjectType)),
		}
	}

	value, listDiags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: autoScaleAdObjectAttrTypes()}, models)
	diags.Append(listDiags...)
	return value
}

// --- Flatten functions (API → Terraform) ---

func flattenAutoScaleProfile(ctx context.Context, profile nmeapi.AutoScaleProfile, diags *diag.Diagnostics) autoScaleProfileModel {
	model := autoScaleProfileModel{
		ID:           types.StringValue(strconv.FormatInt(int64(profile.ID), 10)),
		Mode:         types.StringValue(string(profile.Mode)),
		Name:         types.StringValue(profile.Name),
		Description:  stringFromOptNil(profile.Description),
		Default:      types.ObjectNull(autoScaleDefaultConfigAttrTypes()),
		UserDriven:   types.ObjectNull(autoScaleUserDrivenConfigAttrTypes()),
		WorkingHours: types.ObjectNull(autoScaleWorkingHoursConfigAttrTypes()),
	}
	if cfg, ok := profile.Default.Get(); ok {
		flattened := flattenAutoScaleDefaultConfig(ctx, cfg, diags)
		model.Default = flattenObject(ctx, autoScaleDefaultConfigAttrTypes(), &flattened, diags)
	}
	if cfg, ok := profile.UserDriven.Get(); ok {
		flattened := flattenAutoScaleUserDrivenConfig(ctx, cfg, diags)
		model.UserDriven = flattenObject(ctx, autoScaleUserDrivenConfigAttrTypes(), &flattened, diags)
	}
	if cfg, ok := profile.WorkingHours.Get(); ok {
		flattened := flattenAutoScaleWorkingHoursConfig(ctx, cfg, diags)
		model.WorkingHours = flattenObject(ctx, autoScaleWorkingHoursConfigAttrTypes(), &flattened, diags)
	}
	return model
}

func flattenAutoScaleDefaultConfig(ctx context.Context, cfg nmeapi.AutoScaleDefaultConfiguration, diags *diag.Diagnostics) autoScaleDefaultConfigModel {
	return autoScaleDefaultConfigModel{
		AutoScaleMethod:  autoScaleMethodFromOptNil(cfg.AutoScaleMethod),
		AvdProperties:    flattenSharedAvdProperties(cfg.AvdProperties),
		Size:             flattenHostPoolSize(cfg.Size),
		Triggers:         flattenTriggers(ctx, cfg.Triggers, diags),
		ScaleInPolicy:    flattenScaleInPolicy(ctx, cfg.ScaleInPolicy, diags),
		RollingDrainMode: flattenRollingDrainMode(cfg.RollingDrainMode),
		PreStage:         flattenPreStageHostsConfig(ctx, cfg.PreStage, diags),
		AutoHeal:         flattenAutoHealConfig(ctx, cfg.AutoHeal, diags),
	}
}

func flattenAutoScaleUserDrivenConfig(ctx context.Context, cfg nmeapi.AutoScaleUserDrivenConfiguration, diags *diag.Diagnostics) autoScaleUserDrivenConfigModel {
	model := autoScaleUserDrivenConfigModel{
		AvdProperties:  flattenPersistentAvdProperties(cfg.AvdProperties),
		Triggers:       flattenTriggers(ctx, cfg.Triggers, diags),
		AutoHeal:       flattenAutoHealConfig(ctx, cfg.AutoHeal, diags),
		WorkingHours:   types.ObjectNull(workingHoursAttrTypes()),
		OsDiskPreStage: flattenOsDiskPreStage(cfg.OsDiskPreStage),
		PreStageHosts:  types.ObjectNull(userDrivenPreStageHostsAttrTypes()),
	}
	if wh, ok := cfg.WorkingHours.Get(); ok {
		flattened := flattenWorkingHours(ctx, wh, diags)
		model.WorkingHours = flattenObject(ctx, workingHoursAttrTypes(), &flattened, diags)
	}
	if cfg.PreStageHosts.Enable || cfg.PreStageHosts.PreStageIfUnassigned || len(cfg.PreStageHosts.Configs) > 0 {
		flattened := flattenUserDrivenPreStageHosts(ctx, cfg.PreStageHosts, diags)
		model.PreStageHosts = flattenObject(ctx, userDrivenPreStageHostsAttrTypes(), &flattened, diags)
	}
	return model
}

func flattenAutoScaleWorkingHoursConfig(ctx context.Context, cfg nmeapi.AutoScaleWorkingHoursConfiguration, diags *diag.Diagnostics) autoScaleWorkingHoursConfigModel {
	return autoScaleWorkingHoursConfigModel{
		AvdProperties:  flattenPersistentAvdProperties(cfg.AvdProperties),
		Triggers:       flattenTriggers(ctx, cfg.Triggers, diags),
		ScaleInPolicy:  flattenWorkingHoursScaleInPolicy(cfg.ScaleInPolicy),
		AutoHeal:       flattenAutoHealConfig(ctx, cfg.AutoHeal, diags),
		WorkingHours:   flattenWorkingHours(ctx, cfg.WorkingHours, diags),
		OsDiskPreStage: flattenOsDiskPreStage(cfg.OsDiskPreStage),
		PowerTiming:    flattenPowerTiming(cfg.PowerTiming),
	}
}

func flattenSharedAvdProperties(props nmeapi.SharedAvdProperties) sharedAvdPropertiesModel {
	return sharedAvdPropertiesModel{
		StartVmOnConnect:   types.BoolValue(props.StartVmOnConnect),
		MaxSessionsPerHost: types.Int64Value(int64(props.MaxSessionsPerHost)),
		LoadBalancing:      types.StringValue(string(props.LoadBalancing)),
	}
}

func flattenPersistentAvdProperties(props nmeapi.PersistentAvdProperties) persistentAvdPropertiesModel {
	return persistentAvdPropertiesModel{
		StartVmOnConnect: types.BoolValue(props.StartVmOnConnect),
	}
}

func flattenHostPoolSize(size nmeapi.HostPoolSize) hostPoolSizeModel {
	return hostPoolSizeModel{
		ActiveHostType:      types.StringValue(string(size.ActiveHostType)),
		HostPoolCapacity:    types.Int64Value(int64(size.HostPoolCapacity)),
		MinActiveHostsCount: types.Int64Value(int64(size.MinActiveHostsCount)),
		BurstCapacity:       types.Int64Value(int64(size.BurstCapacity)),
	}
}

func flattenTriggers(ctx context.Context, triggers []nmeapi.DynamicPoolTriggerInfo, diags *diag.Diagnostics) []dynamicPoolTriggerModel {
	if triggers == nil {
		return nil
	}
	models := make([]dynamicPoolTriggerModel, len(triggers))
	for i, t := range triggers {
		models[i] = flattenTrigger(ctx, t, diags)
	}
	return models
}

func flattenTrigger(ctx context.Context, trigger nmeapi.DynamicPoolTriggerInfo, diags *diag.Diagnostics) dynamicPoolTriggerModel {
	model := dynamicPoolTriggerModel{
		TriggerType:        types.StringValue(string(trigger.TriggerType)),
		AverageSessions:    types.ObjectNull(activeSessionsConfigAttrTypes()),
		AvailableSessions:  types.ObjectNull(availableUserSessionsConfigAttrTypes()),
		CPU:                types.ObjectNull(hostUsageConfigAttrTypes()),
		RAM:                types.ObjectNull(hostUsageConfigAttrTypes()),
		UserDriven:         types.ObjectNull(userDrivenTriggerConfigAttrTypes()),
		PersonalAutoGrow:   types.ObjectNull(personalAutoGrowConfigAttrTypes()),
		PersonalAutoShrink: types.ObjectNull(personalAutoShrinkConfigAttrTypes()),
	}
	if averageSessions, ok := trigger.AverageSessions.Get(); ok {
		model.AverageSessions = flattenObject(ctx, activeSessionsConfigAttrTypes(), &activeSessionsConfigModel{
			ScaleOut: flattenHostChange(averageSessions.ScaleOut),
			ScaleIn:  flattenHostChange(averageSessions.ScaleIn),
		}, diags)
	}
	if availableSessions, ok := trigger.AvailableSessions.Get(); ok {
		model.AvailableSessions = flattenObject(ctx, availableUserSessionsConfigAttrTypes(), &availableUserSessionsConfigModel{
			MinAvailableUserSessions:    types.Int64Value(int64(availableSessions.MinAvailableUserSessions)),
			MaxAvailableUserSessions:    types.Int64Value(int64(availableSessions.MaxAvailableUserSessions)),
			AvailableSessionRestriction: types.StringValue(string(availableSessions.AvailableSessionRestriction)),
			OutsideWorkHoursSessions:    int64FromOptNilInt32(availableSessions.OutsideWorkHoursSessions),
			EndWorkHours:                stringFromOptNil(availableSessions.EndWorkHours),
		}, diags)
	}
	if cpu, ok := trigger.CPU.Get(); ok {
		model.CPU = flattenObject(ctx, hostUsageConfigAttrTypes(), &hostUsageConfigModel{
			ScaleOut: flattenHostUsage(cpu.ScaleOut),
			ScaleIn:  flattenHostUsage(cpu.ScaleIn),
		}, diags)
	}
	if ram, ok := trigger.RAM.Get(); ok {
		model.RAM = flattenObject(ctx, hostUsageConfigAttrTypes(), &hostUsageConfigModel{
			ScaleOut: flattenHostUsage(ram.ScaleOut),
			ScaleIn:  flattenHostUsage(ram.ScaleIn),
		}, diags)
	}
	if userDriven, ok := trigger.UserDriven.Get(); ok {
		model.UserDriven = flattenObject(ctx, userDrivenTriggerConfigAttrTypes(), &userDrivenTriggerConfigModel{
			StopDelayMinutes:     types.Int64Value(int64(userDriven.StopDelayMinutes)),
			MinAvailableSessions: types.Int64Value(int64(userDriven.MinAvailableSessions)),
			BypassDrainMode:      types.BoolValue(userDriven.BypassDrainMode),
		}, diags)
	}
	if personalAutoGrow, ok := trigger.PersonalAutoGrow.Get(); ok {
		model.PersonalAutoGrow = flattenObject(ctx, personalAutoGrowConfigAttrTypes(), &personalAutoGrowConfigModel{
			Unit:                types.Int64Value(int64(personalAutoGrow.Unit)),
			UnassignedThreshold: types.Int64Value(int64(personalAutoGrow.UnassignedThreshold)),
		}, diags)
	}
	if personalAutoShrink, ok := trigger.PersonalAutoShrink.Get(); ok {
		shrinkModel := personalAutoShrinkConfigModel{
			SessionType:                      types.StringValue(string(personalAutoShrink.SessionType)),
			Action:                           types.StringValue(string(personalAutoShrink.Action)),
			HostIdleDaysThreshold:            types.Int64Value(int64(personalAutoShrink.HostIdleDaysThreshold)),
			DeletionDelay:                    types.Int64Value(int64(personalAutoShrink.DeletionDelay)),
			ExcludedObjects:                  types.ListNull(types.ObjectType{AttrTypes: autoScaleAdObjectAttrTypes()}),
			IsNotificationsEnabled:           boolFromOptNil(personalAutoShrink.IsNotificationsEnabled),
			ExcludeUnassigned:                boolFromOptNil(personalAutoShrink.ExcludeUnassigned),
			NotificationMailbox:              stringFromOptNil(personalAutoShrink.NotificationMailbox),
			AdminNotificationEmails:          stringListValue(ctx, stringArrayFromOptNil(personalAutoShrink.AdminNotificationEmails), diags),
			NotificationSubjectTemplate:      stringFromOptNil(personalAutoShrink.NotificationSubjectTemplate),
			NotificationTemplate:             stringFromOptNil(personalAutoShrink.NotificationTemplate),
			NotificationFrequency:            int64FromOptNilInt32(personalAutoShrink.NotificationFrequency),
			AdminNotificationTemplate:        stringFromOptNil(personalAutoShrink.AdminNotificationTemplate),
			AdminNotificationSubjectTemplate: stringFromOptNil(personalAutoShrink.AdminNotificationSubjectTemplate),
		}
		if ExcludedObjects, ok := personalAutoShrink.ExludedObjects.Get(); ok {
			shrinkModel.ExcludedObjects = autoScaleAdObjectListValue(ctx, ExcludedObjects, diags)
		}

		model.PersonalAutoShrink = flattenObject(ctx, personalAutoShrinkConfigAttrTypes(), &shrinkModel, diags)
	}
	return model
}

func flattenHostChange(hc nmeapi.HostChange) hostChangeModel {
	return hostChangeModel{
		HostChangeCount: types.Int64Value(int64(hc.HostChangeCount)),
		Value:           types.Float64Value(float64(hc.Value)),
	}
}

func flattenHostUsage(hu nmeapi.HostUsage) hostUsageModel {
	return hostUsageModel{
		HostChangeCount:           types.Int64Value(int64(hu.HostChangeCount)),
		Value:                     types.Float64Value(float64(hu.Value)),
		AverageTimeRangeInMinutes: types.Int64Value(int64(hu.AverageTimeRangeInMinutes)),
	}
}

func flattenScaleInPolicy(ctx context.Context, policy nmeapi.ScaleInPolicy, diags *diag.Diagnostics) scaleInPolicyModel {
	return scaleInPolicyModel{
		Restriction:    flattenScaleInTimeRestriction(ctx, policy.Restriction, diags),
		Aggressiveness: types.StringValue(string(policy.Aggressiveness)),
		Messaging:      flattenWarningMessage(policy.Messaging),
	}
}

func flattenWorkingHoursScaleInPolicy(policy nmeapi.WorkingHoursScaleInPolicy) workingHoursScaleInModel {
	return workingHoursScaleInModel{
		Aggressiveness: types.StringValue(string(policy.Aggressiveness)),
		Messaging:      flattenWarningMessage(policy.Messaging),
	}
}

func flattenScaleInTimeRestriction(ctx context.Context, cfg nmeapi.ScaleInTimeRestrictionConfiguration, diags *diag.Diagnostics) scaleInTimeRestrictionModel {
	model := scaleInTimeRestrictionModel{
		Enable:         types.BoolValue(cfg.Enable),
		TimeRange:      types.ObjectNull(timeRangeAttrTypes()),
		PutToDrainMode: types.BoolValue(cfg.PutToDrainMode),
	}
	if timeRange, ok := cfg.TimeRange.Get(); ok {
		model.TimeRange = flattenObject(ctx, timeRangeAttrTypes(), &timeRangeModel{
			StartHour:    types.Int64Value(int64(timeRange.StartHour)),
			StartMinutes: types.Int64Value(int64(timeRange.StartMinutes)),
			EndHour:      types.Int64Value(int64(timeRange.EndHour)),
			EndMinutes:   types.Int64Value(int64(timeRange.EndMinutes)),
		}, diags)
	}
	return model
}

func flattenWarningMessage(msg nmeapi.WarningMessageSettings) warningMessageModel {
	return warningMessageModel{
		MinutesBeforeRemove: int64FromOptNilInt32(msg.MinutesBeforeRemove),
		Message:             stringFromOptNil(msg.Message),
	}
}

func flattenRollingDrainMode(cfg nmeapi.RollingDrainModeConfiguration) rollingDrainModeModel {
	windows := make([]rollingDrainModeWindowModel, len(cfg.Windows))
	for i, w := range cfg.Windows {
		windows[i] = rollingDrainModeWindowModel{
			Name:                  types.StringValue(w.Name),
			StartTime:             types.StringValue(w.StartTime),
			Percent:               types.Int64Value(int64(w.Percent)),
			LoadBalancing:         types.StringNull(),
			ScaleInAggressiveness: types.StringNull(),
		}
		if loadBalancing, ok := w.LoadBalancing.Get(); ok {
			windows[i].LoadBalancing = types.StringValue(string(loadBalancing))
		}
		if scaleInAggressiveness, ok := w.ScaleInAggressiveness.Get(); ok {
			windows[i].ScaleInAggressiveness = types.StringValue(string(scaleInAggressiveness))
		}
	}
	return rollingDrainModeModel{
		IsEnabled: types.BoolValue(cfg.IsEnabled),
		Windows:   windows,
	}
}

func flattenPreStageHostsConfig(ctx context.Context, cfg nmeapi.PreStageHostsConfiguration, diags *diag.Diagnostics) preStageHostsConfigModel {
	model := preStageHostsConfigModel{
		Enable:                  types.BoolValue(cfg.Enable),
		Config:                  types.ObjectNull(preStageHostsConfigItemAttrTypes()),
		IsMultipleConfigsMode:   types.BoolNull(),
		Configs:                 types.ListNull(types.ObjectType{AttrTypes: preStageHostsConfigItemAttrTypes()}),
		IntelligentPrestageMode: types.StringNull(),
	}
	if config, ok := cfg.Config.Get(); ok {
		item := flattenPreStageHostsConfigItem(ctx, config, diags)
		model.Config = flattenObject(ctx, preStageHostsConfigItemAttrTypes(), &item, diags)
	}
	model.IsMultipleConfigsMode = boolFromOptNil(cfg.IsMultipleConfigsMode)
	if configs, ok := cfg.Configs.Get(); ok {
		flattenedConfigs := make([]preStageHostsConfigItemModel, len(configs))
		for i, c := range configs {
			flattenedConfigs[i] = flattenPreStageHostsConfigItem(ctx, c, diags)
		}
		value, listDiags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: preStageHostsConfigItemAttrTypes()}, flattenedConfigs)
		diags.Append(listDiags...)
		model.Configs = value
	}
	if intelligentPrestageMode, ok := cfg.IntelligentPrestageMode.Get(); ok {
		model.IntelligentPrestageMode = types.StringValue(string(intelligentPrestageMode))
	}
	return model
}

func flattenPreStageHostsConfigItem(ctx context.Context, item nmeapi.PreStageHostsConfigurationItem, diags *diag.Diagnostics) preStageHostsConfigItemModel {
	return preStageHostsConfigItemModel{
		Days:                      dayOfWeekListValueAutoScale(ctx, item.Days, diags),
		StartWork:                 flattenTimeInterval(item.StartWork),
		HostsToBeReadyMeasureType: types.StringValue(string(item.HostsToBeReadyMeasureType)),
		HostsToBeReady:            types.Int64Value(int64(item.HostsToBeReady)),
		PreStageDiskType:          types.BoolValue(item.PreStageDiskType),
		PreStageUnassigned:        types.BoolValue(item.PreStageUnassigned),
		PreStageUnassignedHosts:   types.BoolValue(item.PreStageUnassignedHosts),
	}
}

func flattenTimeInterval(ti nmeapi.TimeInterval) timeIntervalModel {
	model := timeIntervalModel{
		Hour:     types.Int64Value(int64(ti.Hour)),
		Duration: types.Int64Value(int64(ti.Duration)),
		Minutes:  int64FromOptNilInt32(ti.Minutes),
	}
	return model
}

func flattenAutoHealConfig(ctx context.Context, cfg nmeapi.AutoHealConfiguration, diags *diag.Diagnostics) autoHealConfigModel {
	model := autoHealConfigModel{
		Enable:  types.BoolValue(cfg.Enable),
		Configs: types.ListNull(types.ObjectType{AttrTypes: autoHealConfigItemAttrTypes()}),
	}
	if configs, ok := cfg.Configs.Get(); ok {
		flattenedConfigs := make([]autoHealConfigItemModel, len(configs))
		for i, c := range configs {
			flattenedConfigs[i] = flattenAutoHealConfigItem(ctx, c, diags)
		}
		value, listDiags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: autoHealConfigItemAttrTypes()}, flattenedConfigs)
		diags.Append(listDiags...)
		model.Configs = value
	}
	return model
}

func flattenAutoHealConfigItem(ctx context.Context, item nmeapi.AutoHealConfigurationItem, diags *diag.Diagnostics) autoHealConfigItemModel {
	model := autoHealConfigItemModel{
		WvdStatuses:                  stringListValue(ctx, sessionHostStatusesToStringsAutoScale(item.WvdStatuses), diags),
		SessionCriteria:              types.StringValue(string(item.SessionCriteria)),
		StaleHeartbeatMinutes:        int64FromOptNilInt32(item.StaleHeartbeatMinutes),
		WaitMinutesBeforeFirstAction: int64FromOptNilInt32(item.WaitMinutesBeforeFirstAction),
		WaitMinutes:                  types.Int64Value(int64(item.WaitMinutes)),
		Actions:                      types.ListNull(types.ObjectType{AttrTypes: autoHealActionAttrTypes()}),
	}
	if actions, ok := item.Actions.Get(); ok {
		flattenedActions := make([]autoHealActionModel, len(actions))
		for i, a := range actions {
			scriptedActionID := int64FromOptNilInt32(a.ScriptedActionId)
			if scriptedActionID.IsUnknown() {
				scriptedActionID = types.Int64Null()
			}

			flattenedActions[i] = autoHealActionModel{
				Type:             types.StringValue(string(a.Type)),
				ScriptedActionID: scriptedActionID,
			}
		}
		value, listDiags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: autoHealActionAttrTypes()}, flattenedActions)
		diags.Append(listDiags...)
		model.Actions = value
	}
	return model
}

func flattenWorkingHours(ctx context.Context, wh nmeapi.WorkingHours, diags *diag.Diagnostics) workingHoursModel {
	return workingHoursModel{
		Days:         dayOfWeekListValueAutoScale(ctx, wh.Days, diags),
		TimeInterval: flattenTimeInterval(wh.TimeInterval),
	}
}

func flattenOsDiskPreStage(cfg nmeapi.OsDiskPreStage) osDiskPreStageModel {
	model := osDiskPreStageModel{
		Mode:   types.StringValue(string(cfg.Mode)),
		Target: types.StringNull(),
	}
	if cfg.Target != "" {
		model.Target = types.StringValue(string(cfg.Target))
	}
	return model
}

func flattenUserDrivenPreStageHosts(ctx context.Context, cfg nmeapi.UserDrivenPreStageHostsConfiguration, diags *diag.Diagnostics) userDrivenPreStageHostsConfigModel {
	configs := make([]userDrivenPreStageHostsConfigItemModel, len(cfg.Configs))
	for i, c := range cfg.Configs {
		configs[i] = userDrivenPreStageHostsConfigItemModel{
			Days:            dayOfWeekListValueAutoScale(ctx, c.Days, diags),
			StartWork:       types.StringValue(c.StartWork),
			DurationMinutes: types.Int64Value(int64(c.DurationMinutes)),
		}
	}
	return userDrivenPreStageHostsConfigModel{
		Enable:               types.BoolValue(cfg.Enable),
		Configs:              configs,
		PreStageIfUnassigned: types.BoolValue(cfg.PreStageIfUnassigned),
	}
}

func flattenPowerTiming(cfg nmeapi.PowerTimingConfiguration) powerTimingModel {
	return powerTimingModel{
		PowerOnTiming:  types.StringValue(string(cfg.PowerOnTiming)),
		PowerOffTiming: types.StringValue(string(cfg.PowerOffTiming)),
		TargetHosts:    types.StringValue(string(cfg.TargetHosts)),
	}
}

// --- Helper functions ---
func dayOfWeekListValueAutoScale(ctx context.Context, values []nmeapi.DayOfWeek, diags *diag.Diagnostics) types.List {
	if values == nil {
		values = []nmeapi.DayOfWeek{}
	}
	int64s := make([]int64, len(values))
	for i, v := range values {
		int64s[i] = int64(v)
	}
	value, listDiags := types.ListValueFrom(ctx, types.Int64Type, int64s)
	diags.Append(listDiags...)
	return value
}

func sessionHostStatusesToStringsAutoScale(values []nmeapi.SessionHostStatus) []string {
	if values == nil {
		return nil
	}
	result := make([]string, len(values))
	for i, v := range values {
		result[i] = string(v)
	}
	return result
}

func autoScaleDefaultConfigAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"auto_scale_method":  types.StringType,
		"avd_properties":     types.ObjectType{AttrTypes: sharedAvdPropertiesAttrTypes()},
		"size":               types.ObjectType{AttrTypes: hostPoolSizeAttrTypes()},
		"triggers":           types.ListType{ElemType: types.ObjectType{AttrTypes: dynamicPoolTriggerAttrTypes()}},
		"scale_in_policy":    types.ObjectType{AttrTypes: scaleInPolicyAttrTypes()},
		"rolling_drain_mode": types.ObjectType{AttrTypes: rollingDrainModeAttrTypes()},
		"pre_stage":          types.ObjectType{AttrTypes: preStageHostsConfigAttrTypes()},
		"auto_heal":          types.ObjectType{AttrTypes: autoHealConfigAttrTypes()},
	}
}

func autoScaleUserDrivenConfigAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"avd_properties":    types.ObjectType{AttrTypes: persistentAvdPropertiesAttrTypes()},
		"triggers":          types.ListType{ElemType: types.ObjectType{AttrTypes: dynamicPoolTriggerAttrTypes()}},
		"auto_heal":         types.ObjectType{AttrTypes: autoHealConfigAttrTypes()},
		"working_hours":     types.ObjectType{AttrTypes: workingHoursAttrTypes()},
		"os_disk_pre_stage": types.ObjectType{AttrTypes: osDiskPreStageAttrTypes()},
		"pre_stage_hosts":   types.ObjectType{AttrTypes: userDrivenPreStageHostsAttrTypes()},
	}
}

func autoScaleWorkingHoursConfigAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"avd_properties":    types.ObjectType{AttrTypes: persistentAvdPropertiesAttrTypes()},
		"triggers":          types.ListType{ElemType: types.ObjectType{AttrTypes: dynamicPoolTriggerAttrTypes()}},
		"scale_in_policy":   types.ObjectType{AttrTypes: workingHoursScaleInAttrTypes()},
		"auto_heal":         types.ObjectType{AttrTypes: autoHealConfigAttrTypes()},
		"working_hours":     types.ObjectType{AttrTypes: workingHoursAttrTypes()},
		"os_disk_pre_stage": types.ObjectType{AttrTypes: osDiskPreStageAttrTypes()},
		"power_timing":      types.ObjectType{AttrTypes: powerTimingAttrTypes()},
	}
}

func sharedAvdPropertiesAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"start_vm_on_connect":   types.BoolType,
		"max_sessions_per_host": types.Int64Type,
		"load_balancing":        types.StringType,
	}
}

func persistentAvdPropertiesAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"start_vm_on_connect": types.BoolType,
	}
}

func hostPoolSizeAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"active_host_type":       types.StringType,
		"host_pool_capacity":     types.Int64Type,
		"min_active_hosts_count": types.Int64Type,
		"burst_capacity":         types.Int64Type,
	}
}

func dynamicPoolTriggerAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"trigger_type":         types.StringType,
		"average_sessions":     types.ObjectType{AttrTypes: activeSessionsConfigAttrTypes()},
		"available_sessions":   types.ObjectType{AttrTypes: availableUserSessionsConfigAttrTypes()},
		"cpu":                  types.ObjectType{AttrTypes: hostUsageConfigAttrTypes()},
		"ram":                  types.ObjectType{AttrTypes: hostUsageConfigAttrTypes()},
		"user_driven":          types.ObjectType{AttrTypes: userDrivenTriggerConfigAttrTypes()},
		"personal_auto_grow":   types.ObjectType{AttrTypes: personalAutoGrowConfigAttrTypes()},
		"personal_auto_shrink": types.ObjectType{AttrTypes: personalAutoShrinkConfigAttrTypes()},
	}
}

func personalAutoGrowConfigAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"unit":                 types.Int64Type,
		"unassigned_threshold": types.Int64Type,
	}
}

func autoScaleAdObjectAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"object_id":   types.StringType,
		"object_type": types.StringType,
	}
}

func personalAutoShrinkConfigAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"session_type":                        types.StringType,
		"action":                              types.StringType,
		"host_idle_days_threshold":            types.Int64Type,
		"deletion_delay":                      types.Int64Type,
		"excluded_objects":                    types.ListType{ElemType: types.ObjectType{AttrTypes: autoScaleAdObjectAttrTypes()}},
		"is_notifications_enabled":            types.BoolType,
		"exclude_unassigned":                  types.BoolType,
		"notification_mailbox":                types.StringType,
		"admin_notification_emails":           types.ListType{ElemType: types.StringType},
		"notification_subject_template":       types.StringType,
		"notification_template":               types.StringType,
		"notification_frequency":              types.Int64Type,
		"admin_notification_template":         types.StringType,
		"admin_notification_subject_template": types.StringType,
	}
}

func scaleInPolicyAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"restriction":    types.ObjectType{AttrTypes: scaleInTimeRestrictionAttrTypes()},
		"aggressiveness": types.StringType,
		"messaging":      types.ObjectType{AttrTypes: warningMessageAttrTypes()},
	}
}

func scaleInTimeRestrictionAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"enable":            types.BoolType,
		"time_range":        types.ObjectType{AttrTypes: timeRangeAttrTypes()},
		"put_to_drain_mode": types.BoolType,
	}
}

func warningMessageAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"minutes_before_remove": types.Int64Type,
		"message":               types.StringType,
	}
}

func workingHoursScaleInAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"aggressiveness": types.StringType,
		"messaging":      types.ObjectType{AttrTypes: warningMessageAttrTypes()},
	}
}

func rollingDrainModeAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"is_enabled": types.BoolType,
		"windows":    types.ListType{ElemType: types.ObjectType{AttrTypes: rollingDrainModeWindowAttrTypes()}},
	}
}

func rollingDrainModeWindowAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"name":                    types.StringType,
		"start_time":              types.StringType,
		"percent":                 types.Int64Type,
		"load_balancing":          types.StringType,
		"scale_in_aggressiveness": types.StringType,
	}
}

func preStageHostsConfigAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"enable":                    types.BoolType,
		"config":                    types.ObjectType{AttrTypes: preStageHostsConfigItemAttrTypes()},
		"is_multiple_configs_mode":  types.BoolType,
		"configs":                   types.ListType{ElemType: types.ObjectType{AttrTypes: preStageHostsConfigItemAttrTypes()}},
		"intelligent_prestage_mode": types.StringType,
	}
}

func autoHealConfigAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"enable":  types.BoolType,
		"configs": types.ListType{ElemType: types.ObjectType{AttrTypes: autoHealConfigItemAttrTypes()}},
	}
}

func osDiskPreStageAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"mode":   types.StringType,
		"target": types.StringType,
	}
}

func powerTimingAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"power_on_timing":  types.StringType,
		"power_off_timing": types.StringType,
		"target_hosts":     types.StringType,
	}
}

func preStageHostsConfigItemAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"days":                           types.ListType{ElemType: types.Int64Type},
		"start_work":                     types.ObjectType{AttrTypes: timeIntervalAttrTypes()},
		"hosts_to_be_ready_measure_type": types.StringType,
		"hosts_to_be_ready":              types.Int64Type,
		"pre_stage_disk_type":            types.BoolType,
		"pre_stage_unassigned":           types.BoolType,
		"pre_stage_unassigned_hosts":     types.BoolType,
	}
}

func timeIntervalAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"hour":     types.Int64Type,
		"minutes":  types.Int64Type,
		"duration": types.Int64Type,
	}
}

func hostChangeAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"host_change_count": types.Int64Type,
		"value":             types.Float64Type,
	}
}

func activeSessionsConfigAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"scale_out": types.ObjectType{AttrTypes: hostChangeAttrTypes()},
		"scale_in":  types.ObjectType{AttrTypes: hostChangeAttrTypes()},
	}
}

func availableUserSessionsConfigAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"min_available_user_sessions":   types.Int64Type,
		"max_available_user_sessions":   types.Int64Type,
		"available_session_restriction": types.StringType,
		"outside_work_hours_sessions":   types.Int64Type,
		"end_work_hours":                types.StringType,
	}
}

func hostUsageAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"host_change_count":             types.Int64Type,
		"value":                         types.Float64Type,
		"average_time_range_in_minutes": types.Int64Type,
	}
}

func hostUsageConfigAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"scale_out": types.ObjectType{AttrTypes: hostUsageAttrTypes()},
		"scale_in":  types.ObjectType{AttrTypes: hostUsageAttrTypes()},
	}
}

func userDrivenTriggerConfigAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"stop_delay_minutes":     types.Int64Type,
		"min_available_sessions": types.Int64Type,
		"bypass_drain_mode":      types.BoolType,
	}
}

func timeRangeAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"start_hour":    types.Int64Type,
		"start_minutes": types.Int64Type,
		"end_hour":      types.Int64Type,
		"end_minutes":   types.Int64Type,
	}
}

func workingHoursAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"days":          types.ListType{ElemType: types.Int64Type},
		"time_interval": types.ObjectType{AttrTypes: timeIntervalAttrTypes()},
	}
}

func userDrivenPreStageHostsConfigItemAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"days":             types.ListType{ElemType: types.Int64Type},
		"start_work":       types.StringType,
		"duration_minutes": types.Int64Type,
	}
}

func userDrivenPreStageHostsAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"enable":                  types.BoolType,
		"configs":                 types.ListType{ElemType: types.ObjectType{AttrTypes: userDrivenPreStageHostsConfigItemAttrTypes()}},
		"pre_stage_if_unassigned": types.BoolType,
	}
}

func autoHealConfigItemAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"wvd_statuses":                     types.ListType{ElemType: types.StringType},
		"session_criteria":                 types.StringType,
		"stale_heartbeat_minutes":          types.Int64Type,
		"wait_minutes_before_first_action": types.Int64Type,
		"wait_minutes":                     types.Int64Type,
		"actions":                          types.ListType{ElemType: types.ObjectType{AttrTypes: autoHealActionAttrTypes()}},
	}
}

func autoHealActionAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"type":               types.StringType,
		"scripted_action_id": types.Int64Type,
	}
}
