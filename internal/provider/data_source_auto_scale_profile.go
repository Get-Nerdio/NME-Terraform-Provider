package provider

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/types"
	nmeapi "github.com/nerdio/terraform-provider-nme/internal/client/api"
)

var _ datasource.DataSource = (*autoScaleProfileDataSource)(nil)
var _ datasource.DataSourceWithConfigure = (*autoScaleProfileDataSource)(nil)

type autoScaleProfileDataSource struct {
	client *nmeapi.Client
}

func NewAutoScaleProfileDataSource() datasource.DataSource {
	return &autoScaleProfileDataSource{}
}

func (d *autoScaleProfileDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_auto_scale_profile"
}

func (d *autoScaleProfileDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Reads an NME Auto Scale profile.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Auto Scale profile ID. Specify either `id` or `name` to look up the profile.",
			},
			"mode": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Scaling mode.",
			},
			"name": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Auto Scale profile name. Specify either `name` or `id` to look up the profile.",
			},
			"description": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Auto Scale profile description.",
			},
			"default":       dsAutoScaleDefaultConfigSchema(),
			"user_driven":   dsAutoScaleUserDrivenConfigSchema(),
			"working_hours": dsAutoScaleWorkingHoursConfigSchema(),
		},
	}
}

func dsAutoScaleDefaultConfigSchema() schema.SingleNestedAttribute {
	return schema.SingleNestedAttribute{
		Computed:            true,
		MarkdownDescription: "Configuration for Default scaling mode.",
		Attributes: map[string]schema.Attribute{
			"auto_scale_method":  schema.StringAttribute{Computed: true},
			"avd_properties":     dsSharedAvdPropertiesSchema(),
			"size":               dsHostPoolSizeSchema(),
			"triggers":           dsTriggersSchema(),
			"scale_in_policy":    dsScaleInPolicySchema(),
			"rolling_drain_mode": dsRollingDrainModeSchema(),
			"pre_stage":          dsPreStageHostsConfigSchema(),
			"auto_heal":          dsAutoHealConfigSchema(),
		},
	}
}

func dsAutoScaleUserDrivenConfigSchema() schema.SingleNestedAttribute {
	return schema.SingleNestedAttribute{
		Computed:            true,
		MarkdownDescription: "Configuration for UserDriven scaling mode.",
		Attributes: map[string]schema.Attribute{
			"avd_properties":    dsPersistentAvdPropertiesSchema(),
			"triggers":          dsTriggersSchema(),
			"auto_heal":         dsAutoHealConfigSchema(),
			"working_hours":     dsWorkingHoursSchema(),
			"os_disk_pre_stage": dsOsDiskPreStageSchema(),
			"pre_stage_hosts":   dsUserDrivenPreStageHostsSchema(),
		},
	}
}

func dsAutoScaleWorkingHoursConfigSchema() schema.SingleNestedAttribute {
	return schema.SingleNestedAttribute{
		Computed:            true,
		MarkdownDescription: "Configuration for WorkingHours scaling mode.",
		Attributes: map[string]schema.Attribute{
			"avd_properties":    dsPersistentAvdPropertiesSchema(),
			"triggers":          dsTriggersSchema(),
			"scale_in_policy":   dsWorkingHoursScaleInPolicySchema(),
			"auto_heal":         dsAutoHealConfigSchema(),
			"working_hours":     dsWorkingHoursSchema(),
			"os_disk_pre_stage": dsOsDiskPreStageSchema(),
			"power_timing":      dsPowerTimingSchema(),
		},
	}
}

func dsSharedAvdPropertiesSchema() schema.SingleNestedAttribute {
	return schema.SingleNestedAttribute{
		Computed: true,
		Attributes: map[string]schema.Attribute{
			"start_vm_on_connect":   schema.BoolAttribute{Computed: true},
			"max_sessions_per_host": schema.Int64Attribute{Computed: true},
			"load_balancing":        schema.StringAttribute{Computed: true},
		},
	}
}

func dsPersistentAvdPropertiesSchema() schema.SingleNestedAttribute {
	return schema.SingleNestedAttribute{
		Computed: true,
		Attributes: map[string]schema.Attribute{
			"start_vm_on_connect": schema.BoolAttribute{Computed: true},
		},
	}
}

func dsHostPoolSizeSchema() schema.SingleNestedAttribute {
	return schema.SingleNestedAttribute{
		Computed: true,
		Attributes: map[string]schema.Attribute{
			"active_host_type":       schema.StringAttribute{Computed: true},
			"host_pool_capacity":     schema.Int64Attribute{Computed: true},
			"min_active_hosts_count": schema.Int64Attribute{Computed: true},
			"burst_capacity":         schema.Int64Attribute{Computed: true},
		},
	}
}

