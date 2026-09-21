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

const fsLogixDefaultProfileID = "default"

var _ resource.Resource = (*fsLogixDefaultProfileResource)(nil)
var _ resource.ResourceWithConfigure = (*fsLogixDefaultProfileResource)(nil)
var _ resource.ResourceWithImportState = (*fsLogixDefaultProfileResource)(nil)

type fsLogixDefaultProfileResource struct {
	client *nmeapi.Client
}

type fsLogixDefaultProfileModel struct {
	ID        types.String `tfsdk:"id"`
	ProfileID types.String `tfsdk:"profile_id"`
}

func NewFSLogixDefaultProfileResource() resource.Resource {
	return &fsLogixDefaultProfileResource{}
}

func (r *fsLogixDefaultProfileResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_fslogix_default_profile"
}

func (r *fsLogixDefaultProfileResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages the default NME FSLogix profile selection. Manage only one instance per NME environment.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Singleton FSLogix default profile resource ID. This value is always `default`.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"profile_id": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "NME FSLogix profile ID to set as the default profile.",
			},
		},
	}
}

func (r *fsLogixDefaultProfileResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *fsLogixDefaultProfileResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan fsLogixDefaultProfileModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	state, err := setAndReadFSLogixDefaultProfile(ctx, r.client, plan.ProfileID)
	if err != nil {
		resp.Diagnostics.AddError("Unable to set default FSLogix profile", err.Error())
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}

func (r *fsLogixDefaultProfileResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	profile, err := getGeneratedDefaultFSLogixProfile(ctx, r.client)
	if errors.Is(err, errNMEObjectNotFound) || isGeneratedNotFoundError(err) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Unable to read default FSLogix profile", generatedClientErrorDetail(err))
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, flattenFSLogixDefaultProfile(*profile))...)
}

func (r *fsLogixDefaultProfileResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan fsLogixDefaultProfileModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	state, err := setAndReadFSLogixDefaultProfile(ctx, r.client, plan.ProfileID)
	if err != nil {
		resp.Diagnostics.AddError("Unable to update default FSLogix profile", err.Error())
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, state)...)
}

func (r *fsLogixDefaultProfileResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
}

func (r *fsLogixDefaultProfileResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	if strings.TrimSpace(req.ID) != fsLogixDefaultProfileID {
		resp.Diagnostics.AddError("Invalid default FSLogix profile import ID", "Import this singleton resource with ID `default`.")
		return
	}

	profile, err := getGeneratedDefaultFSLogixProfile(ctx, r.client)
	if errors.Is(err, errNMEObjectNotFound) || isGeneratedNotFoundError(err) {
		resp.Diagnostics.AddError("Default FSLogix profile not found", "No FSLogix profile is currently marked as default.")
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Unable to read default FSLogix profile", generatedClientErrorDetail(err))
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, flattenFSLogixDefaultProfile(*profile))...)
}

func setAndReadFSLogixDefaultProfile(ctx context.Context, client *nmeapi.Client, profileID types.String) (*fsLogixDefaultProfileModel, error) {
	id, err := parseGeneratedInt32ID(profileID, "FSLogix profile")
	if err != nil {
		return nil, fmt.Errorf("invalid FSLogix profile ID: %w", err)
	}

	if _, err := getGeneratedFSLogixByID(ctx, client, id); err != nil {
		if errors.Is(err, errNMEObjectNotFound) || isGeneratedNotFoundError(err) {
			return nil, fmt.Errorf("FSLogix profile %d was not found", id)
		}
		return nil, fmt.Errorf("unable to read FSLogix profile %d: %s", id, generatedClientErrorDetail(err))
	}

	if err := setGeneratedFSLogixProfileDefault(ctx, client, id); err != nil {
		return nil, fmt.Errorf("unable to set FSLogix profile %d as default: %s", id, generatedClientErrorDetail(err))
	}

	profile, err := getGeneratedDefaultFSLogixProfile(ctx, client)
	if err != nil {
		return nil, fmt.Errorf("unable to read default FSLogix profile: %s", generatedClientErrorDetail(err))
	}
	return flattenFSLogixDefaultProfile(*profile), nil
}

func flattenFSLogixDefaultProfile(profile nmeapi.FsLogixParams) *fsLogixDefaultProfileModel {
	return &fsLogixDefaultProfileModel{
		ID:        types.StringValue(fsLogixDefaultProfileID),
		ProfileID: types.StringValue(strconv.FormatInt(int64(profile.ID), 10)),
	}
}
