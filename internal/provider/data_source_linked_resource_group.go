package provider

import (
	"context"
	"errors"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	nmeapi "github.com/nerdio/terraform-provider-nme/internal/client/api"
)

var _ datasource.DataSource = (*linkedResourceGroupDataSource)(nil)
var _ datasource.DataSourceWithConfigure = (*linkedResourceGroupDataSource)(nil)

type linkedResourceGroupDataSource struct {
	client *nmeapi.Client
}

func NewLinkedResourceGroupDataSource() datasource.DataSource {
	return &linkedResourceGroupDataSource{}
}

func (d *linkedResourceGroupDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_linked_resource_group"
}

func (d *linkedResourceGroupDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Reads an NME linked Azure resource group.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Azure resource group ID in the form `/subscriptions/{subscription_id}/resourceGroups/{name}`.",
			},
			"db_id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "NME database ID for the linked resource group.",
			},
			"subscription_id": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Azure subscription ID that contains the linked resource group. This can be set from `data.nme_linked_subscription.example.id`.",
			},
			"name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Azure resource group name.",
			},
			"is_default": schema.BoolAttribute{
				Computed:            true,
				MarkdownDescription: "Whether this linked resource group is the default resource group.",
			},
		},
	}
}

func (d *linkedResourceGroupDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

func (d *linkedResourceGroupDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config linkedResourceGroupModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if d.client == nil {
		resp.Diagnostics.AddError("Unconfigured NME Client", "The provider client was not configured before reading the linked resource group data source.")
		return
	}

	resourceGroup, err := getGeneratedLinkedResourceGroupByCompositeID(ctx, d.client, config.SubscriptionID.ValueString(), config.Name.ValueString())
	if errors.Is(err, errNMEObjectNotFound) || isGeneratedNotFoundError(err) {
		resp.Diagnostics.AddError("Linked resource group not found", "No linked resource group matched the configured subscription_id and name.")
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Unable to read linked resource group", generatedClientErrorDetail(err))
		return
	}

	state := flattenLinkedResourceGroup(*resourceGroup)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}