func dsTriggersSchema() schema.ListNestedAttribute {
	return schema.ListNestedAttribute{
		Computed: true,
		NestedObject: schema.NestedAttributeObject{
			Attributes: map[string]schema.Attribute{
				"trigger_type": schema.StringAttribute{Computed: true},
				"average_sessions": schema.SingleNestedAttribute{
					Computed: true,
					Attributes: map[string]schema.Attribute{
						"scale_out": dsHostChangeSchema(),
						"scale_in":  dsHostChangeSchema(),
					},
				},
				"available_sessions": schema.SingleNestedAttribute{
					Computed: true,
					Attributes: map[string]schema.Attribute{
						"min_available_user_sessions":   schema.Int64Attribute{Computed: true},
						"max_available_user_sessions":   schema.Int64Attribute{Computed: true},
						"available_session_restriction": schema.StringAttribute{Computed: true},
						"outside_work_hours_sessions":   schema.Int64Attribute{Computed: true},
						"end_work_hours":                schema.StringAttribute{Computed: true},
					},
				},
				"cpu": dsHostUsageConfigSchema(),
				"ram": dsHostUsageConfigSchema(),
				"user_driven": schema.SingleNestedAttribute{
					Computed: true,
					Attributes: map[string]schema.Attribute{
						"stop_delay_minutes":     schema.Int64Attribute{Computed: true},
						"min_available_sessions": schema.Int64Attribute{Computed: true},
						"bypass_drain_mode":      schema.BoolAttribute{Computed: true},
					},
				},
				"personal_auto_grow": schema.SingleNestedAttribute{
					Computed: true,
					Attributes: map[string]schema.Attribute{
						"unit":                 schema.Int64Attribute{Computed: true},
						"unassigned_threshold": schema.Int64Attribute{Computed: true},
					},
				},
				"personal_auto_shrink": dsPersonalAutoShrinkConfigSchema(),
			},
		},
	}
}

func dsPersonalAutoShrinkConfigSchema() schema.SingleNestedAttribute {
	return schema.SingleNestedAttribute{
		Computed: true,
		Attributes: map[string]schema.Attribute{
			"session_type":             schema.StringAttribute{Computed: true},
			"action":                   schema.StringAttribute{Computed: true},
			"host_idle_days_threshold": schema.Int64Attribute{Computed: true},
			"deletion_delay":           schema.Int64Attribute{Computed: true},
			"excluded_objects": schema.ListNestedAttribute{
				Computed: true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"object_id":   schema.StringAttribute{Computed: true},
						"object_type": schema.StringAttribute{Computed: true},
					},
				},
			},
			"is_notifications_enabled":            schema.BoolAttribute{Computed: true},
			"exclude_unassigned":                  schema.BoolAttribute{Computed: true},
			"notification_mailbox":                schema.StringAttribute{Computed: true},
			"admin_notification_emails":           schema.ListAttribute{Computed: true, ElementType: types.StringType},
			"notification_subject_template":       schema.StringAttribute{Computed: true},
			"notification_template":               schema.StringAttribute{Computed: true},
			"notification_frequency":              schema.Int64Attribute{Computed: true},
			"admin_notification_template":         schema.StringAttribute{Computed: true},
			"admin_notification_subject_template": schema.StringAttribute{Computed: true},
		},
	}
}

func dsHostChangeSchema() schema.SingleNestedAttribute {
	return schema.SingleNestedAttribute{
		Computed: true,
		Attributes: map[string]schema.Attribute{
			"host_change_count": schema.Int64Attribute{Computed: true},
			"value":             schema.Float64Attribute{Computed: true},
		},
	}
}

func dsHostUsageConfigSchema() schema.SingleNestedAttribute {
	return schema.SingleNestedAttribute{
		Computed: true,
		Attributes: map[string]schema.Attribute{
			"scale_out": dsHostUsageSchema(),
			"scale_in":  dsHostUsageSchema(),
		},
	}
}

func dsHostUsageSchema() schema.SingleNestedAttribute {
	return schema.SingleNestedAttribute{
		Computed: true,
		Attributes: map[string]schema.Attribute{
			"host_change_count":             schema.Int64Attribute{Computed: true},
			"value":                         schema.Float64Attribute{Computed: true},
			"average_time_range_in_minutes": schema.Int64Attribute{Computed: true},
		},
	}
}

