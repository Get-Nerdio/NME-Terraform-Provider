package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	nmeapi "github.com/nerdio/terraform-provider-nme/internal/client/api"
)

// conversions.go is the single home for generic conversions between Terraform
// framework values and the generated API client. Resource files must reuse
// these helpers rather than defining their own per-resource variants.
//
// Naming convention:
//   - optNil<Kind>      : Terraform value -> API OptNil<Kind> (expand direction)
//   - <kind>FromOptNil  : API OptNil<Kind> -> Terraform value (flatten direction)
//   - expand*/flatten*  : generic nested-object / list (un)marshalling

// --- Scalar expand (Terraform -> API OptNil) ---

func optNilString(value types.String) nmeapi.OptNilString {
	if value.IsNull() || value.IsUnknown() {
		return nmeapi.OptNilString{}
	}
	return nmeapi.NewOptNilString(value.ValueString())
}

func optNilAutoScaleMethod(value types.String) nmeapi.OptNilAutoScaleMethod {
	if value.IsNull() || value.IsUnknown() {
		return nmeapi.OptNilAutoScaleMethod{}
	}
	return nmeapi.NewOptNilAutoScaleMethod(nmeapi.AutoScaleMethod(value.ValueString()))
}

func autoScaleMethodFromOptNil(value nmeapi.OptNilAutoScaleMethod) types.String {
	if method, ok := value.Get(); ok {
		return types.StringValue(string(method))
	}
	return types.StringNull()
}

func optNilScriptedActionFailureAction(value types.String) nmeapi.OptNilScriptedActionFailureAction {
	if value.IsNull() || value.IsUnknown() {
		return nmeapi.OptNilScriptedActionFailureAction{}
	}
	return nmeapi.NewOptNilScriptedActionFailureAction(nmeapi.ScriptedActionFailureAction(value.ValueString()))
}

func optNilBool(value types.Bool) nmeapi.OptNilBool {
	if value.IsNull() || value.IsUnknown() {
		return nmeapi.OptNilBool{}
	}
	return nmeapi.NewOptNilBool(value.ValueBool())
}

func optNilInt32(value types.Int64) nmeapi.OptNilInt32 {
	if value.IsNull() || value.IsUnknown() {
		return nmeapi.OptNilInt32{}
	}
	return nmeapi.NewOptNilInt32(int32(value.ValueInt64()))
}

func optNilStringArray(ctx context.Context, value types.List, diags *diag.Diagnostics) nmeapi.OptNilStringArray {
	if value.IsNull() || value.IsUnknown() {
		return nmeapi.OptNilStringArray{}
	}
	return nmeapi.NewOptNilStringArray(stringSlice(ctx, value, diags))
}

// --- Scalar flatten (API OptNil -> Terraform) ---

func stringFromOptNil(value nmeapi.OptNilString) types.String {
	if !value.IsSet() || value.IsNull() {
		return types.StringNull()
	}
	result, ok := value.Get()
	if !ok {
		return types.StringNull()
	}
	return types.StringValue(result)
}

func boolFromOptNil(value nmeapi.OptNilBool) types.Bool {
	if !value.IsSet() || value.IsNull() {
		return types.BoolNull()
	}
	result, ok := value.Get()
	if !ok {
		return types.BoolNull()
	}
	return types.BoolValue(result)
}

func int64FromOptNilInt32(value nmeapi.OptNilInt32) types.Int64 {
	if !value.IsSet() || value.IsNull() {
		return types.Int64Null()
	}
	result, ok := value.Get()
	if !ok {
		return types.Int64Null()
	}
	return types.Int64Value(int64(result))
}

// --- Pointer helpers ---

func ptr[T any](value T) *T {
	return &value
}

func boolPtrFromOptNil(value nmeapi.OptNilBool) *bool {
	result, ok := value.Get()
	if !ok {
		return nil
	}
	return &result
}

func stringPtrFromOptNil(value nmeapi.OptNilString) *string {
	if value.IsNull() {
		return nil
	}
	result, ok := value.Get()
	if !ok {
		return nil
	}
	return &result
}

// --- List <-> slice ---

// stringSlice decodes a Terraform string list into []string (nil when unset).
func stringSlice(ctx context.Context, value types.List, diags *diag.Diagnostics) []string {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}
	var result []string
	diags.Append(value.ElementsAs(ctx, &result, false)...)
	return result
}

// stringListValue builds a (never-null) Terraform string list from a slice.
func stringListValue(ctx context.Context, values []string, diags *diag.Diagnostics) types.List {
	if values == nil {
		values = []string{}
	}
	value, listDiags := types.ListValueFrom(ctx, types.StringType, values)
	diags.Append(listDiags...)
	return value
}

func stringArrayFromOptNil(value nmeapi.OptNilStringArray) []string {
	result, ok := value.Get()
	if !ok {
		return nil
	}
	return result
}

// --- Generic nested-object / list (un)marshalling ---

// expandObject decodes an optional single-nested block into a typed model.
// ok is false when the object is null or unknown (i.e. the block was omitted).
func expandObject[T any](ctx context.Context, obj types.Object, diags *diag.Diagnostics) (T, bool) {
	var model T
	if obj.IsNull() || obj.IsUnknown() {
		return model, false
	}
	diags.Append(obj.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	if diags.HasError() {
		return model, false
	}
	return model, true
}

// expandList decodes a nested-object list into a typed slice (nil when unset).
func expandList[T any](ctx context.Context, list types.List, diags *diag.Diagnostics) []T {
	if list.IsNull() || list.IsUnknown() {
		return nil
	}
	var result []T
	diags.Append(list.ElementsAs(ctx, &result, false)...)
	return result
}

// flattenObject builds a types.Object from a model, or ObjectNull when m is nil.
// Use this when the API faithfully round-trips the block; use flattenObjectMerge
// instead when the API does not return all written fields.
func flattenObject[T any](ctx context.Context, attrTypes map[string]attr.Type, m *T, diags *diag.Diagnostics) types.Object {
	if m == nil {
		return types.ObjectNull(attrTypes)
	}
	value, objectDiags := types.ObjectValueFrom(ctx, attrTypes, *m)
	diags.Append(objectDiags...)
	if objectDiags.HasError() {
		return types.ObjectNull(attrTypes)
	}
	return value
}

// flattenObjectMerge overlays API values onto the prior (plan/state) object.
// It is for resources whose API round-trip is lossy: a block the user never
// declared (prior null/unknown) stays null, and for a declared block the prior
// values are decoded and the overlay callback merges in whatever the API
// returned, preserving fields the API omits. Resources with a faithful
// round-trip should use flattenObject instead.
func flattenObjectMerge[T any](ctx context.Context, attrTypes map[string]attr.Type, prior types.Object, overlay func(*T), diags *diag.Diagnostics) types.Object {
	if prior.IsNull() || prior.IsUnknown() {
		return types.ObjectNull(attrTypes)
	}
	var model T
	diags.Append(prior.As(ctx, &model, basetypes.ObjectAsOptions{})...)
	overlay(&model)
	return flattenObject(ctx, attrTypes, &model, diags)
}
