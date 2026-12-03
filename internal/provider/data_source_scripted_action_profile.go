package provider

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/types"
	nmeapi "github.com/nerdio/terraform-provider-nme/internal/client/api"
)

var _ datasource.DataSource = (*scriptedActionProfileDataSource)(nil)
var _ datasource.DataSourceWithConfigure = (*scriptedActionProfileDataSource)(nil)

type scriptedActionProfileDataSource struct {
	client *nmeapi.Client
}

func NewScriptedActionProfileDataSource() datasource.DataSource {
	return &scriptedActionProfileDataSource{}
}

func (d *scriptedActionProfileDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_scripted_action_profile"
}

func (d *scriptedActionProfileDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Reads an NME hostpool scripted action profile.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "NME hostpool scripted action profile ID. Specify either `id` or `name` to look up the profile.",
			},
			"name": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Hostpool scripted action profile name. Specify either `name` or `id` to look up the profile.",
			},
			"description": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Hostpool scripted action profile description.",
			},
			"configurations": scriptedActionProfileConfigurationsDataSourceSchema(),
		},
	}
}

func scriptedActionProfileConfigurationsDataSourceSchema() schema.SingleNestedAttribute {
	return schema.SingleNestedAttribute{
		Computed:            true,
		MarkdownDescription: "Scripted action profile trigger configurations.",
		Attributes: map[string]schema.Attribute{
			"on_vm_create":   scriptedActionProfileConfigurationDataSourceSchema("Scripted actions after host VM creation or re-imaging."),
			"on_host_create": scriptedActionProfileConfigurationDataSourceSchema("Scripted actions after AVD host creation or re-imaging."),
			"on_start":       scriptedActionProfileConfigurationDataSourceSchema("Scripted actions after host start."),
			"on_stop":        scriptedActionProfileConfigurationDataSourceSchema("Scripted actions before host stop."),
			"on_remove":      scriptedActionProfileConfigurationDataSourceSchema("Scripted actions before host removal or re-imaging."),
		},
	}
}

func scriptedActionProfileConfigurationDataSourceSchema(description string) schema.SingleNestedAttribute {
	return schema.SingleNestedAttribute{
		Computed:            true,
		MarkdownDescription: description,
		Attributes: map[string]schema.Attribute{
			"id": schema.Int64Attribute{
				Computed:            true,
				MarkdownDescription: "NME hostpool scripted action profile configuration ID.",
			},
			"enabled": schema.BoolAttribute{
				Computed:            true,
				MarkdownDescription: "Whether scripted actions are enabled for this trigger.",
			},
			"on_failure": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Failure policy for this trigger.",
			},
			"active_directory_id": schema.Int64Attribute{
				Computed:            true,
				MarkdownDescription: "NME Active Directory configuration ID for this trigger.",
			},
			"scripted_actions": schema.ListNestedAttribute{
				Computed:            true,
				MarkdownDescription: "Scripted actions or scripted action groups assigned to this trigger.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"type": schema.StringAttribute{
							Computed:            true,
							MarkdownDescription: "Referenced scripted action option type.",
						},
						"id": schema.Int64Attribute{
							Computed:            true,
							MarkdownDescription: "ID of the existing scripted action or scripted action group assigned to this trigger.",
						},
						"params": schema.MapNestedAttribute{
							Computed:            true,
							MarkdownDescription: "Parameter values keyed by parameter name for an assigned scripted action.",
							NestedObject: schema.NestedAttributeObject{
								Attributes: scriptedActionParamValueDataSourceSchema(),
							},
						},
						"group_params": schema.MapAttribute{
							Computed:            true,
							ElementType:         scriptedActionProfileGroupParamsElemType(),
							MarkdownDescription: "Parameter values keyed by scripted action group item and parameter name for an assigned scripted action group.",
						},
					},
				},
			},
		},
	}
}

func (d *scriptedActionProfileDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

func (d *scriptedActionProfileDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var id types.String
	var name types.String
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("id"), &id)...)
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("name"), &name)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if d.client == nil {
		resp.Diagnostics.AddError("Unconfigured NME Client", "The provider client was not configured before reading the hostpool scripted action profile data source.")
		return
	}

	hasID := configuredDataSourceString(id)
	hasName := configuredDataSourceString(name)
	if hasID == hasName {
		resp.Diagnostics.AddError("Invalid hostpool scripted action profile lookup", "Specify exactly one of id or name.")
		return
	}

	var profile *nmeapi.HostPoolScriptedActionProfile
	var err error
	if hasID {
		idValue, parseErr := parseGeneratedInt32ID(id, "hostpool scripted action profile")
		if parseErr != nil {
			resp.Diagnostics.AddAttributeError(path.Root("id"), "Invalid hostpool scripted action profile ID", parseErr.Error())
			return
		}
		profile, err = getGeneratedHostPoolScriptedActionProfileByID(ctx, d.client, idValue)
	} else {
		profile, err = getGeneratedHostPoolScriptedActionProfileByName(ctx, d.client, strings.TrimSpace(name.ValueString()))
	}

	if errors.Is(err, errNMEObjectNotFound) || isGeneratedNotFoundError(err) {
		resp.Diagnostics.AddError("Hostpool scripted action profile not found", "No hostpool scripted action profile matched the configured lookup value.")
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Unable to read hostpool scripted action profile", generatedClientErrorDetail(err))
		return
	}

	state := flattenScriptedActionProfile(ctx, *profile, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}
