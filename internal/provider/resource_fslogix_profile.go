package provider

import (
	"context"
	"errors"
	"fmt"
	"strconv"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	nmeapi "github.com/nerdio/terraform-provider-nme/internal/client/api"
)

var _ resource.Resource = (*fsLogixProfileResource)(nil)
var _ resource.ResourceWithConfigure = (*fsLogixProfileResource)(nil)
var _ resource.ResourceWithImportState = (*fsLogixProfileResource)(nil)

type fsLogixProfileResource struct {
	client *nmeapi.Client
}

type fsLogixProfileModel struct {
	ID                        types.String           `tfsdk:"id"`
	Name                      types.String           `tfsdk:"name"`
	CloudCache                types.Bool             `tfsdk:"cloud_cache"`
	PageBlobs                 types.Bool             `tfsdk:"page_blobs"`
	EntraIDKerberos           types.Bool             `tfsdk:"entra_id_kerberos"`
	RedirectionsXML           types.String           `tfsdk:"redirections_xml"`
	Installer                 fsLogixInstallerModel  `tfsdk:"installer"`
	ProfileContainer          fsLogixRegistryModel   `tfsdk:"profile_container"`
	OfficeContainer           fsLogixRegistryModel   `tfsdk:"office_container"`
	Exclusions                fsLogixExclusionsModel `tfsdk:"exclusions"`
	CloudCacheRegistryOptions types.Object           `tfsdk:"cloud_cache_registry_options"`
	AppServiceRegistryOptions types.Object           `tfsdk:"app_service_registry_options"`
	LogRegistryOptions        types.Object           `tfsdk:"log_registry_options"`
}

type fsLogixInstallerModel struct {
	Version     types.String `tfsdk:"version"`
	ForceUpdate types.Bool   `tfsdk:"force_update"`
}

type fsLogixRegistryModel struct {
	Locations types.List   `tfsdk:"locations"`
	Options   types.String `tfsdk:"options"`
}

type fsLogixExclusionsModel struct {
	ExclusionMode          types.String `tfsdk:"exclusion_mode"`
	ExcludedDomainAccounts types.List   `tfsdk:"excluded_domain_accounts"`
}

type fsLogixCloudCacheRegistryModel struct {
	Common           types.String `tfsdk:"common"`
	ProfileContainer types.String `tfsdk:"profile_container"`
	OfficeContainer  types.String `tfsdk:"office_container"`
}

type fsLogixOptionalRegistryModel struct {
	RegistryOptionsMode types.String `tfsdk:"registry_options_mode"`
	RegistryOptions     types.String `tfsdk:"registry_options"`
}

func NewFSLogixProfileResource() resource.Resource {
	return &fsLogixProfileResource{}
}

func (r *fsLogixProfileResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_fslogix_profile"
}

func (r *fsLogixProfileResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages an NME FSLogix profile.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "NME FSLogix profile ID.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "FSLogix profile name.",
			},
			"cloud_cache": schema.BoolAttribute{
				Required:            true,
				MarkdownDescription: "Whether FSLogix Cloud Cache is enabled.",
			},
			"page_blobs": schema.BoolAttribute{
				Required:            true,
				MarkdownDescription: "Whether page blobs are used for FSLogix containers.",
			},
			"entra_id_kerberos": schema.BoolAttribute{
				Required:            true,
				MarkdownDescription: "Whether Entra ID Kerberos is enabled.",
			},
			"redirections_xml": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "FSLogix redirections.xml content.",
			},
			"installer":                    installerSchema(true),
			"profile_container":            registrySchema(true, "Profile container storage locations and registry options."),
			"office_container":             registrySchema(true, "Office container storage locations and registry options."),
			"exclusions":                   exclusionsSchema(),
			"cloud_cache_registry_options": cloudCacheRegistrySchema(),
			"app_service_registry_options": optionalRegistrySchema("App service registry options."),
			"log_registry_options":         optionalRegistrySchema("FSLogix logging registry options."),
		},
	}
}

