package provider

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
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

var _ resource.Resource = (*scriptedActionGroupResource)(nil)
var _ resource.ResourceWithConfigure = (*scriptedActionGroupResource)(nil)
var _ resource.ResourceWithConfigValidators = (*scriptedActionGroupResource)(nil)
var _ resource.ResourceWithImportState = (*scriptedActionGroupResource)(nil)

type scriptedActionGroupResource struct {
	client *nmeapi.Client
}

type scriptedActionGroupModel struct {
	ID              types.String `tfsdk:"id"`
	Name            types.String `tfsdk:"name"`
	Description     types.String `tfsdk:"description"`
	Tags            types.List   `tfsdk:"tags"`
	ScriptedActions types.List   `tfsdk:"scripted_actions"`
}

type scriptedActionGroupItemModel struct {
	ID               types.Int64 `tfsdk:"id"`
	ScriptedActionID types.Int64 `tfsdk:"scripted_action_id"`
	DefaultParams    types.Map   `tfsdk:"default_params"`
}

type scriptedActionParamValueModel struct {
	Value types.String `tfsdk:"value"`
	Array types.List   `tfsdk:"array"`
}

func NewScriptedActionGroupResource() resource.Resource {
	return &scriptedActionGroupResource{}
}

func (r *scriptedActionGroupResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_scripted_action_group"
}

func (r *scriptedActionGroupResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages an NME scripted action group.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "NME scripted action group ID. This is a database-generated identity and cannot be configured.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Scripted action group name.",
			},
			"description": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Scripted action group description.",
			},
			"tags": schema.ListAttribute{
				Optional:            true,
				Computed:            true,
				ElementType:         types.StringType,
				MarkdownDescription: "Scripted action group tags.",
			},
			"scripted_actions": scriptedActionsGroupItemsSchema(),
		},
	}
}

func (r *scriptedActionGroupResource) ConfigValidators(context.Context) []resource.ConfigValidator {
	return []resource.ConfigValidator{scriptedActionGroupConfigValidator{}}
}

type scriptedActionGroupConfigValidator struct{}

func (v scriptedActionGroupConfigValidator) Description(context.Context) string {
	return "Validates scripted action group business rules."
}

func (v scriptedActionGroupConfigValidator) MarkdownDescription(context.Context) string {
	return "Validates scripted action group business rules."
}

func (v scriptedActionGroupConfigValidator) ValidateResource(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var model scriptedActionGroupModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &model)...)
	if resp.Diagnostics.HasError() {
		return
	}

	validateScriptedActionGroupConfig(model, &resp.Diagnostics)
}

func scriptedActionsGroupItemsSchema() schema.ListNestedAttribute {
	return schema.ListNestedAttribute{
		Required:            true,
		MarkdownDescription: "Scripted actions included in this group.",
		NestedObject: schema.NestedAttributeObject{
			Attributes: map[string]schema.Attribute{
				"id": schema.Int64Attribute{
					Computed:            true,
					MarkdownDescription: "NME scripted action group item ID. This is a database-generated identity and cannot be configured.",
					PlanModifiers: []planmodifier.Int64{
						int64planmodifier.UseStateForUnknown(),
					},
				},
				"scripted_action_id": schema.Int64Attribute{
					Required:            true,
					MarkdownDescription: "ID of the scripted action to include in the group. This can reference `nme_scripted_action.example.id` or `data.nme_scripted_action.example.id`.",
					Validators: []validator.Int64{
						int64validator.AtLeast(1),
					},
				},
				"default_params": schema.MapNestedAttribute{
					Optional:            true,
					Computed:            true,
					MarkdownDescription: "Default parameter values keyed by parameter name.",
					NestedObject: schema.NestedAttributeObject{
						Attributes: scriptedActionParamValueResourceSchema(),
					},
				},
			},
		},
	}
}

func scriptedActionParamValueResourceSchema() map[string]schema.Attribute {
	return map[string]schema.Attribute{
		"value": schema.StringAttribute{
			Optional:            true,
			Computed:            true,
			MarkdownDescription: "Default scalar parameter value.",
		},
		"array": schema.ListAttribute{
			Optional:            true,
			Computed:            true,
			ElementType:         types.StringType,
			MarkdownDescription: "Default array parameter value.",
		},
	}
}

