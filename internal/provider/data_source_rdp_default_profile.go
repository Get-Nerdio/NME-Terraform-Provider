package provider

import (
	"context"
	"errors"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	nmeapi "github.com/nerdio/terraform-provider-nme/internal/client/api"
)

var _ datasource.DataSource = (*rdpDefaultProfileDataSource)(nil)
var _ datasource.DataSourceWithConfigure = (*rdpDefaultProfileDataSource)(nil)

type rdpDefaultProfileDataSource struct {
	client *nmeapi.Client
}

func NewRDPDefaultProfileDataSource() datasource.DataSource {
	return &rdpDefaultProfileDataSource{}
}

func (d *rdpDefaultProfileDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_rdp_default_profile"
}

func (d *rdpDefaultProfileDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Reads the default NME hostpool RDP profile selection.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Singleton RDP default profile data source ID. This value is always `default`.",
			},
			"profile_id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "NME hostpool RDP profile ID currently set as the default profile.",
			},
		},
	}
}

func (d *rdpDefaultProfileDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

func (d *rdpDefaultProfileDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	profile, err := getGeneratedDefaultHostPoolRdpProfile(ctx, d.client)
	if errors.Is(err, errNMEObjectNotFound) || isGeneratedNotFoundError(err) {
		resp.Diagnostics.AddError("Default hostpool RDP profile not found", "No hostpool RDP profile is currently marked as default.")
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Unable to read default hostpool RDP profile", generatedClientErrorDetail(err))
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, flattenRDPDefaultProfile(*profile))...)
}
