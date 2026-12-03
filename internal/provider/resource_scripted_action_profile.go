package provider

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	nmeapi "github.com/nerdio/terraform-provider-nme/internal/client/api"
)

var _ resource.Resource = (*scriptedActionProfileResource)(nil)
var _ resource.ResourceWithConfigure = (*scriptedActionProfileResource)(nil)
var _ resource.ResourceWithConfigValidators = (*scriptedActionProfileResource)(nil)
var _ resource.ResourceWithImportState = (*scriptedActionProfileResource)(nil)

type scriptedActionProfileResource struct {
	client *nmeapi.Client
}

type scriptedActionProfileModel struct {
	ID             types.String `tfsdk:"id"`
	Name           types.String `tfsdk:"name"`
	Description    types.String `tfsdk:"description"`
	Configurations types.Object `tfsdk:"configurations"`
}

type scriptedActionProfileConfigurationsModel struct {
	OnVMCreate   types.Object `tfsdk:"on_vm_create"`
	OnHostCreate types.Object `tfsdk:"on_host_create"`
	OnStart      types.Object `tfsdk:"on_start"`
	OnStop       types.Object `tfsdk:"on_stop"`
	OnRemove     types.Object `tfsdk:"on_remove"`
}

type scriptedActionProfileConfigurationModel struct {
	ID                types.Int64  `tfsdk:"id"`
	Enabled           types.Bool   `tfsdk:"enabled"`
	ScriptedActions   types.List   `tfsdk:"scripted_actions"`
	ActiveDirectoryID types.Int64  `tfsdk:"active_directory_id"`
	OnFailure         types.String `tfsdk:"on_failure"`
}

type scriptedActionProfileOptionModel struct {
	Type        types.String `tfsdk:"type"`
	ID          types.Int64  `tfsdk:"id"`
	Params      types.Map    `tfsdk:"params"`
	GroupParams types.Map    `tfsdk:"group_params"`
}

func NewScriptedActionProfileResource() resource.Resource {
	return &scriptedActionProfileResource{}
}

func (r *scriptedActionProfileResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_scripted_action_profile"
}

func (r *scriptedActionProfileResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages an NME hostpool scripted action profile.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "NME hostpool scripted action profile ID. This is a database-generated identity and cannot be configured.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Hostpool scripted action profile name.",
			},
			"description": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Hostpool scripted action profile description.",
			},
			"configurations": scriptedActionProfileConfigurationsSchema(),
		},
	}
}

func (r *scriptedActionProfileResource) ConfigValidators(context.Context) []resource.ConfigValidator {
	return []resource.ConfigValidator{scriptedActionProfileConfigValidator{}}
}

type scriptedActionProfileConfigValidator struct{}

func (v scriptedActionProfileConfigValidator) Description(context.Context) string {
	return "Validates hostpool scripted action profile business rules."
}

func (v scriptedActionProfileConfigValidator) MarkdownDescription(context.Context) string {
	return "Validates hostpool scripted action profile business rules."
}

func (v scriptedActionProfileConfigValidator) ValidateResource(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var model scriptedActionProfileModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &model)...)
	if resp.Diagnostics.HasError() {
		return
	}

	validateScriptedActionProfileConfig(ctx, model, &resp.Diagnostics)
}

func scriptedActionProfileConfigurationsSchema() schema.SingleNestedAttribute {
	return schema.SingleNestedAttribute{
		Required:            true,
		MarkdownDescription: "Scripted action profile trigger configurations.",
		Attributes: map[string]schema.Attribute{
			"on_vm_create":   scriptedActionProfileConfigurationSchema("Scripted actions after host VM creation or re-imaging."),
			"on_host_create": scriptedActionProfileConfigurationSchema("Scripted actions after AVD host creation or re-imaging."),
			"on_start":       scriptedActionProfileConfigurationSchema("Scripted actions after host start."),
			"on_stop":        scriptedActionProfileConfigurationSchema("Scripted actions before host stop."),
			"on_remove":      scriptedActionProfileConfigurationSchema("Scripted actions before host removal or re-imaging."),
		},
	}
}