func installerSchema(required bool) schema.SingleNestedAttribute {
	return schema.SingleNestedAttribute{
		Required:            required,
		MarkdownDescription: "FSLogix installer configuration.",
		Attributes: map[string]schema.Attribute{
			"version": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "FSLogix installer version. Use an empty string for the latest version.",
			},
			"force_update": schema.BoolAttribute{
				Required:            true,
				MarkdownDescription: "Whether to force an FSLogix installer update.",
			},
		},
	}
}

func registrySchema(required bool, description string) schema.SingleNestedAttribute {
	return schema.SingleNestedAttribute{
		Required:            required,
		MarkdownDescription: description,
		Attributes: map[string]schema.Attribute{
			"locations": schema.ListAttribute{
				Required:            true,
				ElementType:         types.StringType,
				MarkdownDescription: "UNC storage locations for this container.",
			},
			"options": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Raw FSLogix registry options string for this container.",
			},
		},
	}
}

func exclusionsSchema() schema.SingleNestedAttribute {
	return schema.SingleNestedAttribute{
		Required:            true,
		MarkdownDescription: "Local administrator exclusion configuration.",
		Attributes: map[string]schema.Attribute{
			"exclusion_mode": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Local administrator exclusion mode.",
				Validators: []validator.String{
					stringvalidator.OneOf(string(nmeapi.FsLogixLocalAdminExclusionModeNone), string(nmeapi.FsLogixLocalAdminExclusionModeAdmins)),
				},
			},
			"excluded_domain_accounts": schema.ListAttribute{
				Optional:            true,
				Computed:            true,
				ElementType:         types.StringType,
				MarkdownDescription: "Domain accounts excluded from FSLogix processing.",
			},
		},
	}
}

func cloudCacheRegistrySchema() schema.SingleNestedAttribute {
	return schema.SingleNestedAttribute{
		Optional:            true,
		Computed:            true,
		MarkdownDescription: "Cloud Cache registry settings.",
		Attributes: map[string]schema.Attribute{
			"common": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Common Cloud Cache registry options.",
			},
			"profile_container": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Profile container Cloud Cache registry options.",
			},
			"office_container": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Office container Cloud Cache registry options.",
			},
		},
	}
}

func optionalRegistrySchema(description string) schema.SingleNestedAttribute {
	return schema.SingleNestedAttribute{
		Optional:            true,
		Computed:            true,
		MarkdownDescription: description,
		Attributes: map[string]schema.Attribute{
			"registry_options_mode": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Registry options mode.",
				Validators: []validator.String{
					stringvalidator.OneOf(string(nmeapi.RegistryOptionsModeNone), string(nmeapi.RegistryOptionsModeApply)),
				},
			},
			"registry_options": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Raw Windows registry options string.",
			},
		},
	}
}

func (r *fsLogixProfileResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *fsLogixProfileResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan fsLogixProfileModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	input := expandFSLogixCreate(ctx, plan, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	profile, err := r.client.NmeFSLogixProfileNew(ctx, &input)
	if err != nil {
		resp.Diagnostics.AddError("Unable to create FSLogix profile", generatedClientErrorDetail(err))
		return
	}

	state := flattenFSLogix(ctx, *profile, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *fsLogixProfileResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state fsLogixProfileModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id, err := strconv.ParseInt(state.ID.ValueString(), 10, 32)
	if err != nil {
		resp.Diagnostics.AddError("Invalid FSLogix profile ID", err.Error())
		return
	}

	profile, err := getGeneratedFSLogixByID(ctx, r.client, int32(id))
	if errors.Is(err, errNMEObjectNotFound) || isGeneratedNotFoundError(err) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Unable to read FSLogix profile", generatedClientErrorDetail(err))
		return
	}

	newState := flattenFSLogix(ctx, *profile, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &newState)...)
}

