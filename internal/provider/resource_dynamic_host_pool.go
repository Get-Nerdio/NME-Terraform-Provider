package provider

import (
	"context"
	"errors"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	nmeapi "github.com/nerdio/terraform-provider-nme/internal/client/api"
)

var _ resource.Resource = (*dynamicHostPoolResource)(nil)
var _ resource.ResourceWithConfigure = (*dynamicHostPoolResource)(nil)
var _ resource.ResourceWithConfigValidators = (*dynamicHostPoolResource)(nil)
var _ resource.ResourceWithImportState = (*dynamicHostPoolResource)(nil)

type dynamicHostPoolResource struct {
	client *nmeapi.Client
}

func NewDynamicHostPoolResource() resource.Resource {
	return &dynamicHostPoolResource{}
}

func (r *dynamicHostPoolResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_dynamic_host_pool"
}

func (r *dynamicHostPoolResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	attributes := hostPoolBaseSchemaAttributes()
	attributes["auto_scale"] = hostPoolAutoScaleSchema()

	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages a dynamic NME host pool.",
		Attributes:          attributes,
	}
}

func (r *dynamicHostPoolResource) ConfigValidators(context.Context) []resource.ConfigValidator {
	return []resource.ConfigValidator{dynamicHostPoolShapeConfigValidator(), dynamicHostPoolVMDeploymentConfigValidator()}
}

func (r *dynamicHostPoolResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *dynamicHostPoolResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan dynamicHostPoolModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if r.client == nil {
		resp.Diagnostics.AddError("Unconfigured NME Client", "The provider client was not configured before creating the dynamic host pool.")
		return
	}

	spec := expandDynamicHostPoolSpec(ctx, plan, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	created, err := newHostPoolAPI(r.client).CreateDynamic(ctx, spec)
	if err != nil {
		resp.Diagnostics.AddError("Unable to create dynamic host pool", generatedClientErrorDetail(err))
		return
	}

	state := flattenDynamicHostPoolModel(ctx, created, plan, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *dynamicHostPoolResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state dynamicHostPoolModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if r.client == nil {
		resp.Diagnostics.AddError("Unconfigured NME Client", "The provider client was not configured before reading the dynamic host pool.")
		return
	}

	id := azureHostPoolIdFromModel(state.baseModel())
	readState, err := newHostPoolAPI(r.client).Get(ctx, id, hostPoolKindDynamic)
	if errors.Is(err, errNMEObjectNotFound) || isGeneratedNotFoundError(err) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Unable to read dynamic host pool", generatedClientErrorDetail(err))
		return
	}

	newState := flattenDynamicHostPoolModel(ctx, readState, state, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &newState)...)
}

func (r *dynamicHostPoolResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan dynamicHostPoolModel
	var state dynamicHostPoolModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if r.client == nil {
		resp.Diagnostics.AddError("Unconfigured NME Client", "The provider client was not configured before updating the dynamic host pool.")
		return
	}

	api := newHostPoolAPI(r.client)
	id := azureHostPoolIdFromModel(state.baseModel())
	current, err := api.Get(ctx, id, hostPoolKindDynamic)
	if errors.Is(err, errNMEObjectNotFound) || isGeneratedNotFoundError(err) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Unable to read dynamic host pool before update", generatedClientErrorDetail(err))
		return
	}

	desired := expandDynamicHostPoolSpec(ctx, plan, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	updated, err := api.UpdateDynamic(ctx, current, desired)
	if err != nil {
		resp.Diagnostics.AddError("Unable to update dynamic host pool", generatedClientErrorDetail(err))
		return
	}

	newState := flattenDynamicHostPoolModel(ctx, updated, plan, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &newState)...)
}

func (r *dynamicHostPoolResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state dynamicHostPoolModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if r.client == nil {
		resp.Diagnostics.AddError("Unconfigured NME Client", "The provider client was not configured before deleting the dynamic host pool.")
		return
	}

	if err := newHostPoolAPI(r.client).Delete(ctx, azureHostPoolIdFromModel(state.baseModel())); err != nil {
		resp.Diagnostics.AddError("Unable to delete dynamic host pool", generatedClientErrorDetail(err))
	}
}

func (r *dynamicHostPoolResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	importID, err := parseARMHostPoolID(req.ID)
	if err != nil {
		resp.Diagnostics.AddError("Invalid dynamic host pool import ID", err.Error())
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), importID.String())...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("resource_group_id"), importID.ResourceGroupID())...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("name"), importID.Name)...)
}