func scriptedActionProfileConfigurationSchema(description string) schema.SingleNestedAttribute {
	return schema.SingleNestedAttribute{
		Required:            true,
		MarkdownDescription: description,
		Attributes: map[string]schema.Attribute{
			"id": schema.Int64Attribute{
				Computed:            true,
				MarkdownDescription: "NME hostpool scripted action profile configuration ID. This is a database-generated identity and cannot be configured.",
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.UseStateForUnknown(),
				},
			},
			"enabled": schema.BoolAttribute{
				Required:            true,
				MarkdownDescription: "Whether scripted actions are enabled for this trigger.",
			},
			"on_failure": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Failure policy: None, DrainMode, or DrainModeAndRestrictAutoscale.",
				Validators: []validator.String{
					stringvalidator.OneOf(string(nmeapi.ScriptedActionFailureActionNone), string(nmeapi.ScriptedActionFailureActionDrainMode), string(nmeapi.ScriptedActionFailureActionDrainModeAndRestrictAutoscale)),
				},
			},
			"active_directory_id": schema.Int64Attribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "NME Active Directory configuration ID for this trigger.",
				Validators: []validator.Int64{
					int64validator.AtLeast(1),
				},
			},
			"scripted_actions": scriptedActionProfileOptionsSchema(),
		},
	}
}

func scriptedActionProfileOptionsSchema() schema.ListNestedAttribute {
	return schema.ListNestedAttribute{
		Required:            true,
		MarkdownDescription: "Scripted actions or scripted action groups assigned to this trigger.",
		NestedObject: schema.NestedAttributeObject{
			Attributes: map[string]schema.Attribute{
				"type": schema.StringAttribute{
					Required:            true,
					MarkdownDescription: "Referenced scripted action option type.",
					Validators: []validator.String{
						stringvalidator.OneOf(string(nmeapi.ScriptedActionOptionTypeAction), string(nmeapi.ScriptedActionOptionTypeGroup)),
					},
				},
				"id": schema.Int64Attribute{
					Required:            true,
					MarkdownDescription: "ID of the existing scripted action or scripted action group to assign to this trigger.",
					Validators: []validator.Int64{
						int64validator.AtLeast(1),
					},
				},
				"params": schema.MapNestedAttribute{
					Optional:            true,
					Computed:            true,
					MarkdownDescription: "Parameter values keyed by parameter name for an assigned scripted action.",
					NestedObject: schema.NestedAttributeObject{
						Attributes: scriptedActionParamValueResourceSchema(),
					},
				},
				"group_params": schema.MapAttribute{
					Optional:            true,
					Computed:            true,
					ElementType:         scriptedActionProfileGroupParamsElemType(),
					MarkdownDescription: "Parameter values keyed by scripted action group item and parameter name for an assigned scripted action group.",
				},
			},
		},
	}
}

func (r *scriptedActionProfileResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *scriptedActionProfileResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan scriptedActionProfileModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	input := expandScriptedActionProfileCreate(ctx, plan, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	created, err := r.client.NmeHostPoolScriptedActionProfileNew(ctx, input)
	if err != nil {
		resp.Diagnostics.AddError("Unable to create hostpool scripted action profile", generatedClientErrorDetail(err))
		return
	}
	if err := waitGeneratedHostPoolScriptedActionProfileJob(ctx, r.client, created); err != nil {
		resp.Diagnostics.AddError("Unable to wait for hostpool scripted action profile creation", err.Error())
		return
	}

	profile, err := scriptedActionProfileFromResponseOrLookup(ctx, r.client, created, plan.Name.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Unable to read hostpool scripted action profile after creation", generatedClientErrorDetail(err))
		return
	}

	state := flattenScriptedActionProfile(ctx, *profile, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *scriptedActionProfileResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state scriptedActionProfileModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id, err := parseGeneratedInt32ID(state.ID, "hostpool scripted action profile")
	if err != nil {
		resp.Diagnostics.AddError("Invalid hostpool scripted action profile ID", err.Error())
		return
	}

	profile, err := getGeneratedHostPoolScriptedActionProfileByID(ctx, r.client, id)
	if errors.Is(err, errNMEObjectNotFound) || isGeneratedNotFoundError(err) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Unable to read hostpool scripted action profile", generatedClientErrorDetail(err))
		return
	}

	newState := flattenScriptedActionProfile(ctx, *profile, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &newState)...)
}