func (r *fsLogixProfileResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan fsLogixProfileModel
	var state fsLogixProfileModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id, err := strconv.ParseInt(state.ID.ValueString(), 10, 32)
	if err != nil {
		resp.Diagnostics.AddError("Invalid FSLogix profile ID", err.Error())
		return
	}

	input := expandFSLogixUpdate(ctx, plan, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	profile, err := r.client.NmeFSLogixProfileUpdate(ctx, &input, nmeapi.NmeFSLogixProfileUpdateParams{ID: int32(id)})
	if err != nil {
		resp.Diagnostics.AddError("Unable to update FSLogix profile", generatedClientErrorDetail(err))
		return
	}

	newState := flattenFSLogix(ctx, *profile, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &newState)...)
}

func (r *fsLogixProfileResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state fsLogixProfileModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id, err := strconv.ParseInt(state.ID.ValueString(), 10, 32)
	if err != nil {
		resp.Diagnostics.AddError("Invalid FSLogix profile ID", err.Error())
		return
	}

	if err := r.client.NmeFSLogixProfileRemove(ctx, nmeapi.NmeFSLogixProfileRemoveParams{ID: int32(id)}); err != nil && !isGeneratedNotFoundError(err) {
		resp.Diagnostics.AddError("Unable to delete FSLogix profile", generatedClientErrorDetail(err))
	}
}

func (r *fsLogixProfileResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
}

func expandFSLogixCreate(ctx context.Context, model fsLogixProfileModel, diags *diag.Diagnostics) nmeapi.FsLogixParamsCreate {
	return nmeapi.FsLogixParamsCreate{
		Name:       model.Name.ValueString(),
		IsDefault:  false,
		Properties: expandFSLogixProperties(ctx, model, diags),
	}
}

func expandFSLogixUpdate(ctx context.Context, model fsLogixProfileModel, diags *diag.Diagnostics) nmeapi.FsLogixParamsUpdate {
	return nmeapi.FsLogixParamsUpdate{
		Name:       nmeapi.NewOptNilString(model.Name.ValueString()),
		Properties: nmeapi.NewOptNilFsLogixPropertiesUpdate(expandFSLogixPropertiesUpdate(ctx, model, diags)),
	}
}

func expandFSLogixProperties(ctx context.Context, model fsLogixProfileModel, diags *diag.Diagnostics) nmeapi.FsLogixProperties {
	cloudCacheRegistryOptions := nmeapi.OptNilFsLogixCloudCacheRegistrySettings{}
	if settings := expandCloudCacheRegistry(ctx, model.CloudCacheRegistryOptions, diags); settings != nil {
		cloudCacheRegistryOptions = nmeapi.NewOptNilFsLogixCloudCacheRegistrySettings(*settings)
	}

	appServiceRegistryOptions := nmeapi.OptNilFsLogixOptionalRegistrySettings{}
	if settings := expandOptionalRegistry(ctx, model.AppServiceRegistryOptions, diags); settings != nil {
		appServiceRegistryOptions = nmeapi.NewOptNilFsLogixOptionalRegistrySettings(*settings)
	}

	logRegistryOptions := nmeapi.OptNilFsLogixOptionalRegistrySettings{}
	if settings := expandOptionalRegistry(ctx, model.LogRegistryOptions, diags); settings != nil {
		logRegistryOptions = nmeapi.NewOptNilFsLogixOptionalRegistrySettings(*settings)
	}

	return nmeapi.FsLogixProperties{
		Installer:                 expandInstaller(model.Installer),
		ProfileContainer:          expandRegistry(ctx, model.ProfileContainer, diags),
		OfficeContainer:           expandRegistry(ctx, model.OfficeContainer, diags),
		CloudCache:                model.CloudCache.ValueBool(),
		CloudCacheRegistryOptions: cloudCacheRegistryOptions,
		PageBlobs:                 model.PageBlobs.ValueBool(),
		EntraIdKerberos:           model.EntraIDKerberos.ValueBool(),
		RedirectionsXml:           model.RedirectionsXML.ValueString(),
		Exclusions:                expandExclusions(ctx, model.Exclusions, diags),
		AppServiceRegistryOptions: appServiceRegistryOptions,
		LogRegistryOptions:        logRegistryOptions,
	}
}