func (r *scriptedActionGroupResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *scriptedActionGroupResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan scriptedActionGroupModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	input := expandScriptedActionsGroupCreate(ctx, plan, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	created, err := r.client.NmeScriptedActionsGroupNew(ctx, input)
	if err != nil {
		resp.Diagnostics.AddError("Unable to create scripted action group", generatedClientErrorDetail(err))
		return
	}
	if err := waitGeneratedScriptedActionsGroupJob(ctx, r.client, created); err != nil {
		resp.Diagnostics.AddError("Unable to wait for scripted action group creation", err.Error())
		return
	}

	group, err := scriptedActionsGroupFromResponseOrLookup(ctx, r.client, created, plan.Name.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Unable to read scripted action group after creation", generatedClientErrorDetail(err))
		return
	}

	state := flattenScriptedActionsGroup(ctx, *group, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *scriptedActionGroupResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state scriptedActionGroupModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id, err := parseGeneratedInt32ID(state.ID, "scripted action group")
	if err != nil {
		resp.Diagnostics.AddError("Invalid scripted action group ID", err.Error())
		return
	}

	group, err := getGeneratedScriptedActionsGroupByID(ctx, r.client, id)
	if errors.Is(err, errNMEObjectNotFound) || isGeneratedNotFoundError(err) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Unable to read scripted action group", generatedClientErrorDetail(err))
		return
	}

	newState := flattenScriptedActionsGroup(ctx, *group, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &newState)...)
}

func (r *scriptedActionGroupResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan scriptedActionGroupModel
	var state scriptedActionGroupModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id, err := parseGeneratedInt32ID(state.ID, "scripted action group")
	if err != nil {
		resp.Diagnostics.AddError("Invalid scripted action group ID", err.Error())
		return
	}

	input := expandScriptedActionsGroupUpdate(ctx, plan, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	updated, err := r.client.NmeScriptedActionsGroupUpdate(ctx, input, nmeapi.NmeScriptedActionsGroupUpdateParams{ID: id})
	if err != nil {
		resp.Diagnostics.AddError("Unable to update scripted action group", generatedClientErrorDetail(err))
		return
	}
	if err := waitGeneratedScriptedActionsGroupJob(ctx, r.client, updated); err != nil {
		resp.Diagnostics.AddError("Unable to wait for scripted action group update", err.Error())
		return
	}

	group, err := getGeneratedScriptedActionsGroupByID(ctx, r.client, id)
	if err != nil {
		resp.Diagnostics.AddError("Unable to read scripted action group after update", generatedClientErrorDetail(err))
		return
	}

	newState := flattenScriptedActionsGroup(ctx, *group, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &newState)...)
}

func (r *scriptedActionGroupResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state scriptedActionGroupModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id, err := parseGeneratedInt32ID(state.ID, "scripted action group")
	if err != nil {
		resp.Diagnostics.AddError("Invalid scripted action group ID", err.Error())
		return
	}

	deleted, err := r.client.NmeScriptedActionsGroupRemove(ctx, &nmeapi.ScriptedActionsGroupDelete{Force: false}, nmeapi.NmeScriptedActionsGroupRemoveParams{ID: id})
	if isGeneratedNotFoundError(err) {
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Unable to delete scripted action group", generatedClientErrorDetail(err))
		return
	}
	if err := waitGeneratedJob(ctx, r.client, deleted); err != nil {
		resp.Diagnostics.AddError("Unable to wait for scripted action group deletion", err.Error())
	}
}

func (r *scriptedActionGroupResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
}

func validateScriptedActionGroupConfig(model scriptedActionGroupModel, diags *diag.Diagnostics) {
	if !model.Name.IsNull() && !model.Name.IsUnknown() && strings.TrimSpace(model.Name.ValueString()) == "" {
		diags.AddAttributeError(path.Root("name"), "Invalid scripted action group name", "Scripted actions group name cannot be empty")
	}

	if model.ScriptedActions.IsNull() || model.ScriptedActions.IsUnknown() {
		return
	}

	if len(model.ScriptedActions.Elements()) == 0 {
		diags.AddAttributeError(path.Root("scripted_actions"), "Missing scripted actions", "At least one scripted action must be added")
	}
}

