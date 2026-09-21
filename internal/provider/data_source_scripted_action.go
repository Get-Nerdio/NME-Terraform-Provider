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

var _ datasource.DataSource = (*scriptedActionDataSource)(nil)
var _ datasource.DataSourceWithConfigure = (*scriptedActionDataSource)(nil)

type scriptedActionDataSource struct {
	client *nmeapi.Client
}

func NewScriptedActionDataSource() datasource.DataSource {
	return &scriptedActionDataSource{}
}

func (d *scriptedActionDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_scripted_action"
}

func (d *scriptedActionDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Reads an NME scripted action.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "NME scripted action ID. Specify either `id` or `name` to look up the scripted action.",
			},
			"name": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Scripted action name. Specify either `name` or `id` to look up the scripted action.",
			},
			"description": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Scripted action description.",
			},
			"script": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Script content to run.",
			},
			"execution_mode": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Script execution mode.",
			},
			"execution_environment": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Script execution environment.",
			},
			"execution_timeout": schema.Int64Attribute{
				Computed:            true,
				MarkdownDescription: "Script execution timeout.",
			},
			"tags": schema.ListAttribute{
				Computed:            true,
				ElementType:         types.StringType,
				MarkdownDescription: "Scripted action tags.",
			},
		},
	}
}

func (d *scriptedActionDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

func (d *scriptedActionDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var id types.String
	var name types.String
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("id"), &id)...)
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("name"), &name)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if d.client == nil {
		resp.Diagnostics.AddError("Unconfigured NME Client", "The provider client was not configured before reading the scripted action data source.")
		return
	}

	hasID := configuredDataSourceString(id)
	hasName := configuredDataSourceString(name)
	if hasID == hasName {
		resp.Diagnostics.AddError("Invalid scripted action lookup", "Specify exactly one of id or name.")
		return
	}

	var action *nmeapi.ScriptedAction
	var err error
	if hasID {
		idValue, parseErr := parseGeneratedInt32ID(id, "scripted action")
		if parseErr != nil {
			resp.Diagnostics.AddAttributeError(path.Root("id"), "Invalid scripted action ID", parseErr.Error())
			return
		}
		action, err = getGeneratedScriptedActionByID(ctx, d.client, idValue)
	} else {
		action, err = getGeneratedScriptedActionByName(ctx, d.client, strings.TrimSpace(name.ValueString()))
	}

	if errors.Is(err, errNMEObjectNotFound) || isGeneratedNotFoundError(err) {
		resp.Diagnostics.AddError("Scripted action not found", "No scripted action matched the configured lookup value.")
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Unable to read scripted action", generatedClientErrorDetail(err))
		return
	}

	state := flattenScriptedAction(ctx, *action, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}