func expandFSLogixPropertiesUpdate(ctx context.Context, model fsLogixProfileModel, diags *diag.Diagnostics) nmeapi.FsLogixPropertiesUpdate {
	properties := nmeapi.FsLogixPropertiesUpdate{
		Installer:        nmeapi.NewOptNilFsLogixInstallerUpdate(expandInstallerUpdate(model.Installer)),
		ProfileContainer: nmeapi.NewOptNilFsLogixRegistryUpdate(expandRegistryUpdate(ctx, model.ProfileContainer, diags)),
		OfficeContainer:  nmeapi.NewOptNilFsLogixRegistryUpdate(expandRegistryUpdate(ctx, model.OfficeContainer, diags)),
		CloudCache:       nmeapi.NewOptNilBool(model.CloudCache.ValueBool()),
		PageBlobs:        nmeapi.NewOptNilBool(model.PageBlobs.ValueBool()),
		EntraIdKerberos:  nmeapi.NewOptNilBool(model.EntraIDKerberos.ValueBool()),
		RedirectionsXml:  nmeapi.NewOptNilString(model.RedirectionsXML.ValueString()),
		Exclusions:       nmeapi.NewOptNilFsLogixExclusionsUpdate(expandExclusionsUpdate(ctx, model.Exclusions, diags)),
	}

	if settings := expandCloudCacheRegistryUpdate(ctx, model.CloudCacheRegistryOptions, diags); settings != nil {
		properties.CloudCacheRegistryOptions = nmeapi.NewOptNilFsLogixCloudCacheRegistrySettingsUpdate(*settings)
	}
	if settings := expandOptionalRegistryUpdate(ctx, model.AppServiceRegistryOptions, diags); settings != nil {
		properties.AppServiceRegistryOptions = nmeapi.NewOptNilFsLogixOptionalRegistrySettingsUpdate(*settings)
	}
	if settings := expandOptionalRegistryUpdate(ctx, model.LogRegistryOptions, diags); settings != nil {
		properties.LogRegistryOptions = nmeapi.NewOptNilFsLogixOptionalRegistrySettingsUpdate(*settings)
	}

	return properties
}

func fsLogixPropertiesUpdateFromAPI(properties nmeapi.FsLogixProperties) nmeapi.FsLogixPropertiesUpdate {
	update := nmeapi.FsLogixPropertiesUpdate{
		Installer:        nmeapi.NewOptNilFsLogixInstallerUpdate(fsLogixInstallerUpdateFromAPI(properties.Installer)),
		ProfileContainer: nmeapi.NewOptNilFsLogixRegistryUpdate(fsLogixRegistryUpdateFromAPI(properties.ProfileContainer)),
		OfficeContainer:  nmeapi.NewOptNilFsLogixRegistryUpdate(fsLogixRegistryUpdateFromAPI(properties.OfficeContainer)),
		CloudCache:       nmeapi.NewOptNilBool(properties.CloudCache),
		PageBlobs:        nmeapi.NewOptNilBool(properties.PageBlobs),
		EntraIdKerberos:  nmeapi.NewOptNilBool(properties.EntraIdKerberos),
		RedirectionsXml:  nmeapi.NewOptNilString(properties.RedirectionsXml),
		Exclusions:       nmeapi.NewOptNilFsLogixExclusionsUpdate(fsLogixExclusionsUpdateFromAPI(properties.Exclusions)),
	}

	if settings, ok := properties.CloudCacheRegistryOptions.Get(); ok {
		update.CloudCacheRegistryOptions = nmeapi.NewOptNilFsLogixCloudCacheRegistrySettingsUpdate(fsLogixCloudCacheRegistryUpdateFromAPI(settings))
	}
	if settings, ok := properties.AppServiceRegistryOptions.Get(); ok {
		update.AppServiceRegistryOptions = nmeapi.NewOptNilFsLogixOptionalRegistrySettingsUpdate(fsLogixOptionalRegistryUpdateFromAPI(settings))
	}
	if settings, ok := properties.LogRegistryOptions.Get(); ok {
		update.LogRegistryOptions = nmeapi.NewOptNilFsLogixOptionalRegistrySettingsUpdate(fsLogixOptionalRegistryUpdateFromAPI(settings))
	}

	return update
}