func expandScriptedActionsGroupCreate(ctx context.Context, model scriptedActionGroupModel, diags *diag.Diagnostics) *nmeapi.ScriptedActionsGroupCreate {
	return &nmeapi.ScriptedActionsGroupCreate{
		Name:            model.Name.ValueString(),
		Tags:            optNilStringArray(ctx, model.Tags, diags),
		Description:     optNilString(model.Description),
		ScriptedActions: expandScriptedActionsGroupItemCreates(ctx, model.ScriptedActions, diags),
	}
}

func expandScriptedActionsGroupUpdate(ctx context.Context, model scriptedActionGroupModel, diags *diag.Diagnostics) *nmeapi.ScriptedActionsGroupUpdate {
	return &nmeapi.ScriptedActionsGroupUpdate{
		Name:            optNilString(model.Name),
		Tags:            optNilStringArray(ctx, model.Tags, diags),
		Description:     optNilString(model.Description),
		ScriptedActions: nmeapi.NewOptNilScriptedActionsGroupItemUpdateArray(expandScriptedActionsGroupItemUpdates(ctx, model.ScriptedActions, diags)),
	}
}

func expandScriptedActionsGroupItemCreates(ctx context.Context, value types.List, diags *diag.Diagnostics) []nmeapi.ScriptedActionsGroupItemCreate {
	items := expandList[scriptedActionGroupItemModel](ctx, value, diags)
	result := make([]nmeapi.ScriptedActionsGroupItemCreate, 0, len(items))
	for _, item := range items {
		result = append(result, nmeapi.ScriptedActionsGroupItemCreate{
			ScriptedActionId: int32(item.ScriptedActionID.ValueInt64()),
			DefaultParams:    optNilScriptedActionsGroupItemCreateDefaultParams(ctx, item.DefaultParams, diags),
		})
	}
	return result
}

func expandScriptedActionsGroupItemUpdates(ctx context.Context, value types.List, diags *diag.Diagnostics) []nmeapi.ScriptedActionsGroupItemUpdate {
	items := expandList[scriptedActionGroupItemModel](ctx, value, diags)
	result := make([]nmeapi.ScriptedActionsGroupItemUpdate, 0, len(items))
	for _, item := range items {
		result = append(result, nmeapi.ScriptedActionsGroupItemUpdate{
			ID:               optNilInt32(item.ID),
			ScriptedActionId: int32(item.ScriptedActionID.ValueInt64()),
			DefaultParams:    optNilScriptedActionsGroupItemUpdateDefaultParams(ctx, item.DefaultParams, diags),
		})
	}
	return result
}

func flattenScriptedActionsGroup(ctx context.Context, group nmeapi.ScriptedActionsGroup, diags *diag.Diagnostics) scriptedActionGroupModel {
	items := make([]scriptedActionGroupItemModel, 0, len(group.ScriptedActions))
	for _, item := range group.ScriptedActions {
		items = append(items, scriptedActionGroupItemModel{
			ID:               types.Int64Value(int64(item.ID)),
			ScriptedActionID: types.Int64Value(int64(item.ScriptedActionId)),
			DefaultParams:    flattenScriptedActionParamValueMap(ctx, map[string]nmeapi.ScriptedActionParamValue(item.DefaultParams), diags),
		})
	}

	scriptedActions, listDiags := types.ListValueFrom(ctx, types.ObjectType{AttrTypes: scriptedActionGroupItemAttrTypes()}, items)
	diags.Append(listDiags...)

	return scriptedActionGroupModel{
		ID:              types.StringValue(strconv.FormatInt(int64(group.ID), 10)),
		Name:            types.StringValue(strings.TrimSpace(group.Name)),
		Description:     types.StringValue(group.Description),
		Tags:            stringListValue(ctx, group.Tags, diags),
		ScriptedActions: scriptedActions,
	}
}

