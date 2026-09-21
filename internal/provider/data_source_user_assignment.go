package provider

import (
	"context"
	"errors"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/types"
	nmeapi "github.com/nerdio/terraform-provider-nme/internal/client/api"
)

var _ datasource.DataSource = (*userAssignmentDataSource)(nil)
var _ datasource.DataSourceWithConfigure = (*userAssignmentDataSource)(nil)

type userAssignmentDataSource struct {
	client *nmeapi.Client
}

func NewUserAssignmentDataSource() datasource.DataSource {
	return &userAssignmentDataSource{}
}

func (d *userAssignmentDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_user_assignment"
}

func (d *userAssignmentDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Reads NME user, group, or service principal workspace assignments.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Canonical object ID for the assignment.",
			},
			"object_id": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Microsoft Entra object ID for the user, group, or service principal. This can reference `data.azuread_user.example.object_id`, `data.azuread_group.example.object_id`, or `data.azuread_service_principal.example.object_id`.",
			},
			"object_type": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Type of Entra object assigned to workspaces (`User`, `Group`, or `ServicePrincipal`).",
			},
			"role": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Role currently assigned to the object in NME.",
			},
			"avd_workspaces": schema.ListNestedAttribute{
				Computed:            true,
				MarkdownDescription: "List of Azure Virtual Desktop workspaces assigned to the object.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"workspace_id": schema.StringAttribute{
							Computed:            true,
							MarkdownDescription: "Azure workspace ID.",
						},
						"host_pool_ids": schema.ListAttribute{
							ElementType:         types.StringType,
							Computed:            true,
							MarkdownDescription: "Host pool scope returned by NME for the workspace assignment.",
						},
					},
				},
			},
		},
	}
}

func (d *userAssignmentDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

func (d *userAssignmentDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config userAssignmentModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if d.client == nil {
		resp.Diagnostics.AddError("Unconfigured NME Client", "The provider client was not configured before reading the user assignment data source.")
		return
	}

	objectID, ok := parseUserAssignmentObjectID(path.Root("object_id"), config.ObjectID, &resp.Diagnostics)
	if !ok {
		return
	}

	assignment, err := getGeneratedRbacAssignmentByObjectID(ctx, d.client, objectID)
	if errors.Is(err, errNMEObjectNotFound) || isGeneratedNotFoundError(err) {
		resp.Diagnostics.AddError("User assignment not found", "No assignment matched the configured object_id.")
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Unable to read user assignment", generatedClientErrorDetail(err))
		return
	}

	state := flattenUserAssignment(ctx, *assignment, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}
