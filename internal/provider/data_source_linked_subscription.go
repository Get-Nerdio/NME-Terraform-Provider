package provider

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	nmeapi "github.com/nerdio/terraform-provider-nme/internal/client/api"
)

var _ datasource.DataSource = (*linkedSubscriptionDataSource)(nil)
var _ datasource.DataSourceWithConfigure = (*linkedSubscriptionDataSource)(nil)

type linkedSubscriptionDataSource struct {
	client *nmeapi.Client
}

type linkedSubscriptionDataSourceModel struct {
	ID                    types.String `tfsdk:"id"`
	SubscriptionID        types.String `tfsdk:"subscription_id"`
	TenantID              types.String `tfsdk:"tenant_id"`
	AzureType             types.String `tfsdk:"azure_type"`
	AppID                 types.String `tfsdk:"app_id"`
	AppsIDs               types.List   `tfsdk:"apps_ids"`
	AVDEnabled            types.Bool   `tfsdk:"avd_enabled"`
	CostManagementEnabled types.Bool   `tfsdk:"cost_management_enabled"`
}

func NewLinkedSubscriptionDataSource() datasource.DataSource {
	return &linkedSubscriptionDataSource{}
}

func (d *linkedSubscriptionDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_linked_subscription"
}

func (d *linkedSubscriptionDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Reads an NME linked Azure subscription.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Azure subscription ID.",
			},
			"subscription_id": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Azure subscription ID to look up.",
			},
			"tenant_id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Microsoft Entra tenant ID linked to the subscription.",
			},
			"azure_type": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Azure environment type for the linked subscription.",
			},
			"app_id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Application ID associated with the linked subscription.",
			},
			"apps_ids": schema.ListAttribute{
				Computed:            true,
				ElementType:         types.StringType,
				MarkdownDescription: "Application IDs associated with the linked subscription.",
			},
			"avd_enabled": schema.BoolAttribute{
				Computed:            true,
				MarkdownDescription: "Whether Azure Virtual Desktop features are enabled for this linked subscription.",
			},
			"cost_management_enabled": schema.BoolAttribute{
				Computed:            true,
				MarkdownDescription: "Whether cost management is enabled for this linked subscription.",
			},
		},
	}
}

func (d *linkedSubscriptionDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

func (d *linkedSubscriptionDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config linkedSubscriptionDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if d.client == nil {
		resp.Diagnostics.AddError("Unconfigured NME Client", "The provider client was not configured before reading the subscription data source.")
		return
	}

	subscription, err := getGeneratedLinkedSubscriptionByID(ctx, d.client, config.SubscriptionID.ValueString())
	if errors.Is(err, errNMEObjectNotFound) || isGeneratedNotFoundError(err) {
		resp.Diagnostics.AddError("Subscription not found", "No linked subscription matched the configured subscription_id.")
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Unable to read subscription", generatedClientErrorDetail(err))
		return
	}

	state := flattenSubscription(ctx, *subscription, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func flattenSubscription(ctx context.Context, subscription nmeapi.LinkedSubscription, diags *diag.Diagnostics) linkedSubscriptionDataSourceModel {
	appsIDs, listDiags := types.ListValueFrom(ctx, types.StringType, subscription.AppsIds)
	diags.Append(listDiags...)
	if diags.HasError() {
		appsIDs = types.ListNull(types.StringType)
	}

	state := linkedSubscriptionDataSourceModel{
		ID:                    types.StringValue(strings.TrimSpace(subscription.SubscriptionId)),
		SubscriptionID:        types.StringValue(strings.TrimSpace(subscription.SubscriptionId)),
		TenantID:              types.StringValue(subscription.TenantId),
		AppsIDs:               appsIDs,
		AVDEnabled:            types.BoolValue(subscription.AvdEnabled),
		CostManagementEnabled: types.BoolValue(subscription.CostManagementEnabled),
	}

	if value, ok := subscription.AzureType.Get(); ok {
		state.AzureType = types.StringValue(string(value))
	} else {
		state.AzureType = types.StringNull()
	}

	if value, ok := subscription.AppId.Get(); ok {
		state.AppID = types.StringValue(value)
	} else {
		state.AppID = types.StringNull()
	}

	return state
}