func optNilScriptedActionsGroupItemCreateDefaultParams(ctx context.Context, value types.Map, diags *diag.Diagnostics) nmeapi.OptNilScriptedActionsGroupItemCreateDefaultParams {
	if value.IsNull() || value.IsUnknown() {
		return nmeapi.OptNilScriptedActionsGroupItemCreateDefaultParams{}
	}
	return nmeapi.NewOptNilScriptedActionsGroupItemCreateDefaultParams(nmeapi.ScriptedActionsGroupItemCreateDefaultParams(expandScriptedActionParamValueMap(ctx, value, diags)))
}

func optNilScriptedActionsGroupItemUpdateDefaultParams(ctx context.Context, value types.Map, diags *diag.Diagnostics) nmeapi.OptNilScriptedActionsGroupItemUpdateDefaultParams {
	if value.IsNull() || value.IsUnknown() {
		return nmeapi.OptNilScriptedActionsGroupItemUpdateDefaultParams{}
	}
	return nmeapi.NewOptNilScriptedActionsGroupItemUpdateDefaultParams(nmeapi.ScriptedActionsGroupItemUpdateDefaultParams(expandScriptedActionParamValueMap(ctx, value, diags)))
}

func expandScriptedActionParamValueMap(ctx context.Context, value types.Map, diags *diag.Diagnostics) map[string]nmeapi.ScriptedActionParamValue {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}

	var models map[string]scriptedActionParamValueModel
	diags.Append(value.ElementsAs(ctx, &models, false)...)
	if diags.HasError() {
		return nil
	}

	result := make(map[string]nmeapi.ScriptedActionParamValue, len(models))
	for key, model := range models {
		result[key] = nmeapi.ScriptedActionParamValue{
			Value: optNilString(model.Value),
			Array: optNilStringArray(ctx, model.Array, diags),
		}
	}
	return result
}

func flattenScriptedActionParamValueMap(ctx context.Context, params map[string]nmeapi.ScriptedActionParamValue, diags *diag.Diagnostics) types.Map {
	if params == nil {
		params = map[string]nmeapi.ScriptedActionParamValue{}
	}

	models := make(map[string]scriptedActionParamValueModel, len(params))
	for key, param := range params {
		models[key] = scriptedActionParamValueModel{
			Value: stringFromOptNil(param.Value),
			Array: stringListFromOptNilStringArray(ctx, param.Array, diags),
		}
	}

	value, mapDiags := types.MapValueFrom(ctx, types.ObjectType{AttrTypes: scriptedActionParamValueAttrTypes()}, models)
	diags.Append(mapDiags...)
	if mapDiags.HasError() {
		return types.MapNull(types.ObjectType{AttrTypes: scriptedActionParamValueAttrTypes()})
	}
	return value
}

func stringListFromOptNilStringArray(ctx context.Context, value nmeapi.OptNilStringArray, diags *diag.Diagnostics) types.List {
	if !value.IsSet() || value.IsNull() {
		return types.ListNull(types.StringType)
	}
	values, ok := value.Get()
	if !ok {
		return types.ListNull(types.StringType)
	}
	return stringListValue(ctx, values, diags)
}

func scriptedActionsGroupFromResponseOrLookup(ctx context.Context, client *nmeapi.Client, response *nmeapi.ResponseWithJobAndScriptedActionsGroup, name string) (*nmeapi.ScriptedActionsGroup, error) {
	if response != nil {
		if payload, ok := response.Payload.Get(); ok {
			return &payload, nil
		}
	}
	return getGeneratedScriptedActionsGroupByName(ctx, client, strings.TrimSpace(name))
}

func scriptedActionGroupItemAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"id":                 types.Int64Type,
		"scripted_action_id": types.Int64Type,
		"default_params":     types.MapType{ElemType: types.ObjectType{AttrTypes: scriptedActionParamValueAttrTypes()}},
	}
}

func scriptedActionParamValueAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"value": types.StringType,
		"array": types.ListType{ElemType: types.StringType},
	}
}
