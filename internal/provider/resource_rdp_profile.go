package provider

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	nmeapi "github.com/nerdio/terraform-provider-nme/internal/client/api"
)

var _ resource.Resource = (*rdpProfileResource)(nil)
var _ resource.ResourceWithConfigure = (*rdpProfileResource)(nil)
var _ resource.ResourceWithConfigValidators = (*rdpProfileResource)(nil)
var _ resource.ResourceWithImportState = (*rdpProfileResource)(nil)

type rdpProfileResource struct {
	client *nmeapi.Client
}

type rdpProfileModel struct {
	ID       types.String `tfsdk:"id"`
	Name     types.String `tfsdk:"name"`
	Settings types.String `tfsdk:"settings"`
}

func NewRDPProfileResource() resource.Resource {
	return &rdpProfileResource{}
}

func (r *rdpProfileResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_rdp_profile"
}

func (r *rdpProfileResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages an NME hostpool RDP profile.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "NME hostpool RDP profile ID. This is a database-generated identity and cannot be configured.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Hostpool RDP profile name.",
			},
			"settings": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Raw RDP settings string for the profile.",
			},
		},
	}
}

func (r *rdpProfileResource) ConfigValidators(context.Context) []resource.ConfigValidator {
	return []resource.ConfigValidator{rdpProfileConfigValidator{}}
}

type rdpProfileConfigValidator struct{}

func (v rdpProfileConfigValidator) Description(context.Context) string {
	return "Validates hostpool RDP profile business rules."
}

func (v rdpProfileConfigValidator) MarkdownDescription(context.Context) string {
	return "Validates hostpool RDP profile business rules."
}

func (v rdpProfileConfigValidator) ValidateResource(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var model rdpProfileModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &model)...)
	if resp.Diagnostics.HasError() {
		return
	}

	validateRDPProfileConfig(model, &resp.Diagnostics)
}

func (r *rdpProfileResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *rdpProfileResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan rdpProfileModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	input := expandRDPProfileCreate(plan)
	created, err := r.client.NmeHostPoolRdpProfileNew(ctx, input)
	if err != nil {
		resp.Diagnostics.AddError("Unable to create hostpool RDP profile", generatedClientErrorDetail(err))
		return
	}
	if err := waitGeneratedHostPoolRdpProfileJobs(ctx, r.client, created); err != nil {
		resp.Diagnostics.AddError("Unable to wait for hostpool RDP profile creation", err.Error())
		return
	}

	profile, err := rdpProfileFromResponseOrLookup(ctx, r.client, created, plan.Name.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Unable to read hostpool RDP profile after creation", generatedClientErrorDetail(err))
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, flattenRDPProfile(*profile))...)
}

func (r *rdpProfileResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state rdpProfileModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id, err := parseGeneratedInt32ID(state.ID, "hostpool RDP profile")
	if err != nil {
		resp.Diagnostics.AddError("Invalid hostpool RDP profile ID", err.Error())
		return
	}

	profile, err := getGeneratedHostPoolRdpProfileByID(ctx, r.client, id)
	if errors.Is(err, errNMEObjectNotFound) || isGeneratedNotFoundError(err) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Unable to read hostpool RDP profile", generatedClientErrorDetail(err))
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, flattenRDPProfile(*profile))...)
}

func (r *rdpProfileResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan rdpProfileModel
	var state rdpProfileModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id, err := parseGeneratedInt32ID(state.ID, "hostpool RDP profile")
	if err != nil {
		resp.Diagnostics.AddError("Invalid hostpool RDP profile ID", err.Error())
		return
	}

	input := expandRDPProfileUpdate(plan)
	updated, err := r.client.NmeHostPoolRdpProfileUpdate(ctx, input, nmeapi.NmeHostPoolRdpProfileUpdateParams{ID: id})
	if err != nil {
		resp.Diagnostics.AddError("Unable to update hostpool RDP profile", generatedClientErrorDetail(err))
		return
	}
	if err := waitGeneratedHostPoolRdpProfileJobs(ctx, r.client, updated); err != nil {
		resp.Diagnostics.AddError("Unable to wait for hostpool RDP profile update", err.Error())
		return
	}

	profile, err := getGeneratedHostPoolRdpProfileByID(ctx, r.client, id)
	if err != nil {
		resp.Diagnostics.AddError("Unable to read hostpool RDP profile after update", generatedClientErrorDetail(err))
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, flattenRDPProfile(*profile))...)
}

func (r *rdpProfileResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state rdpProfileModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id, err := parseGeneratedInt32ID(state.ID, "hostpool RDP profile")
	if err != nil {
		resp.Diagnostics.AddError("Invalid hostpool RDP profile ID", err.Error())
		return
	}

	deleted, err := r.client.NmeHostPoolRdpProfileRemove(ctx, nmeapi.NmeHostPoolRdpProfileRemoveParams{ID: id})
	if isGeneratedNotFoundError(err) {
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Unable to delete hostpool RDP profile", generatedClientErrorDetail(err))
		return
	}
	if err := waitGeneratedJob(ctx, r.client, deleted); err != nil {
		resp.Diagnostics.AddError("Unable to wait for hostpool RDP profile deletion", err.Error())
	}
}

func (r *rdpProfileResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
}

func validateRDPProfileConfig(model rdpProfileModel, diags *diag.Diagnostics) {
	if !model.Name.IsNull() && !model.Name.IsUnknown() && strings.TrimSpace(model.Name.ValueString()) == "" {
		diags.AddAttributeError(path.Root("name"), "Invalid hostpool RDP profile name", "Hostpool RDP profile name cannot be empty")
	}
	if !model.Settings.IsNull() && !model.Settings.IsUnknown() && strings.TrimSpace(model.Settings.ValueString()) == "" {
		diags.AddAttributeError(path.Root("settings"), "Invalid hostpool RDP profile settings", "Hostpool RDP profile settings cannot be empty")
	}
}

func expandRDPProfileCreate(model rdpProfileModel) *nmeapi.HostPoolRdpProfileCreate {
	return &nmeapi.HostPoolRdpProfileCreate{
		Name:      model.Name.ValueString(),
		Settings:  model.Settings.ValueString(),
		IsDefault: false,
	}
}

func expandRDPProfileUpdate(model rdpProfileModel) *nmeapi.HostPoolRdpProfileUpdate {
	return &nmeapi.HostPoolRdpProfileUpdate{
		Name:     optNilString(model.Name),
		Settings: optNilString(model.Settings),
	}
}

func flattenRDPProfile(profile nmeapi.HostPoolRdpProfile) *rdpProfileModel {
	return &rdpProfileModel{
		ID:       types.StringValue(formatGeneratedInt32ID(profile.ID)),
		Name:     types.StringValue(strings.TrimSpace(profile.Name)),
		Settings: types.StringValue(profile.Settings),
	}
}

func formatGeneratedInt32ID(id int32) string {
	return strconv.FormatInt(int64(id), 10)
}

func rdpProfileFromResponseOrLookup(ctx context.Context, client *nmeapi.Client, response *nmeapi.ResponseWithMultipleJobsAndHostPoolRdpProfile, name string) (*nmeapi.HostPoolRdpProfile, error) {
	if response != nil {
		if payload, ok := response.Payload.Get(); ok {
			return &payload, nil
		}
	}
	return getGeneratedHostPoolRdpProfileByName(ctx, client, strings.TrimSpace(name))
}
