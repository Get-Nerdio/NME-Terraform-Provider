package provider

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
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

var _ resource.Resource = (*scriptedActionResource)(nil)
var _ resource.ResourceWithConfigure = (*scriptedActionResource)(nil)
var _ resource.ResourceWithConfigValidators = (*scriptedActionResource)(nil)
var _ resource.ResourceWithImportState = (*scriptedActionResource)(nil)

const (
	scriptedActionExecutionTimeoutMin = 10
	scriptedActionExecutionTimeoutMax = 180
)

type scriptedActionResource struct {
	client *nmeapi.Client
}

type scriptedActionModel struct {
	ID                   types.String `tfsdk:"id"`
	Name                 types.String `tfsdk:"name"`
	Description          types.String `tfsdk:"description"`
	Script               types.String `tfsdk:"script"`
	ExecutionMode        types.String `tfsdk:"execution_mode"`
	ExecutionEnvironment types.String `tfsdk:"execution_environment"`
	ExecutionTimeout     types.Int64  `tfsdk:"execution_timeout"`
	Tags                 types.List   `tfsdk:"tags"`
}

func NewScriptedActionResource() resource.Resource {
	return &scriptedActionResource{}
}

func (r *scriptedActionResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_scripted_action"
}

func (r *scriptedActionResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages an NME scripted action.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "NME scripted action ID. This is a database-generated identity and cannot be configured.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Scripted action name.",
			},
			"description": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Scripted action description.",
			},
			"script": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Script content to run.",
			},
			"execution_mode": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Script execution mode.",
				Validators: []validator.String{
					stringvalidator.OneOf(string(nmeapi.ScriptExecutionModeCombined), string(nmeapi.ScriptExecutionModeIndividual), string(nmeapi.ScriptExecutionModeIndividualWithRestart)),
				},
			},
			"execution_environment": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Script execution environment.",
				Validators: []validator.String{
					stringvalidator.OneOf(string(nmeapi.ExecutionEnvironmentEnumCustomScript), string(nmeapi.ExecutionEnvironmentEnumAzureAutomation)),
				},
			},
			"execution_timeout": schema.Int64Attribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Script execution timeout.",
				Validators: []validator.Int64{
					int64validator.AtLeast(0),
				},
			},
			"tags": schema.ListAttribute{
				Optional:            true,
				Computed:            true,
				ElementType:         types.StringType,
				MarkdownDescription: "Scripted action tags.",
			},
		},
	}
}

func (r *scriptedActionResource) ConfigValidators(context.Context) []resource.ConfigValidator {
	return []resource.ConfigValidator{scriptedActionConfigValidator{}}
}

type scriptedActionConfigValidator struct{}

func (v scriptedActionConfigValidator) Description(context.Context) string {
	return "Validates scripted action business rules."
}

func (v scriptedActionConfigValidator) MarkdownDescription(context.Context) string {
	return "Validates scripted action business rules."
}

func (v scriptedActionConfigValidator) ValidateResource(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var model scriptedActionModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &model)...)
	if resp.Diagnostics.HasError() {
		return
	}

	validateScriptedActionConfig(model, &resp.Diagnostics)
}

func (r *scriptedActionResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *scriptedActionResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan scriptedActionModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	input := expandScriptedActionCreate(ctx, plan, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	created, err := r.client.NmeScriptedActionNew(ctx, input)
	if err != nil {
		resp.Diagnostics.AddError("Unable to create scripted action", generatedClientErrorDetail(err))
		return
	}
	if err := waitGeneratedScriptedActionJob(ctx, r.client, created); err != nil {
		resp.Diagnostics.AddError("Unable to wait for scripted action creation", err.Error())
		return
	}

	action, err := scriptedActionFromResponseOrLookup(ctx, r.client, created, plan.Name.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Unable to read scripted action after creation", generatedClientErrorDetail(err))
		return
	}

	state := flattenScriptedAction(ctx, *action, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *scriptedActionResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state scriptedActionModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id, err := parseGeneratedInt32ID(state.ID, "scripted action")
	if err != nil {
		resp.Diagnostics.AddError("Invalid scripted action ID", err.Error())
		return
	}

	action, err := getGeneratedScriptedActionByID(ctx, r.client, id)
	if errors.Is(err, errNMEObjectNotFound) || isGeneratedNotFoundError(err) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Unable to read scripted action", generatedClientErrorDetail(err))
		return
	}

	newState := flattenScriptedAction(ctx, *action, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &newState)...)
}