func fsLogixInstallerUpdateFromAPI(installer nmeapi.FsLogixInstaller) nmeapi.FsLogixInstallerUpdate {
	return nmeapi.FsLogixInstallerUpdate{
		Version:     nmeapi.NewOptNilString(installer.Version),
		ForceUpdate: nmeapi.NewOptNilBool(installer.ForceUpdate),
	}
}

func fsLogixRegistryUpdateFromAPI(registry nmeapi.FsLogixRegistry) nmeapi.FsLogixRegistryUpdate {
	return nmeapi.FsLogixRegistryUpdate{
		Locations: nmeapi.NewOptNilStringArray(registry.Locations),
		Options:   nmeapi.NewOptNilString(registry.Options),
	}
}

func fsLogixExclusionsUpdateFromAPI(exclusions nmeapi.FsLogixExclusions) nmeapi.FsLogixExclusionsUpdate {
	return nmeapi.FsLogixExclusionsUpdate{
		ExclusionMode:          nmeapi.NewOptNilFsLogixLocalAdminExclusionMode(exclusions.ExclusionMode),
		ExcludedDomainAccounts: exclusions.ExcludedDomainAccounts,
	}
}

func fsLogixCloudCacheRegistryUpdateFromAPI(settings nmeapi.FsLogixCloudCacheRegistrySettings) nmeapi.FsLogixCloudCacheRegistrySettingsUpdate {
	return nmeapi.FsLogixCloudCacheRegistrySettingsUpdate{
		Common:           settings.Common,
		ProfileContainer: settings.ProfileContainer,
		OfficeContainer:  settings.OfficeContainer,
	}
}

func fsLogixOptionalRegistryUpdateFromAPI(settings nmeapi.FsLogixOptionalRegistrySettings) nmeapi.FsLogixOptionalRegistrySettingsUpdate {
	return nmeapi.FsLogixOptionalRegistrySettingsUpdate{
		RegistryOptionsMode: nmeapi.NewOptNilRegistryOptionsMode(settings.RegistryOptionsMode),
		RegistryOptions:     settings.RegistryOptions,
	}
}

func expandInstaller(model fsLogixInstallerModel) nmeapi.FsLogixInstaller {
	return nmeapi.FsLogixInstaller{
		Version:     model.Version.ValueString(),
		ForceUpdate: model.ForceUpdate.ValueBool(),
	}
}

func expandInstallerUpdate(model fsLogixInstallerModel) nmeapi.FsLogixInstallerUpdate {
	return nmeapi.FsLogixInstallerUpdate{
		Version:     nmeapi.NewOptNilString(model.Version.ValueString()),
		ForceUpdate: nmeapi.NewOptNilBool(model.ForceUpdate.ValueBool()),
	}
}

func expandRegistry(ctx context.Context, model fsLogixRegistryModel, diags *diag.Diagnostics) nmeapi.FsLogixRegistry {
	return nmeapi.FsLogixRegistry{
		Locations: stringSlice(ctx, model.Locations, diags),
		Options:   model.Options.ValueString(),
	}
}

func expandRegistryUpdate(ctx context.Context, model fsLogixRegistryModel, diags *diag.Diagnostics) nmeapi.FsLogixRegistryUpdate {
	return nmeapi.FsLogixRegistryUpdate{
		Locations: nmeapi.NewOptNilStringArray(stringSlice(ctx, model.Locations, diags)),
		Options:   nmeapi.NewOptNilString(model.Options.ValueString()),
	}
}

