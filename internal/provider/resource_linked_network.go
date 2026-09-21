package provider

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	nmeapi "github.com/nerdio/terraform-provider-nme/internal/client/api"
)

var _ resource.Resource = (*linkedNetworkResource)(nil)
var _ resource.ResourceWithConfigure = (*linkedNetworkResource)(nil)
var _ resource.ResourceWithImportState = (*linkedNetworkResource)(nil)

type linkedNetworkResource struct {
	client *nmeapi.Client
}

type linkedNetworkModel struct {
	ID              types.String `tfsdk:"id"`
	DbID            types.String `tfsdk:"db_id"`
	ResourceGroupID types.String `tfsdk:"resource_group_id"`
	Name            types.String `tfsdk:"name"`
	Subnet          types.String `tfsdk:"subnet"`
	Region          types.String `tfsdk:"region"`
	IsDefault       types.Bool   `tfsdk:"is_default"`
}

func NewLinkedNetworkResource() resource.Resource {
	return &linkedNetworkResource{}
}

func (r *linkedNetworkResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_linked_network"
}

func (r *linkedNetworkResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages an NME linked Azure virtual network subnet.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Azure subnet ID in the form `/subscriptions/{subscription_id}/resourceGroups/{resource_group}/providers/Microsoft.Network/virtualNetworks/{name}/subnets/{subnet}`.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"db_id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "NME database ID for the linked network.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"resource_group_id": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Azure resource group ID that contains the virtual network, in the form `/subscriptions/{subscription_id}/resourceGroups/{resource_group}`. This can reference `nme_linked_resource_group.example.id` or `data.nme_linked_resource_group.example.id`.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Azure virtual network name to link.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"subnet": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Azure subnet name within the virtual network to link.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"region": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Azure region for the linked virtual network.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"is_default": schema.BoolAttribute{
				Computed:            true,
				MarkdownDescription: "Whether this linked network is the default network.",
			},
		},
	}
}

func (r *linkedNetworkResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	clients, ok := req.ProviderData.(*providerClients)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Resource Configure Type",
			fmt.Sprintf("Expected *providerClients, got: %T. Please report this issue to the provider developers.", req.ProviderData),
		)
		return
	}

	r.client = clients.generated
}

