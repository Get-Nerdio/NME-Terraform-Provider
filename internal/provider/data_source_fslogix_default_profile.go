package provider

import (
	"context"
	"errors"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	nmeapi "github.com/nerdio/terraform-provider-nme/internal/client/api"
)

var _ datasource.DataSource = (*fsLogixDefaultProfileDataSource)(nil)
var _ datasource.DataSourceWithConfigure = (*fsLogixDefaultProfileDataSource)(nil)

type fsLogixDefaultProfileDataSource struct {
	client *nmeapi.Client
}

func NewFSLogixDefaultProfileDataSource() datasource.DataSource {
	return &fsLogixDefaultProfileDataSource{}
}

func (d *fsLogixDefaultProfileDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_fslogix_default_profile"
}

func (d *fsLogixDefaultProfileDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Reads the default NME FSLogix profile selection.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Singleton FSLogix default profile data source ID. This value is always `default`.",
			},
			"profile_id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "NME FSLogix profile ID currently set as the default profile.",
			},
		},
	}
}

func (d *fsLogixDefaultProfileDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

func (d *fsLogixDefaultProfileDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	profile, err := getGeneratedDefaultFSLogixProfile(ctx, d.client)
	if errors.Is(err, errNMEObjectNotFound) || isGeneratedNotFoundError(err) {
		resp.Diagnostics.AddError("Default FSLogix profile not found", "No FSLogix profile is currently marked as default.")
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Unable to read default FSLogix profile", generatedClientErrorDetail(err))
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, flattenFSLogixDefaultProfile(*profile))...)
}