func expandExclusions(ctx context.Context, model fsLogixExclusionsModel, diags *diag.Diagnostics) nmeapi.FsLogixExclusions {
	return nmeapi.FsLogixExclusions{
		ExclusionMode:          nmeapi.FsLogixLocalAdminExclusionMode(model.ExclusionMode.ValueString()),
		ExcludedDomainAccounts: optNilStringArray(ctx, model.ExcludedDomainAccounts, diags),
	}
}

func expandExclusionsUpdate(ctx context.Context, model fsLogixExclusionsModel, diags *diag.Diagnostics) nmeapi.FsLogixExclusionsUpdate {
	return nmeapi.FsLogixExclusionsUpdate{
		ExclusionMode:          nmeapi.NewOptNilFsLogixLocalAdminExclusionMode(nmeapi.FsLogixLocalAdminExclusionMode(model.ExclusionMode.ValueString())),
		ExcludedDomainAccounts: optNilStringArray(ctx, model.ExcludedDomainAccounts, diags),
	}
}

func expandCloudCacheRegistry(ctx context.Context, value types.Object, diags *diag.Diagnostics) *nmeapi.FsLogixCloudCacheRegistrySettings {
	model, ok := expandObject[fsLogixCloudCacheRegistryModel](ctx, value, diags)
	if !ok {
		return nil
	}
	return &nmeapi.FsLogixCloudCacheRegistrySettings{
		Common:           optNilString(model.Common),
		ProfileContainer: optNilString(model.ProfileContainer),
		OfficeContainer:  optNilString(model.OfficeContainer),
	}
}

func expandCloudCacheRegistryUpdate(ctx context.Context, value types.Object, diags *diag.Diagnostics) *nmeapi.FsLogixCloudCacheRegistrySettingsUpdate {
	model, ok := expandObject[fsLogixCloudCacheRegistryModel](ctx, value, diags)
	if !ok {
		return nil
	}
	return &nmeapi.FsLogixCloudCacheRegistrySettingsUpdate{
		Common:           optNilString(model.Common),
		ProfileContainer: optNilString(model.ProfileContainer),
		OfficeContainer:  optNilString(model.OfficeContainer),
	}
}

func expandOptionalRegistry(ctx context.Context, value types.Object, diags *diag.Diagnostics) *nmeapi.FsLogixOptionalRegistrySettings {
	model, ok := expandObject[fsLogixOptionalRegistryModel](ctx, value, diags)
	if !ok {
		return nil
	}
	return &nmeapi.FsLogixOptionalRegistrySettings{
		RegistryOptionsMode: nmeapi.RegistryOptionsMode(model.RegistryOptionsMode.ValueString()),
		RegistryOptions:     optNilString(model.RegistryOptions),
	}
}

func expandOptionalRegistryUpdate(ctx context.Context, value types.Object, diags *diag.Diagnostics) *nmeapi.FsLogixOptionalRegistrySettingsUpdate {
	model, ok := expandObject[fsLogixOptionalRegistryModel](ctx, value, diags)
	if !ok {
		return nil
	}
	return &nmeapi.FsLogixOptionalRegistrySettingsUpdate{
		RegistryOptionsMode: nmeapi.NewOptNilRegistryOptionsMode(nmeapi.RegistryOptionsMode(model.RegistryOptionsMode.ValueString())),
		RegistryOptions:     optNilString(model.RegistryOptions),
	}
}