func dsScaleInPolicySchema() schema.SingleNestedAttribute {
	return schema.SingleNestedAttribute{
		Computed: true,
		Attributes: map[string]schema.Attribute{
			"restriction": schema.SingleNestedAttribute{
				Computed: true,
				Attributes: map[string]schema.Attribute{
					"enable": schema.BoolAttribute{Computed: true},
					"time_range": schema.SingleNestedAttribute{
						Computed: true,
						Attributes: map[string]schema.Attribute{
							"start_hour":    schema.Int64Attribute{Computed: true},
							"start_minutes": schema.Int64Attribute{Computed: true},
							"end_hour":      schema.Int64Attribute{Computed: true},
							"end_minutes":   schema.Int64Attribute{Computed: true},
						},
					},
					"put_to_drain_mode": schema.BoolAttribute{Computed: true},
				},
			},
			"aggressiveness": schema.StringAttribute{Computed: true},
			"messaging":      dsWarningMessageSchema(),
		},
	}
}

func dsWorkingHoursScaleInPolicySchema() schema.SingleNestedAttribute {
	return schema.SingleNestedAttribute{
		Computed: true,
		Attributes: map[string]schema.Attribute{
			"aggressiveness": schema.StringAttribute{Computed: true},
			"messaging":      dsWarningMessageSchema(),
		},
	}
}

func dsWarningMessageSchema() schema.SingleNestedAttribute {
	return schema.SingleNestedAttribute{
		Computed: true,
		Attributes: map[string]schema.Attribute{
			"minutes_before_remove": schema.Int64Attribute{Computed: true},
			"message":               schema.StringAttribute{Computed: true},
		},
	}
}

func dsRollingDrainModeSchema() schema.SingleNestedAttribute {
	return schema.SingleNestedAttribute{
		Computed: true,
		Attributes: map[string]schema.Attribute{
			"is_enabled": schema.BoolAttribute{Computed: true},
			"windows": schema.ListNestedAttribute{
				Computed: true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"name":                    schema.StringAttribute{Computed: true},
						"start_time":              schema.StringAttribute{Computed: true},
						"percent":                 schema.Int64Attribute{Computed: true},
						"load_balancing":          schema.StringAttribute{Computed: true},
						"scale_in_aggressiveness": schema.StringAttribute{Computed: true},
					},
				},
			},
		},
	}
}

func dsPreStageHostsConfigSchema() schema.SingleNestedAttribute {
	return schema.SingleNestedAttribute{
		Computed: true,
		Attributes: map[string]schema.Attribute{
			"enable": schema.BoolAttribute{Computed: true},
			"config": schema.SingleNestedAttribute{
				Optional:   true,
				Computed:   true,
				Attributes: dsPreStageHostsConfigItemAttributes(),
			},
			"is_multiple_configs_mode": schema.BoolAttribute{
				Optional: true,
				Computed: true,
			},
			"configs": schema.ListNestedAttribute{
				Optional: true,
				Computed: true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: dsPreStageHostsConfigItemAttributes(),
				},
			},
			"intelligent_prestage_mode": schema.StringAttribute{
				Optional: true,
				Computed: true,
			},
		},
	}
}

func dsPreStageHostsConfigItemAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"days": schema.ListAttribute{
			Computed:    true,
			ElementType: types.Int64Type,
		},
		"start_work":                     dsTimeIntervalSchema(),
		"hosts_to_be_ready_measure_type": schema.StringAttribute{Computed: true},
		"hosts_to_be_ready":              schema.Int64Attribute{Computed: true},
		"pre_stage_disk_type":            schema.BoolAttribute{Computed: true},
		"pre_stage_unassigned":           schema.BoolAttribute{Computed: true},
		"pre_stage_unassigned_hosts":     schema.BoolAttribute{Computed: true},
	}
}

func dsTimeIntervalSchema() schema.SingleNestedAttribute {
	return schema.SingleNestedAttribute{
		Computed: true,
		Attributes: map[string]schema.Attribute{
			"hour":     schema.Int64Attribute{Computed: true},
			"minutes":  schema.Int64Attribute{Computed: true},
			"duration": schema.Int64Attribute{Computed: true},
		},
	}
}

func dsAutoHealConfigSchema() schema.SingleNestedAttribute {
	return schema.SingleNestedAttribute{
		Computed: true,
		Attributes: map[string]schema.Attribute{
			"enable": schema.BoolAttribute{Computed: true},
			"configs": schema.ListNestedAttribute{
				Computed: true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: dsAutoHealConfigItemAttributes(),
				},
			},
		},
	}
}

