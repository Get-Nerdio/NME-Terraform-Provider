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

var _ datasource.DataSource = (*scriptedActionGroupDataSource)(nil)
var _ datasource.DataSourceWithConfigure = (*scriptedActionGroupDataSource)(nil)

type scriptedActionGroupDataSource struct {
	client *nmeapi.Client
}

func NewScriptedActionGroupDataSource() datasource.DataSource {
	return &scriptedActionGroupDataSource{}
}

func (d *scriptedActionGroupDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_scripted_action_group"
}

func (d *scriptedActionGroupDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Reads an NME scripted action group.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "NME scripted action group ID. Specify either `id` or `name` to look up the scripted action group.",
			},
			"name": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Scripted action group name. Specify either `name` or `id` to look up the scripted action group.",
			},
			"description": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Scripted action group description.",
			},
			"tags": schema.ListAttribute{
				Computed:            true,
				ElementType:         types.StringType,
				MarkdownDescription: "Scripted action group tags.",
			},
			"scripted_actions": schema.ListNestedAttribute{
				Computed:            true,
				MarkdownDescription: "Scripted actions included in this group.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"id": schema.Int64Attribute{
							Computed:            true,
							MarkdownDescription: "NME scripted action group item ID.",
						},
						"scripted_action_id": schema.Int64Attribute{
							Computed:            true,
							MarkdownDescription: "ID of the scripted action included in the group.",
						},
						"default_params": schema.MapNestedAttribute{
							Computed:            true,
							MarkdownDescription: "Default parameter values keyed by parameter name.",
							NestedObject: schema.NestedAttributeObject{
								Attributes: scriptedActionParamValueDataSourceSchema(),
							},
						},
					},
				},
			},
		},
	}
}

func scriptedActionParamValueDataSourceSchema() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"value": schema.StringAttribute{
			Computed:            true,
			MarkdownDescription: "Default scalar parameter value.",
		},
		"array": schema.ListAttribute{
			Computed:            true,
			ElementType:         types.StringType,
			MarkdownDescription: "Default array parameter value.",
		},
	}
}

func (d *scriptedActionGroupDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

func (d *scriptedActionGroupDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var id types.String
	var name types.String
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("id"), &id)...)
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("name"), &name)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if d.client == nil {
		resp.Diagnostics.AddError("Unconfigured NME Client", "The provider client was not configured before reading the scripted action group data source.")
		return
	}

	hasID := configuredDataSourceString(id)
	hasName := configuredDataSourceString(name)
	if hasID == hasName {
		resp.Diagnostics.AddError("Invalid scripted action group lookup", "Specify exactly one of id or name.")
		return
	}

	var group *nmeapi.ScriptedActionsGroup
	var err error
	if hasID {
		idValue, parseErr := parseGeneratedInt32ID(id, "scripted action group")
		if parseErr != nil {
			resp.Diagnostics.AddAttributeError(path.Root("id"), "Invalid scripted action group ID", parseErr.Error())
			return
		}
		group, err = getGeneratedScriptedActionsGroupByID(ctx, d.client, idValue)
	} else {
		group, err = getGeneratedScriptedActionsGroupByName(ctx, d.client, strings.TrimSpace(name.ValueString()))
	}

	if errors.Is(err, errNMEObjectNotFound) || isGeneratedNotFoundError(err) {
		resp.Diagnostics.AddError("Scripted action group not found", "No scripted action group matched the configured lookup value.")
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Unable to read scripted action group", generatedClientErrorDetail(err))
		return
	}

	state := flattenScriptedActionsGroup(ctx, *group, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}
