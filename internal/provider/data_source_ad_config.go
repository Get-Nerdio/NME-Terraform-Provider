package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/types"
	nmeapi "github.com/nerdio/terraform-provider-nme/internal/client/api"
)

var _ datasource.DataSource = (*adConfigDataSource)(nil)
var _ datasource.DataSourceWithConfigure = (*adConfigDataSource)(nil)

type adConfigDataSource struct {
	client *nmeapi.Client
}

type adConfigDataSourceModel struct {
	ID               types.Int64  `tfsdk:"id"`
	FriendlyName     types.String `tfsdk:"friendly_name"`
	IsDefault        types.Bool   `tfsdk:"is_default"`
	AdIdentityType   types.String `tfsdk:"ad_identity_type"`
	Domain           types.String `tfsdk:"domain"`
	Username         types.String `tfsdk:"username"`
	OrganizationUnit types.String `tfsdk:"organization_unit"`
	EnrollWithIntune types.Bool   `tfsdk:"enroll_with_intune"`
}

func NewADConfigDataSource() datasource.DataSource {
	return &adConfigDataSource{}
}

func (d *adConfigDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_ad_config"
}

func (d *adConfigDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Looks up a single Active Directory configuration by ID and/or friendly name.",
		Attributes: map[string]schema.Attribute{
			"id": schema.Int64Attribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "AD configuration ID. Specify `id` and/or `friendly_name` to look up the configuration.",
			},
			"friendly_name": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "AD configuration friendly name. Specify `friendly_name` and/or `id` to look up the configuration.",
			},
			"is_default": schema.BoolAttribute{
				Computed:            true,
				MarkdownDescription: "Whether this is the default AD configuration.",
			},
			"ad_identity_type": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Active Directory identity type. One of: `AD`, `AzureAD`, `AzureADDS`.",
			},
			"domain": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Active Directory domain.",
			},
			"username": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Service account username.",
			},
			"organization_unit": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Active Directory organizational unit.",
			},
			"enroll_with_intune": schema.BoolAttribute{
				Computed:            true,
				MarkdownDescription: "Whether to enroll with Intune.",
			},
		},
	}
}

func (d *adConfigDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

func (d *adConfigDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config adConfigDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if d.client == nil {
		resp.Diagnostics.AddError("Unconfigured NME Client", "The provider client was not configured before reading the AD config data source.")
		return
	}

	hasID := !config.ID.IsNull() && !config.ID.IsUnknown()
	hasName := configuredDataSourceString(config.FriendlyName)

	if !hasID && !hasName {
		resp.Diagnostics.AddAttributeError(
			path.Root("id"),
			"Missing AD config lookup criteria",
			"Specify at least one of `id` or `friendly_name`.",
		)
		return
	}

	configs, err := d.client.NmeAdConfigsGet(ctx)
	if err != nil {
		resp.Diagnostics.AddError("Unable to list AD configurations", generatedClientErrorDetail(err))
		return
	}

	var matched []nmeapi.AdConfiguration
	for _, c := range configs {
		if hasID && int64(c.ID) != config.ID.ValueInt64() {
			continue
		}
		friendlyName, ok := c.FriendlyName.Get()
		if hasName && (!ok || friendlyName != config.FriendlyName.ValueString()) {
			continue
		}
		matched = append(matched, c)
	}

	if len(matched) == 0 {
		resp.Diagnostics.AddError("AD configuration not found", "No AD configuration matched the specified criteria.")
		return
	}
	if len(matched) > 1 {
		resp.Diagnostics.AddError("Multiple AD configurations found", "More than one AD configuration matched the specified criteria. Provide additional filters to narrow the result.")
		return
	}

	result := matched[0]
	state := adConfigDataSourceModel{
		ID:             types.Int64Value(int64(result.ID)),
		IsDefault:      types.BoolValue(result.IsDefault),
		AdIdentityType: types.StringValue(string(result.AdIdentityType)),
	}

	if value, ok := result.FriendlyName.Get(); ok {
		state.FriendlyName = types.StringValue(value)
	} else {
		state.FriendlyName = types.StringNull()
	}

	if value, ok := result.Domain.Get(); ok {
		state.Domain = types.StringValue(value)
	} else {
		state.Domain = types.StringNull()
	}

	if value, ok := result.Username.Get(); ok {
		state.Username = types.StringValue(value)
	} else {
		state.Username = types.StringNull()
	}

	if value, ok := result.OrganizationUnit.Get(); ok {
		state.OrganizationUnit = types.StringValue(value)
	} else {
		state.OrganizationUnit = types.StringNull()
	}

	if value, ok := result.EnrollWithIntune.Get(); ok {
		state.EnrollWithIntune = types.BoolValue(value)
	} else {
		state.EnrollWithIntune = types.BoolNull()
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}