func flattenFSLogix(ctx context.Context, profile nmeapi.FsLogixParams, diags *diag.Diagnostics) fsLogixProfileModel {
	return fsLogixProfileModel{
		ID:                        types.StringValue(strconv.FormatInt(int64(profile.ID), 10)),
		Name:                      types.StringValue(profile.Name),
		CloudCache:                types.BoolValue(profile.Properties.CloudCache),
		PageBlobs:                 types.BoolValue(profile.Properties.PageBlobs),
		EntraIDKerberos:           types.BoolValue(profile.Properties.EntraIdKerberos),
		RedirectionsXML:           types.StringValue(profile.Properties.RedirectionsXml),
		Installer:                 flattenInstaller(profile.Properties.Installer),
		ProfileContainer:          flattenRegistry(ctx, profile.Properties.ProfileContainer, diags),
		OfficeContainer:           flattenRegistry(ctx, profile.Properties.OfficeContainer, diags),
		Exclusions:                flattenExclusions(ctx, profile.Properties.Exclusions, diags),
		CloudCacheRegistryOptions: flattenCloudCacheRegistry(ctx, optCloudCacheRegistrySettings(profile.Properties.CloudCacheRegistryOptions), diags),
		AppServiceRegistryOptions: flattenOptionalRegistry(ctx, optOptionalRegistrySettings(profile.Properties.AppServiceRegistryOptions), diags),
		LogRegistryOptions:        flattenOptionalRegistry(ctx, optOptionalRegistrySettings(profile.Properties.LogRegistryOptions), diags),
	}
}

func flattenInstaller(installer nmeapi.FsLogixInstaller) fsLogixInstallerModel {
	return fsLogixInstallerModel{
		Version:     types.StringValue(installer.Version),
		ForceUpdate: types.BoolValue(installer.ForceUpdate),
	}
}

func flattenRegistry(ctx context.Context, registry nmeapi.FsLogixRegistry, diags *diag.Diagnostics) fsLogixRegistryModel {
	return fsLogixRegistryModel{
		Locations: stringListValue(ctx, registry.Locations, diags),
		Options:   types.StringValue(registry.Options),
	}
}

func flattenExclusions(ctx context.Context, exclusions nmeapi.FsLogixExclusions, diags *diag.Diagnostics) fsLogixExclusionsModel {
	return fsLogixExclusionsModel{
		ExclusionMode:          types.StringValue(string(exclusions.ExclusionMode)),
		ExcludedDomainAccounts: stringListValue(ctx, stringArrayFromOptNil(exclusions.ExcludedDomainAccounts), diags),
	}
}

func flattenCloudCacheRegistry(ctx context.Context, settings *nmeapi.FsLogixCloudCacheRegistrySettings, diags *diag.Diagnostics) types.Object {
	if settings == nil {
		return types.ObjectNull(fsLogixCloudCacheRegistryAttrTypes())
	}
	return flattenObject(ctx, fsLogixCloudCacheRegistryAttrTypes(), &fsLogixCloudCacheRegistryModel{
		Common:           stringFromOptNil(settings.Common),
		ProfileContainer: stringFromOptNil(settings.ProfileContainer),
		OfficeContainer:  stringFromOptNil(settings.OfficeContainer),
	}, diags)
}

func flattenOptionalRegistry(ctx context.Context, settings *nmeapi.FsLogixOptionalRegistrySettings, diags *diag.Diagnostics) types.Object {
	if settings == nil {
		return types.ObjectNull(fsLogixOptionalRegistryAttrTypes())
	}
	return flattenObject(ctx, fsLogixOptionalRegistryAttrTypes(), &fsLogixOptionalRegistryModel{
		RegistryOptionsMode: types.StringValue(string(settings.RegistryOptionsMode)),
		RegistryOptions:     stringFromOptNil(settings.RegistryOptions),
	}, diags)
}

func optCloudCacheRegistrySettings(value nmeapi.OptNilFsLogixCloudCacheRegistrySettings) *nmeapi.FsLogixCloudCacheRegistrySettings {
	settings, ok := value.Get()
	if !ok {
		return nil
	}
	return &settings
}

func optOptionalRegistrySettings(value nmeapi.OptNilFsLogixOptionalRegistrySettings) *nmeapi.FsLogixOptionalRegistrySettings {
	settings, ok := value.Get()
	if !ok {
		return nil
	}
	return &settings
}

func fsLogixCloudCacheRegistryAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"common":            types.StringType,
		"profile_container": types.StringType,
		"office_container":  types.StringType,
	}
}

func fsLogixOptionalRegistryAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"registry_options_mode": types.StringType,
		"registry_options":      types.StringType,
	}
}
