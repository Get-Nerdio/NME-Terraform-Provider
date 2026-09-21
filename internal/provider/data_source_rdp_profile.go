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

var _ datasource.DataSource = (*rdpProfileDataSource)(nil)
var _ datasource.DataSourceWithConfigure = (*rdpProfileDataSource)(nil)

type rdpProfileDataSource struct {
	client *nmeapi.Client
}

type rdpProfileDataSourceModel struct {
	ID        types.String `tfsdk:"id"`
	Name      types.String `tfsdk:"name"`
	Settings  types.String `tfsdk:"settings"`
	IsDefault types.Bool   `tfsdk:"is_default"`
}

func NewRDPProfileDataSource() datasource.DataSource {
	return &rdpProfileDataSource{}
}

func (d *rdpProfileDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_rdp_profile"
}

func (d *rdpProfileDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Reads an NME hostpool RDP profile.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "NME hostpool RDP profile ID. Specify either `id` or `name` to look up the profile.",
			},
			"name": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Hostpool RDP profile name. Specify either `name` or `id` to look up the profile.",
			},
			"settings": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Raw RDP settings string for the profile.",
			},
			"is_default": schema.BoolAttribute{
				Computed:            true,
				MarkdownDescription: "Whether this RDP profile is the default profile.",
			},
		},
	}
}

func (d *rdpProfileDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

func (d *rdpProfileDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var id types.String
	var name types.String
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("id"), &id)...)
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("name"), &name)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if d.client == nil {
		resp.Diagnostics.AddError("Unconfigured NME Client", "The provider client was not configured before reading the hostpool RDP profile data source.")
		return
	}

	hasID := configuredDataSourceString(id)
	hasName := configuredDataSourceString(name)
	if hasID == hasName {
		resp.Diagnostics.AddError("Invalid hostpool RDP profile lookup", "Specify exactly one of id or name.")
		return
	}

	var profile *nmeapi.HostPoolRdpProfile
	var err error
	if hasID {
		idValue, parseErr := parseGeneratedInt32ID(id, "hostpool RDP profile")
		if parseErr != nil {
			resp.Diagnostics.AddAttributeError(path.Root("id"), "Invalid hostpool RDP profile ID", parseErr.Error())
			return
		}
		profile, err = getGeneratedHostPoolRdpProfileByID(ctx, d.client, idValue)
	} else {
		profile, err = getGeneratedHostPoolRdpProfileByName(ctx, d.client, strings.TrimSpace(name.ValueString()))
	}

	if errors.Is(err, errNMEObjectNotFound) || isGeneratedNotFoundError(err) {
		resp.Diagnostics.AddError("Hostpool RDP profile not found", "No hostpool RDP profile matched the configured lookup value.")
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Unable to read hostpool RDP profile", generatedClientErrorDetail(err))
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, flattenRDPProfileDataSource(*profile))...)
}

func flattenRDPProfileDataSource(profile nmeapi.HostPoolRdpProfile) *rdpProfileDataSourceModel {
	return &rdpProfileDataSourceModel{
		ID:        types.StringValue(formatGeneratedInt32ID(profile.ID)),
		Name:      types.StringValue(strings.TrimSpace(profile.Name)),
		Settings:  types.StringValue(profile.Settings),
		IsDefault: types.BoolValue(profile.IsDefault),
	}
}