func (r *scriptedActionProfileResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan scriptedActionProfileModel
	var state scriptedActionProfileModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id, err := parseGeneratedInt32ID(state.ID, "hostpool scripted action profile")
	if err != nil {
		resp.Diagnostics.AddError("Invalid hostpool scripted action profile ID", err.Error())
		return
	}

	input := expandScriptedActionProfileUpdate(ctx, plan, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	updated, err := r.client.NmeHostPoolScriptedActionProfileUpdate(ctx, input, nmeapi.NmeHostPoolScriptedActionProfileUpdateParams{ID: id})
	if err != nil {
		resp.Diagnostics.AddError("Unable to update hostpool scripted action profile", generatedClientErrorDetail(err))
		return
	}
	if err := waitGeneratedHostPoolScriptedActionProfileJob(ctx, r.client, updated); err != nil {
		resp.Diagnostics.AddError("Unable to wait for hostpool scripted action profile update", err.Error())
		return
	}

	profile, err := getGeneratedHostPoolScriptedActionProfileByID(ctx, r.client, id)
	if err != nil {
		resp.Diagnostics.AddError("Unable to read hostpool scripted action profile after update", generatedClientErrorDetail(err))
		return
	}

	newState := flattenScriptedActionProfile(ctx, *profile, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &newState)...)
}

func (r *scriptedActionProfileResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state scriptedActionProfileModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id, err := parseGeneratedInt32ID(state.ID, "hostpool scripted action profile")
	if err != nil {
		resp.Diagnostics.AddError("Invalid hostpool scripted action profile ID", err.Error())
		return
	}

	deleted, err := r.client.NmeHostPoolScriptedActionProfileRemove(ctx, nmeapi.NmeHostPoolScriptedActionProfileRemoveParams{ID: id})
	if isGeneratedNotFoundError(err) {
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Unable to delete hostpool scripted action profile", generatedClientErrorDetail(err))
		return
	}
	if err := waitGeneratedJob(ctx, r.client, deleted); err != nil {
		resp.Diagnostics.AddError("Unable to wait for hostpool scripted action profile deletion", err.Error())
	}
}

func (r *scriptedActionProfileResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
}

func validateScriptedActionProfileConfig(ctx context.Context, model scriptedActionProfileModel, diags *diag.Diagnostics) {
	if !model.Name.IsNull() && !model.Name.IsUnknown() && strings.TrimSpace(model.Name.ValueString()) == "" {
		diags.AddAttributeError(path.Root("name"), "Invalid hostpool scripted action profile name", "Hostpool scripted action profile name cannot be empty")
	}

	configs, ok := expandObject[scriptedActionProfileConfigurationsModel](ctx, model.Configurations, diags)
	if !ok {
		return
	}

	validateScriptedActionProfileTrigger(ctx, configs.OnVMCreate, path.Root("configurations").AtName("on_vm_create"), diags)
	validateScriptedActionProfileTrigger(ctx, configs.OnHostCreate, path.Root("configurations").AtName("on_host_create"), diags)
	validateScriptedActionProfileTrigger(ctx, configs.OnStart, path.Root("configurations").AtName("on_start"), diags)
	validateScriptedActionProfileTrigger(ctx, configs.OnStop, path.Root("configurations").AtName("on_stop"), diags)
	validateScriptedActionProfileTrigger(ctx, configs.OnRemove, path.Root("configurations").AtName("on_remove"), diags)
}

func validateScriptedActionProfileTrigger(ctx context.Context, value types.Object, triggerPath path.Path, diags *diag.Diagnostics) {
	config, ok := expandObject[scriptedActionProfileConfigurationModel](ctx, value, diags)
	if !ok || config.Enabled.IsNull() || config.Enabled.IsUnknown() || !config.Enabled.ValueBool() {
		return
	}
	if config.ScriptedActions.IsNull() || config.ScriptedActions.IsUnknown() {
		return
	}
	if len(config.ScriptedActions.Elements()) == 0 {
		diags.AddAttributeError(triggerPath.AtName("scripted_actions"), "Missing scripted actions", "At least one scripted action must be added when a trigger is enabled.")
	}

	validateScriptedActionProfileOptions(ctx, config.ScriptedActions, triggerPath.AtName("scripted_actions"), diags)
}

