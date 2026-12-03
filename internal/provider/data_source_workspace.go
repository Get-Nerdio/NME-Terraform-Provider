package provider

import (
	"context"
	"errors"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	nmeapi "github.com/nerdio/terraform-provider-nme/internal/client/api"
)

var _ datasource.DataSource = (*workspaceDataSource)(nil)
var _ datasource.DataSourceWithConfigure = (*workspaceDataSource)(nil)

type workspaceDataSource struct {
	client *nmeapi.Client
}

type workspaceDataSourceModel struct {
	ID              types.String `tfsdk:"id"`
	ResourceGroupID types.String `tfsdk:"resource_group_id"`
	Name            types.String `tfsdk:"name"`
	Location        types.String `tfsdk:"location"`
	FriendlyName    types.String `tfsdk:"friendly_name"`
	Description     types.String `tfsdk:"description"`
}

func NewWorkspaceDataSource() datasource.DataSource {
	return &workspaceDataSource{}
}

func (d *workspaceDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_workspace"
}

func (d *workspaceDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Reads an NME workspace.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Azure workspace ID in the form `/subscriptions/{subscription_id}/resourceGroups/{resource_group}/providers/Microsoft.DesktopVirtualization/workspaces/{name}`.",
			},
			"resource_group_id": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Azure resource group ID that contains the workspace. This can reference `nme_linked_resource_group.example.id` or `data.nme_linked_resource_group.example.id`.",
			},
			"name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Azure Virtual Desktop workspace name.",
			},
			"location": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Azure location for the workspace.",
			},
			"friendly_name": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Friendly display name for the workspace.",
			},
			"description": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Description for the workspace.",
			},
		},
	}
}

func (d *workspaceDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

func (d *workspaceDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config workspaceDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if d.client == nil {
		resp.Diagnostics.AddError("Unconfigured NME Client", "The provider client was not configured before reading the workspace data source.")
		return
	}

	resourceGroupID, err := parseARMResourceGroupID(config.ResourceGroupID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Invalid workspace resource group ID", err.Error())
		return
	}

	workspace, err := getGeneratedWorkspaceByCompositeID(ctx, d.client, resourceGroupID.SubscriptionID, resourceGroupID.ResourceGroup, config.Name.ValueString())
	if errors.Is(err, errNMEObjectNotFound) || isGeneratedNotFoundError(err) {
		resp.Diagnostics.AddError("Workspace not found", "No workspace matched the configured resource_group_id and name.")
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Unable to read workspace", generatedClientErrorDetail(err))
		return
	}

	workspaceState := flattenWorkspace(*workspace)
	state := workspaceDataSourceModel{
		ID:              workspaceState.ID,
		ResourceGroupID: workspaceState.ResourceGroupID,
		Name:            workspaceState.Name,
		Location:        workspaceState.Location,
		FriendlyName:    workspaceState.FriendlyName,
		Description:     workspaceState.Description,
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}
