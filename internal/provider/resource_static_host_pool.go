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

var _ resource.Resource = (*staticHostPoolResource)(nil)
var _ resource.ResourceWithConfigure = (*staticHostPoolResource)(nil)
var _ resource.ResourceWithConfigValidators = (*staticHostPoolResource)(nil)
var _ resource.ResourceWithImportState = (*staticHostPoolResource)(nil)

type staticHostPoolResource struct {
	client *nmeapi.Client
}

func NewStaticHostPoolResource() resource.Resource {
	return &staticHostPoolResource{}
}

func (r *staticHostPoolResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_static_host_pool"
}

func (r *staticHostPoolResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages a static NME host pool.",
		Attributes:          hostPoolBaseSchemaAttributes(),
	}
}

func (r *staticHostPoolResource) ConfigValidators(context.Context) []resource.ConfigValidator {
	return []resource.ConfigValidator{staticHostPoolShapeConfigValidator(), staticHostPoolVMDeploymentConfigValidator()}
}

func (r *staticHostPoolResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *staticHostPoolResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan staticHostPoolModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if r.client == nil {
		resp.Diagnostics.AddError("Unconfigured NME Client", "The provider client was not configured before creating the static host pool.")
		return
	}

	spec := expandStaticHostPoolSpec(ctx, plan, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	created, err := newHostPoolAPI(r.client).CreateStatic(ctx, spec)
	if err != nil {
		resp.Diagnostics.AddError("Unable to create static host pool", generatedClientErrorDetail(err))
		return
	}

	state := flattenStaticHostPoolModel(ctx, created, plan, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *staticHostPoolResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state staticHostPoolModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if r.client == nil {
		resp.Diagnostics.AddError("Unconfigured NME Client", "The provider client was not configured before reading the static host pool.")
		return
	}

	id := azureHostPoolIdFromModel(state.baseModel())
	readState, err := newHostPoolAPI(r.client).Get(ctx, id, hostPoolKindStatic)
	if errors.Is(err, errNMEObjectNotFound) || isGeneratedNotFoundError(err) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Unable to read static host pool", generatedClientErrorDetail(err))
		return
	}

	newState := flattenStaticHostPoolModel(ctx, readState, state, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &newState)...)
}

func (r *staticHostPoolResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan staticHostPoolModel
	var state staticHostPoolModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if r.client == nil {
		resp.Diagnostics.AddError("Unconfigured NME Client", "The provider client was not configured before updating the static host pool.")
		return
	}

	api := newHostPoolAPI(r.client)
	id := azureHostPoolIdFromModel(state.baseModel())
	current, err := api.Get(ctx, id, hostPoolKindStatic)
	if errors.Is(err, errNMEObjectNotFound) || isGeneratedNotFoundError(err) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Unable to read static host pool before update", generatedClientErrorDetail(err))
		return
	}

	desired := expandStaticHostPoolSpec(ctx, plan, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	updated, err := api.UpdateStatic(ctx, current, desired)
	if err != nil {
		resp.Diagnostics.AddError("Unable to update static host pool", generatedClientErrorDetail(err))
		return
	}

	newState := flattenStaticHostPoolModel(ctx, updated, plan, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &newState)...)
}

func (r *staticHostPoolResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state staticHostPoolModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if r.client == nil {
		resp.Diagnostics.AddError("Unconfigured NME Client", "The provider client was not configured before deleting the static host pool.")
		return
	}

	if err := newHostPoolAPI(r.client).Delete(ctx, azureHostPoolIdFromModel(state.baseModel())); err != nil {
		resp.Diagnostics.AddError("Unable to delete static host pool", generatedClientErrorDetail(err))
	}
}

func (r *staticHostPoolResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	importID, err := parseARMHostPoolID(req.ID)
	if err != nil {
		resp.Diagnostics.AddError("Invalid static host pool import ID", err.Error())
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), importID.String())...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("resource_group_id"), importID.ResourceGroupID())...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("name"), importID.Name)...)
}
