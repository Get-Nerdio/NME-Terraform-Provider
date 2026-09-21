package provider

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	nmeapi "github.com/nerdio/terraform-provider-nme/internal/client/api"
)

const rdpDefaultProfileID = "default"

var _ resource.Resource = (*rdpDefaultProfileResource)(nil)
var _ resource.ResourceWithConfigure = (*rdpDefaultProfileResource)(nil)
var _ resource.ResourceWithImportState = (*rdpDefaultProfileResource)(nil)

type rdpDefaultProfileResource struct {
	client *nmeapi.Client
}

type rdpDefaultProfileModel struct {
	ID        types.String `tfsdk:"id"`
	ProfileID types.String `tfsdk:"profile_id"`
}

func NewRDPDefaultProfileResource() resource.Resource {
	return &rdpDefaultProfileResource{}
}

func (r *rdpDefaultProfileResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_rdp_default_profile"
}

func (r *rdpDefaultProfileResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages the default NME hostpool RDP profile selection. Manage only one instance per NME environment.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Singleton RDP default profile resource ID. This value is always `default`.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"profile_id": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "NME hostpool RDP profile ID to set as the default profile.",
			},
		},
	}
}

func (r *rdpDefaultProfileResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *rdpDefaultProfileResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan rdpDefaultProfileModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	state, err := setAndReadRDPDefaultProfile(ctx, r.client, plan.ProfileID)
	if err != nil {
		resp.Diagnostics.AddError("Unable to set default hostpool RDP profile", err.Error())
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}

func (r *rdpDefaultProfileResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	profile, err := getGeneratedDefaultHostPoolRdpProfile(ctx, r.client)
	if errors.Is(err, errNMEObjectNotFound) || isGeneratedNotFoundError(err) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Unable to read default hostpool RDP profile", generatedClientErrorDetail(err))
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, flattenRDPDefaultProfile(*profile))...)
}

func (r *rdpDefaultProfileResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan rdpDefaultProfileModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	state, err := setAndReadRDPDefaultProfile(ctx, r.client, plan.ProfileID)
	if err != nil {
		resp.Diagnostics.AddError("Unable to update default hostpool RDP profile", err.Error())
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}

func (r *rdpDefaultProfileResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
}

func (r *rdpDefaultProfileResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	if strings.TrimSpace(req.ID) != rdpDefaultProfileID {
		resp.Diagnostics.AddError("Invalid default hostpool RDP profile import ID", "Import this singleton resource with ID `default`.")
		return
	}

	profile, err := getGeneratedDefaultHostPoolRdpProfile(ctx, r.client)
	if errors.Is(err, errNMEObjectNotFound) || isGeneratedNotFoundError(err) {
		resp.Diagnostics.AddError("Default hostpool RDP profile not found", "No hostpool RDP profile is currently marked as default.")
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Unable to read default hostpool RDP profile", generatedClientErrorDetail(err))
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, flattenRDPDefaultProfile(*profile))...)
}

func setAndReadRDPDefaultProfile(ctx context.Context, client *nmeapi.Client, profileID types.String) (*rdpDefaultProfileModel, error) {
	id, err := parseGeneratedInt32ID(profileID, "hostpool RDP profile")
	if err != nil {
		return nil, fmt.Errorf("invalid hostpool RDP profile ID: %w", err)
	}

	if _, err := getGeneratedHostPoolRdpProfileByID(ctx, client, id); err != nil {
		if errors.Is(err, errNMEObjectNotFound) || isGeneratedNotFoundError(err) {
			return nil, fmt.Errorf("hostpool RDP profile %d was not found", id)
		}
		return nil, fmt.Errorf("unable to read hostpool RDP profile %d: %s", id, generatedClientErrorDetail(err))
	}

	if err := setGeneratedHostPoolRdpProfileDefault(ctx, client, id); err != nil {
		return nil, fmt.Errorf("unable to set hostpool RDP profile %d as default: %s", id, generatedClientErrorDetail(err))
	}

	profile, err := getGeneratedDefaultHostPoolRdpProfile(ctx, client)
	if err != nil {
		return nil, fmt.Errorf("unable to read default hostpool RDP profile: %s", generatedClientErrorDetail(err))
	}
	return flattenRDPDefaultProfile(*profile), nil
}

func flattenRDPDefaultProfile(profile nmeapi.HostPoolRdpProfile) *rdpDefaultProfileModel {
	return &rdpDefaultProfileModel{
		ID:        types.StringValue(rdpDefaultProfileID),
		ProfileID: types.StringValue(strconv.FormatInt(int64(profile.ID), 10)),
	}
}