func validateScriptedActionProfileOptions(ctx context.Context, value types.List, optionsPath path.Path, diags *diag.Diagnostics) {
	options := expandList[scriptedActionProfileOptionModel](ctx, value, diags)
	if diags.HasError() {
		return
	}

	for index, option := range options {
		if option.Type.IsNull() || option.Type.IsUnknown() {
			continue
		}

		switch nmeapi.ScriptedActionOptionType(option.Type.ValueString()) {
		case nmeapi.ScriptedActionOptionTypeAction:
			if isNonEmptyMap(option.GroupParams) {
				diags.AddAttributeError(optionsPath.AtListIndex(index).AtName("group_params"), "Invalid scripted action option parameters", "Scripted actions cannot have 'GroupParams' specified. Use 'Params' instead")
			}
		case nmeapi.ScriptedActionOptionTypeGroup:
			if isNonEmptyMap(option.Params) {
				diags.AddAttributeError(optionsPath.AtListIndex(index).AtName("params"), "Invalid scripted action option parameters", "Scripted actions groups cannot have 'Params' specified. Use 'GroupParams' instead")
			}
		}
	}
}

func isNonEmptyMap(value types.Map) bool {
	return !value.IsNull() && !value.IsUnknown() && len(value.Elements()) > 0
}

func expandScriptedActionProfileCreate(ctx context.Context, model scriptedActionProfileModel, diags *diag.Diagnostics) *nmeapi.HostPoolScriptedActionProfileCreate {
	configs, _ := expandObject[scriptedActionProfileConfigurationsModel](ctx, model.Configurations, diags)
	return &nmeapi.HostPoolScriptedActionProfileCreate{
		Name:           model.Name.ValueString(),
		Description:    optNilString(model.Description),
		Configurations: expandScriptedActionProfileConfigurationsCreate(ctx, configs, diags),
	}
}

func expandScriptedActionProfileUpdate(ctx context.Context, model scriptedActionProfileModel, diags *diag.Diagnostics) *nmeapi.HostPoolScriptedActionProfileUpdate {
	configs, _ := expandObject[scriptedActionProfileConfigurationsModel](ctx, model.Configurations, diags)
	return &nmeapi.HostPoolScriptedActionProfileUpdate{
		Name:           optNilString(model.Name),
		Description:    optNilString(model.Description),
		Configurations: nmeapi.NewOptNilHostPoolScriptedActionProfileConfigurationsUpdate(expandScriptedActionProfileConfigurationsUpdate(ctx, configs, diags)),
	}
}

func expandScriptedActionProfileConfigurationsCreate(ctx context.Context, model scriptedActionProfileConfigurationsModel, diags *diag.Diagnostics) nmeapi.HostPoolScriptedActionProfileConfigurationsCreate {
	return nmeapi.HostPoolScriptedActionProfileConfigurationsCreate{
		OnVmCreate:   expandScriptedActionProfileConfigurationCreate(ctx, model.OnVMCreate, diags),
		OnHostCreate: expandScriptedActionProfileConfigurationCreate(ctx, model.OnHostCreate, diags),
		OnStart:      expandScriptedActionProfileConfigurationCreate(ctx, model.OnStart, diags),
		OnStop:       expandScriptedActionProfileConfigurationCreate(ctx, model.OnStop, diags),
		OnRemove:     expandScriptedActionProfileConfigurationCreate(ctx, model.OnRemove, diags),
	}
}

func expandScriptedActionProfileConfigurationsUpdate(ctx context.Context, model scriptedActionProfileConfigurationsModel, diags *diag.Diagnostics) nmeapi.HostPoolScriptedActionProfileConfigurationsUpdate {
	return nmeapi.HostPoolScriptedActionProfileConfigurationsUpdate{
		OnVmCreate:   nmeapi.NewOptNilHostPoolScriptedActionProfileConfigurationUpdate(expandScriptedActionProfileConfigurationUpdate(ctx, model.OnVMCreate, diags)),
		OnHostCreate: nmeapi.NewOptNilHostPoolScriptedActionProfileConfigurationUpdate(expandScriptedActionProfileConfigurationUpdate(ctx, model.OnHostCreate, diags)),
		OnStart:      nmeapi.NewOptNilHostPoolScriptedActionProfileConfigurationUpdate(expandScriptedActionProfileConfigurationUpdate(ctx, model.OnStart, diags)),
		OnStop:       nmeapi.NewOptNilHostPoolScriptedActionProfileConfigurationUpdate(expandScriptedActionProfileConfigurationUpdate(ctx, model.OnStop, diags)),
		OnRemove:     nmeapi.NewOptNilHostPoolScriptedActionProfileConfigurationUpdate(expandScriptedActionProfileConfigurationUpdate(ctx, model.OnRemove, diags)),
	}
}