func (r *scriptedActionResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan scriptedActionModel
	var state scriptedActionModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id, err := parseGeneratedInt32ID(state.ID, "scripted action")
	if err != nil {
		resp.Diagnostics.AddError("Invalid scripted action ID", err.Error())
		return
	}

	input := expandScriptedActionUpdate(ctx, plan, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	updated, err := r.client.NmeScriptedActionUpdate(ctx, input, nmeapi.NmeScriptedActionUpdateParams{ID: id})
	if err != nil {
		resp.Diagnostics.AddError("Unable to update scripted action", generatedClientErrorDetail(err))
		return
	}
	if err := waitGeneratedScriptedActionJob(ctx, r.client, updated); err != nil {
		resp.Diagnostics.AddError("Unable to wait for scripted action update", err.Error())
		return
	}

	action, err := getGeneratedScriptedActionByID(ctx, r.client, id)
	if err != nil {
		resp.Diagnostics.AddError("Unable to read scripted action after update", generatedClientErrorDetail(err))
		return
	}

	newState := flattenScriptedAction(ctx, *action, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &newState)...)
}

func (r *scriptedActionResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state scriptedActionModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id, err := parseGeneratedInt32ID(state.ID, "scripted action")
	if err != nil {
		resp.Diagnostics.AddError("Invalid scripted action ID", err.Error())
		return
	}

	deleted, err := r.client.NmeScriptedActionRemove(ctx, &nmeapi.ScriptedActionDelete{Force: false}, nmeapi.NmeScriptedActionRemoveParams{ID: id})
	if isGeneratedNotFoundError(err) {
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Unable to delete scripted action", generatedClientErrorDetail(err))
		return
	}
	if err := waitGeneratedJob(ctx, r.client, deleted); err != nil {
		resp.Diagnostics.AddError("Unable to wait for scripted action deletion", err.Error())
	}
}

func (r *scriptedActionResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
}

func validateScriptedActionConfig(model scriptedActionModel, diags *diag.Diagnostics) {
	if !model.Name.IsNull() && !model.Name.IsUnknown() && strings.TrimSpace(model.Name.ValueString()) == "" {
		diags.AddAttributeError(path.Root("name"), "Invalid scripted action name", "Scripted action name cannot be empty")
	}

	if !model.Script.IsNull() && !model.Script.IsUnknown() && strings.TrimSpace(model.Script.ValueString()) == "" {
		diags.AddAttributeError(path.Root("script"), "Invalid scripted action script", "Scripted action script cannot be empty")
	}

	if model.ExecutionEnvironment.IsNull() || model.ExecutionEnvironment.IsUnknown() || model.ExecutionMode.IsNull() || model.ExecutionMode.IsUnknown() {
		return
	}

	executionEnvironment := model.ExecutionEnvironment.ValueString()
	executionMode := model.ExecutionMode.ValueString()
	if executionEnvironment == string(nmeapi.ExecutionEnvironmentEnumAzureAutomation) && executionMode == string(nmeapi.ScriptExecutionModeIndividualWithRestart) {
		diags.AddAttributeError(path.Root("execution_mode"), "Invalid execution mode", "Individual with restart execution mode is not applicable to Azure runbooks")
	}

	if model.ExecutionTimeout.IsNull() || model.ExecutionTimeout.IsUnknown() {
		return
	}

	if executionEnvironment != string(nmeapi.ExecutionEnvironmentEnumAzureAutomation) || executionMode != string(nmeapi.ScriptExecutionModeIndividual) {
		diags.AddAttributeError(path.Root("execution_timeout"), "Invalid execution timeout", "Execution timeout can be passed only for Azure RunBook scripted actions with Individual execution mode")
		return
	}

	executionTimeout := model.ExecutionTimeout.ValueInt64()
	if executionTimeout < scriptedActionExecutionTimeoutMin || executionTimeout > scriptedActionExecutionTimeoutMax {
		diags.AddAttributeError(path.Root("execution_timeout"), "Invalid execution timeout", fmt.Sprintf("Execution timeout should be between %d and %d minutes", scriptedActionExecutionTimeoutMin, scriptedActionExecutionTimeoutMax))
	}
}

