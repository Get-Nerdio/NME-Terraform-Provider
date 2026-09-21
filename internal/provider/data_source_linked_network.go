package provider

import (
	"context"
	"errors"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	nmeapi "github.com/nerdio/terraform-provider-nme/internal/client/api"
)

var _ datasource.DataSource = (*linkedNetworkDataSource)(nil)
var _ datasource.DataSourceWithConfigure = (*linkedNetworkDataSource)(nil)

type linkedNetworkDataSource struct {
	client *nmeapi.Client
}

func NewLinkedNetworkDataSource() datasource.DataSource {
	return &linkedNetworkDataSource{}
}

func (d *linkedNetworkDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_linked_network"
}

func (d *linkedNetworkDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Reads an NME linked Azure virtual network subnet.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Azure subnet ID in the form `/subscriptions/{subscription_id}/resourceGroups/{resource_group}/providers/Microsoft.Network/virtualNetworks/{name}/subnets/{subnet}`.",
			},
			"db_id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "NME database ID for the linked network.",
			},
			"resource_group_id": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Azure resource group ID that contains the virtual network, in the form `/subscriptions/{subscription_id}/resourceGroups/{resource_group}`. This can reference `nme_linked_resource_group.example.id` or `data.nme_linked_resource_group.example.id`.",
			},
			"name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Azure virtual network name.",
			},
			"subnet": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Azure subnet name.",
			},
			"region": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Azure region for the linked virtual network.",
			},
			"is_default": schema.BoolAttribute{
				Computed:            true,
				MarkdownDescription: "Whether this linked network is the default network.",
			},
		},
	}
}

func (d *linkedNetworkDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

func (d *linkedNetworkDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config linkedNetworkModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if d.client == nil {
		resp.Diagnostics.AddError("Unconfigured NME Client", "The provider client was not configured before reading the linked network data source.")
		return
	}
	resourceGroupID := linkedNetworkResourceGroupID(config.ResourceGroupID, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	network, err := getGeneratedLinkedNetworkByCompositeID(
		ctx,
		d.client,
		resourceGroupID.SubscriptionID,
		resourceGroupID.ResourceGroup,
		config.Name.ValueString(),
		config.Subnet.ValueString(),
	)
	if errors.Is(err, errNMEObjectNotFound) || isGeneratedNotFoundError(err) {
		resp.Diagnostics.AddError("Linked network not found", "No linked network matched the configured resource_group_id, name, and subnet.")
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Unable to read linked network", generatedClientErrorDetail(err))
		return
	}

	state := flattenLinkedNetwork(*network)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}