func expandScriptedActionProfileConfigurationCreate(ctx context.Context, value types.Object, diags *diag.Diagnostics) nmeapi.HostPoolScriptedActionProfileConfigurationCreate {
	model, _ := expandObject[scriptedActionProfileConfigurationModel](ctx, value, diags)
	return nmeapi.HostPoolScriptedActionProfileConfigurationCreate{
		OnFailure:         optNilScriptedActionFailureAction(model.OnFailure),
		Enabled:           model.Enabled.ValueBool(),
		ScriptedActions:   expandScriptedActionProfileOptions(ctx, model.ScriptedActions, diags),
		ActiveDirectoryId: optNilInt32(model.ActiveDirectoryID),
	}
}

func expandScriptedActionProfileConfigurationUpdate(ctx context.Context, value types.Object, diags *diag.Diagnostics) nmeapi.HostPoolScriptedActionProfileConfigurationUpdate {
	model, _ := expandObject[scriptedActionProfileConfigurationModel](ctx, value, diags)
	return nmeapi.HostPoolScriptedActionProfileConfigurationUpdate{
		OnFailure:         optNilScriptedActionFailureAction(model.OnFailure),
		Enabled:           optNilBool(model.Enabled),
		ScriptedActions:   nmeapi.NewOptNilScriptedActionOptionArray(expandScriptedActionProfileOptions(ctx, model.ScriptedActions, diags)),
		ActiveDirectoryId: optNilInt32(model.ActiveDirectoryID),
	}
}

func expandScriptedActionProfileOptions(ctx context.Context, value types.List, diags *diag.Diagnostics) []nmeapi.ScriptedActionOption {
	items := expandList[scriptedActionProfileOptionModel](ctx, value, diags)
	result := make([]nmeapi.ScriptedActionOption, 0, len(items))
	for _, item := range items {
		result = append(result, nmeapi.ScriptedActionOption{
			Type:        nmeapi.ScriptedActionOptionType(item.Type.ValueString()),
			ID:          int32(item.ID.ValueInt64()),
			Params:      nmeapi.ScriptedActionOptionParams(expandScriptedActionParamValueMap(ctx, item.Params, diags)),
			GroupParams: expandScriptedActionProfileOptionGroupParams(ctx, item.GroupParams, diags),
		})
	}
	return result
}

func expandScriptedActionProfileOptionGroupParams(ctx context.Context, value types.Map, diags *diag.Diagnostics) nmeapi.ScriptedActionOptionGroupParams {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}

	var groups map[string]types.Map
	diags.Append(value.ElementsAs(ctx, &groups, false)...)
	if diags.HasError() {
		return nil
	}

	result := make(nmeapi.ScriptedActionOptionGroupParams, len(groups))
	for key, params := range groups {
		result[key] = nmeapi.ScriptedActionOptionGroupParamsItem(expandScriptedActionParamValueMap(ctx, params, diags))
	}
	return result
}

func flattenScriptedActionProfile(ctx context.Context, profile nmeapi.HostPoolScriptedActionProfile, diags *diag.Diagnostics) scriptedActionProfileModel {
	return scriptedActionProfileModel{
		ID:             types.StringValue(strconv.FormatInt(int64(profile.ID), 10)),
		Name:           types.StringValue(strings.TrimSpace(profile.Name)),
		Description:    stringFromOptNil(profile.Description),
		Configurations: flattenScriptedActionProfileConfigurations(ctx, profile.Configurations, diags),
	}
}

func flattenScriptedActionProfileConfigurations(ctx context.Context, configs nmeapi.HostPoolScriptedActionProfileConfigurations, diags *diag.Diagnostics) types.Object {
	model := scriptedActionProfileConfigurationsModel{
		OnVMCreate:   flattenScriptedActionProfileConfiguration(ctx, configs.OnVmCreate, diags),
		OnHostCreate: flattenScriptedActionProfileConfiguration(ctx, configs.OnHostCreate, diags),
		OnStart:      flattenScriptedActionProfileConfiguration(ctx, configs.OnStart, diags),
		OnStop:       flattenScriptedActionProfileConfiguration(ctx, configs.OnStop, diags),
		OnRemove:     flattenScriptedActionProfileConfiguration(ctx, configs.OnRemove, diags),
	}
	return flattenObject(ctx, scriptedActionProfileConfigurationsAttrTypes(), &model, diags)
}