func dsAutoHealConfigItemAttributes() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"wvd_statuses": schema.ListAttribute{
			Computed:    true,
			ElementType: types.StringType,
		},
		"session_criteria":                 schema.StringAttribute{Computed: true},
		"stale_heartbeat_minutes":          schema.Int64Attribute{Computed: true},
		"wait_minutes_before_first_action": schema.Int64Attribute{Computed: true},
		"wait_minutes":                     schema.Int64Attribute{Computed: true},
		"actions": schema.ListNestedAttribute{
			Computed: true,
			NestedObject: schema.NestedAttributeObject{
				Attributes: map[string]schema.Attribute{
					"type":               schema.StringAttribute{Computed: true},
					"scripted_action_id": schema.Int64Attribute{Computed: true},
				},
			},
		},
	}
}

func dsWorkingHoursSchema() schema.SingleNestedAttribute {
	return schema.SingleNestedAttribute{
		Computed: true,
		Attributes: map[string]schema.Attribute{
			"days": schema.ListAttribute{
				Computed:    true,
				ElementType: types.Int64Type,
			},
			"time_interval": dsTimeIntervalSchema(),
		},
	}
}

func dsOsDiskPreStageSchema() schema.SingleNestedAttribute {
	return schema.SingleNestedAttribute{
		Computed: true,
		Attributes: map[string]schema.Attribute{
			"mode":   schema.StringAttribute{Computed: true},
			"target": schema.StringAttribute{Computed: true},
		},
	}
}

func dsUserDrivenPreStageHostsSchema() schema.SingleNestedAttribute {
	return schema.SingleNestedAttribute{
		Computed: true,
		Attributes: map[string]schema.Attribute{
			"enable": schema.BoolAttribute{Computed: true},
			"configs": schema.ListNestedAttribute{
				Computed: true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"days": schema.ListAttribute{
							Computed:    true,
							ElementType: types.Int64Type,
						},
						"start_work":       schema.StringAttribute{Computed: true},
						"duration_minutes": schema.Int64Attribute{Computed: true},
					},
				},
			},
			"pre_stage_if_unassigned": schema.BoolAttribute{Computed: true},
		},
	}
}

func dsPowerTimingSchema() schema.SingleNestedAttribute {
	return schema.SingleNestedAttribute{
		Computed: true,
		Attributes: map[string]schema.Attribute{
			"power_on_timing":  schema.StringAttribute{Computed: true},
			"power_off_timing": schema.StringAttribute{Computed: true},
			"target_hosts":     schema.StringAttribute{Computed: true},
		},
	}
}

// --- Configure ---

func (d *autoScaleProfileDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	clients, ok := req.ProviderData.(*providerClients)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Data Source Configure Type",
			fmt.Sprintf("Expected *providerClients, got: %T. Please report this issue to the provider developers.", req.ProviderData),
		)
		return
	}

	d.client = clients.generated
}

// --- Read ---

func (d *autoScaleProfileDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var id types.String
	var name types.String
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("id"), &id)...)
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("name"), &name)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if d.client == nil {
		resp.Diagnostics.AddError("Unconfigured NME Client", "The provider client was not configured before reading the Auto Scale profile data source.")
		return
	}

	hasID := configuredDataSourceString(id)
	hasName := configuredDataSourceString(name)
	if hasID == hasName {
		resp.Diagnostics.AddError("Invalid Auto Scale profile lookup", "Specify exactly one of id or name.")
		return
	}

	var profile *nmeapi.AutoScaleProfile
	var err error
	if hasID {
		idValue, parseErr := strconv.ParseInt(strings.TrimSpace(id.ValueString()), 10, 32)
		if parseErr != nil {
			resp.Diagnostics.AddAttributeError(path.Root("id"), "Invalid Auto Scale profile ID", parseErr.Error())
			return
		}
		profile, err = getGeneratedAutoScaleByID(ctx, d.client, int32(idValue))
	} else {
		profile, err = getGeneratedAutoScaleByName(ctx, d.client, strings.TrimSpace(name.ValueString()))
	}

	if errors.Is(err, errNMEObjectNotFound) || isGeneratedNotFoundError(err) {
		resp.Diagnostics.AddError("Auto Scale profile not found", "No Auto Scale profile matched the configured lookup value.")
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Unable to read Auto Scale profile", generatedClientErrorDetail(err))
		return
	}

	state := flattenAutoScaleProfile(ctx, *profile, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}