func expandScriptedActionCreate(ctx context.Context, model scriptedActionModel, diags *diag.Diagnostics) *nmeapi.ScriptedActionCreate {
	return &nmeapi.ScriptedActionCreate{
		Name:                 model.Name.ValueString(),
		Script:               model.Script.ValueString(),
		ExecutionMode:        nmeapi.ScriptExecutionMode(model.ExecutionMode.ValueString()),
		ExecutionEnvironment: nmeapi.ExecutionEnvironmentEnum(model.ExecutionEnvironment.ValueString()),
		ExecutionTimeout:     optNilInt32(model.ExecutionTimeout),
		Tags:                 optNilStringArray(ctx, model.Tags, diags),
		Description:          optNilString(model.Description),
	}
}

func expandScriptedActionUpdate(ctx context.Context, model scriptedActionModel, diags *diag.Diagnostics) *nmeapi.ScriptedActionUpdate {
	return &nmeapi.ScriptedActionUpdate{
		Name:                 optNilString(model.Name),
		Script:               optNilString(model.Script),
		ExecutionMode:        optNilScriptExecutionMode(model.ExecutionMode),
		ExecutionEnvironment: optNilExecutionEnvironment(model.ExecutionEnvironment),
		ExecutionTimeout:     optNilInt32(model.ExecutionTimeout),
		Tags:                 optNilStringArray(ctx, model.Tags, diags),
		Description:          optNilString(model.Description),
	}
}

func flattenScriptedAction(ctx context.Context, action nmeapi.ScriptedAction, diags *diag.Diagnostics) scriptedActionModel {
	return scriptedActionModel{
		ID:                   types.StringValue(strconv.FormatInt(int64(action.ID), 10)),
		Name:                 types.StringValue(strings.TrimSpace(action.Name)),
		Description:          types.StringValue(action.Description),
		Script:               types.StringValue(action.Script),
		ExecutionMode:        types.StringValue(string(action.ExecutionMode)),
		ExecutionEnvironment: types.StringValue(string(action.ExecutionEnvironment)),
		ExecutionTimeout:     types.Int64Value(int64(action.ExecutionTimeout)),
		Tags:                 stringListValue(ctx, action.Tags, diags),
	}
}

func scriptedActionFromResponseOrLookup(ctx context.Context, client *nmeapi.Client, response *nmeapi.ResponseWithJobAndScriptedAction, name string) (*nmeapi.ScriptedAction, error) {
	if response != nil {
		if payload, ok := response.Payload.Get(); ok {
			return &payload, nil
		}
	}
	return getGeneratedScriptedActionByName(ctx, client, strings.TrimSpace(name))
}

func optNilScriptExecutionMode(value types.String) nmeapi.OptNilScriptExecutionMode {
	if value.IsNull() || value.IsUnknown() {
		return nmeapi.OptNilScriptExecutionMode{}
	}
	return nmeapi.NewOptNilScriptExecutionMode(nmeapi.ScriptExecutionMode(value.ValueString()))
}

func optNilExecutionEnvironment(value types.String) nmeapi.OptNilExecutionEnvironmentEnum {
	if value.IsNull() || value.IsUnknown() {
		return nmeapi.OptNilExecutionEnvironmentEnum{}
	}
	return nmeapi.NewOptNilExecutionEnvironmentEnum(nmeapi.ExecutionEnvironmentEnum(value.ValueString()))
}

func parseGeneratedInt32ID(value types.String, name string) (int32, error) {
	id, err := strconv.ParseInt(strings.TrimSpace(value.ValueString()), 10, 32)
	if err != nil {
		return 0, err
	}
	if id <= 0 {
		return 0, fmt.Errorf("%s ID must be a positive integer", name)
	}
	return int32(id), nil
}