func flattenScriptedActionProfileConfiguration(ctx context.Context, config nmeapi.HostPoolScriptedActionProfileConfiguration, diags *diag.Diagnostics) types.Object {
	model := scriptedActionProfileConfigurationModel{
		OnFailure:         types.StringValue(string(config.OnFailure)),
		ID:                types.Int64Value(int64(config.ID)),
		Enabled:           types.BoolValue(config.Enabled),
		ScriptedActions:   flattenScriptedActionProfileOptions(ctx, config.ScriptedActions, diags),
		ActiveDirectoryID: int64FromOptNilInt32(config.ActiveDirectoryId),
	}
	return flattenObject(ctx, scriptedActionProfileConfigurationAttrTypes(), &model, diags)
}

func flattenScriptedActionProfileOptions(ctx context.Context, options []nmeapi.ScriptedActionOption, diags *diag.Diagnostics) types.List {
	models := make([]scriptedActionProfileOptionModel, 0, len(options))
	for _, option := range options {
		models = append(models, scriptedActionProfileOptionModel{
			Type:        types.StringValue(string(option.Type)),
			ID:          types.Int64Value(int64(option.ID)),
			Params:      flattenScriptedActionParamValueMap(ctx, map[string]nmeapi.ScriptedActionParamValue(option.Params), diags),
			GroupParams: flattenScriptedActionProfileOptionGroupParams(ctx, option.GroupParams, diags),
		})
	}

	value, listDiags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: scriptedActionProfileOptionAttrTypes()}, models)
	diags.Append(listDiags...)
	if listDiags.HasError() {
		return types.ListNull(types.ObjectType{AttrTypes: scriptedActionProfileOptionAttrTypes()})
	}
	return value
}

func flattenScriptedActionProfileOptionGroupParams(ctx context.Context, groups nmeapi.ScriptedActionOptionGroupParams, diags *diag.Diagnostics) types.Map {
	if groups == nil {
		groups = nmeapi.ScriptedActionOptionGroupParams{}
	}

	models := make(map[string]types.Map, len(groups))
	for key, params := range groups {
		models[key] = flattenScriptedActionParamValueMap(ctx, map[string]nmeapi.ScriptedActionParamValue(params), diags)
	}

	value, mapDiags := types.MapValueFrom(ctx, scriptedActionProfileGroupParamsElemType(), models)
	diags.Append(mapDiags...)
	if mapDiags.HasError() {
		return types.MapNull(scriptedActionProfileGroupParamsElemType())
	}
	return value
}

func scriptedActionProfileFromResponseOrLookup(ctx context.Context, client *nmeapi.Client, response *nmeapi.ResponseWithJobAndHostPoolScriptedActionProfile, name string) (*nmeapi.HostPoolScriptedActionProfile, error) {
	if response != nil {
		if payload, ok := response.Payload.Get(); ok {
			return &payload, nil
		}
	}
	return getGeneratedHostPoolScriptedActionProfileByName(ctx, client, strings.TrimSpace(name))
}

func scriptedActionProfileConfigurationsAttrTypes() map[string]attr.Type {
	configType := types.ObjectType{AttrTypes: scriptedActionProfileConfigurationAttrTypes()}
	return map[string]attr.Type{
		"on_vm_create":   configType,
		"on_host_create": configType,
		"on_start":       configType,
		"on_stop":        configType,
		"on_remove":      configType,
	}
}

func scriptedActionProfileConfigurationAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"on_failure":          types.StringType,
		"id":                  types.Int64Type,
		"enabled":             types.BoolType,
		"scripted_actions":    types.ListType{ElemType: types.ObjectType{AttrTypes: scriptedActionProfileOptionAttrTypes()}},
		"active_directory_id": types.Int64Type,
	}
}

func scriptedActionProfileOptionAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"type":         types.StringType,
		"id":           types.Int64Type,
		"params":       types.MapType{ElemType: types.ObjectType{AttrTypes: scriptedActionParamValueAttrTypes()}},
		"group_params": types.MapType{ElemType: scriptedActionProfileGroupParamsElemType()},
	}
}

func scriptedActionProfileGroupParamsElemType() attr.Type {
	return types.MapType{ElemType: types.ObjectType{AttrTypes: scriptedActionParamValueAttrTypes()}}
}