func (r *linkedNetworkResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan linkedNetworkModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if r.client == nil {
		resp.Diagnostics.AddError("Unconfigured NME Client", "The provider client was not configured before creating the linked network.")
		return
	}

	input := expandLinkedNetworkCreate(plan, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	resourceGroupID := linkedNetworkResourceGroupID(plan.ResourceGroupID, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	created, err := r.client.NmeLinkedNetworkNew(ctx, &input)
	if err != nil {
		resp.Diagnostics.AddError("Unable to create linked network", generatedClientErrorDetail(err))
		return
	}

	if created != nil {
		state := flattenLinkedNetwork(*created)
		resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
		return
	}

	network, err := getGeneratedLinkedNetworkByCompositeID(
		ctx,
		r.client,
		resourceGroupID.SubscriptionID,
		resourceGroupID.ResourceGroup,
		plan.Name.ValueString(),
		plan.Subnet.ValueString(),
	)
	if err != nil {
		resp.Diagnostics.AddError("Unable to read created linked network", generatedClientErrorDetail(err))
		return
	}

	state := flattenLinkedNetwork(*network)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *linkedNetworkResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state linkedNetworkModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if r.client == nil {
		resp.Diagnostics.AddError("Unconfigured NME Client", "The provider client was not configured before reading the linked network.")
		return
	}
	resourceGroupID := linkedNetworkResourceGroupID(state.ResourceGroupID, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	network, err := getGeneratedLinkedNetworkByCompositeID(
		ctx,
		r.client,
		resourceGroupID.SubscriptionID,
		resourceGroupID.ResourceGroup,
		state.Name.ValueString(),
		state.Subnet.ValueString(),
	)
	if errors.Is(err, errNMEObjectNotFound) || isGeneratedNotFoundError(err) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Unable to read linked network", generatedClientErrorDetail(err))
		return
	}

	newState := flattenLinkedNetwork(*network)
	resp.Diagnostics.Append(resp.State.Set(ctx, &newState)...)
}

func (r *linkedNetworkResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	resp.Diagnostics.AddError(
		"Linked network updates are not supported",
		"The generated NME API client does not expose a linked network update method. Recreate the resource to change linked network settings.",
	)
}

func (r *linkedNetworkResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state linkedNetworkModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if r.client == nil {
		resp.Diagnostics.AddError("Unconfigured NME Client", "The provider client was not configured before deleting the linked network.")
		return
	}

	dbIDValue := strings.TrimSpace(state.DbID.ValueString())
	if dbIDValue == "" {
		resourceGroupID := linkedNetworkResourceGroupID(state.ResourceGroupID, &resp.Diagnostics)
		if resp.Diagnostics.HasError() {
			return
		}
		network, err := getGeneratedLinkedNetworkByCompositeID(
			ctx,
			r.client,
			resourceGroupID.SubscriptionID,
			resourceGroupID.ResourceGroup,
			state.Name.ValueString(),
			state.Subnet.ValueString(),
		)
		if errors.Is(err, errNMEObjectNotFound) || isGeneratedNotFoundError(err) {
			return
		}
		if err != nil {
			resp.Diagnostics.AddError("Unable to resolve linked network before delete", generatedClientErrorDetail(err))
			return
		}
		dbIDValue = network.DbId.String()
	}

	parsedDbID, err := uuid.Parse(dbIDValue)
	if err != nil {
		resp.Diagnostics.AddAttributeError(path.Root("db_id"), "Invalid linked network db_id", err.Error())
		return
	}

	deleted, err := r.client.NmeLinkedNetworkRemove(ctx, nmeapi.NmeLinkedNetworkRemoveParams{ID: parsedDbID})
	if err != nil {
		if isGeneratedNotFoundError(err) {
			return
		}
		resp.Diagnostics.AddError("Unable to delete linked network", generatedClientErrorDetail(err))
		return
	}
	if err := waitGeneratedJob(ctx, r.client, deleted); err != nil {
		resp.Diagnostics.AddError("Unable to wait for linked network deletion", err.Error())
	}
}

func (r *linkedNetworkResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	importID, err := parseARMSubnetID(req.ID)
	if err != nil {
		resp.Diagnostics.AddError("Invalid linked network import ID", err.Error())
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), importID.String())...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("resource_group_id"), importID.ResourceGroupID())...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("name"), importID.NetworkName)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("subnet"), importID.SubnetName)...)
}

func expandLinkedNetworkCreate(model linkedNetworkModel, diags *diag.Diagnostics) nmeapi.LinkedNetworkCreate {
	resourceGroupID := linkedNetworkResourceGroupID(model.ResourceGroupID, diags)
	if diags.HasError() {
		return nmeapi.LinkedNetworkCreate{}
	}

	return nmeapi.LinkedNetworkCreate{
		SubscriptionId:    resourceGroupID.SubscriptionID,
		ResourceGroupName: resourceGroupID.ResourceGroup,
		NetworkName:       strings.TrimSpace(model.Name.ValueString()),
		SubnetName:        strings.TrimSpace(model.Subnet.ValueString()),
	}
}

func linkedNetworkResourceGroupID(value types.String, diags *diag.Diagnostics) azureResourceGroupID {
	resourceGroupID, err := parseARMResourceGroupID(value.ValueString())
	if err != nil {
		diags.AddAttributeError(path.Root("resource_group_id"), "Invalid linked network resource group ID", err.Error())
		return azureResourceGroupID{}
	}

	return resourceGroupID
}

func flattenLinkedNetwork(network nmeapi.LinkedNetwork) linkedNetworkModel {
	subscriptionID := strings.TrimSpace(network.SubscriptionId)
	resourceGroupName := strings.TrimSpace(network.ResourceGroupName)
	name := strings.TrimSpace(network.Name)
	subnet := strings.TrimSpace(network.Subnet)
	return linkedNetworkModel{
		ID:              types.StringValue(azureSubnetID{SubscriptionID: subscriptionID, ResourceGroup: resourceGroupName, NetworkName: name, SubnetName: subnet}.String()),
		DbID:            types.StringValue(network.DbId.String()),
		ResourceGroupID: types.StringValue(azureResourceGroupID{SubscriptionID: subscriptionID, ResourceGroup: resourceGroupName}.String()),
		Name:            types.StringValue(name),
		Subnet:          types.StringValue(subnet),
		Region:          types.StringValue(strings.TrimSpace(network.Region)),
		IsDefault:       types.BoolValue(network.IsDefault),
	}
}
