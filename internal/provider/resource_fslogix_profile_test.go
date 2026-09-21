package provider

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	nmeapi "github.com/nerdio/terraform-provider-nme/internal/client/api"
)

func TestFSLogixProfileResourceDoesNotExposeDefault(t *testing.T) {
	ctx := context.Background()
	r := NewFSLogixProfileResource()
	var resp resource.SchemaResponse
	r.Schema(ctx, resource.SchemaRequest{}, &resp)

	if _, ok := resp.Schema.Attributes["is_default"]; ok {
		t.Fatalf("FSLogix profile resource must not expose is_default")
	}
}

func TestExpandFSLogixCreateMapsTerraformModelToAPI(t *testing.T) {
	ctx := context.Background()
	model := sampleFSLogixModel(t)
	var diags diag.Diagnostics

	request := expandFSLogixCreate(ctx, model, &diags)
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %#v", diags)
	}

	if request.Name != "profile-a" {
		t.Fatalf("expected name profile-a, got %q", request.Name)
	}
	if request.IsDefault {
		t.Fatalf("expected normal FSLogix profile create to not set default")
	}
	if !request.Properties.CloudCache || !request.Properties.PageBlobs || !request.Properties.EntraIdKerberos {
		t.Fatalf("expected primitive booleans to map into properties: %#v", request.Properties)
	}
	if request.Properties.Exclusions.ExclusionMode != nmeapi.FsLogixLocalAdminExclusionModeAdmins {
		t.Fatalf("unexpected exclusion mode: %q", request.Properties.Exclusions.ExclusionMode)
	}
	appServiceRegistry, ok := request.Properties.AppServiceRegistryOptions.Get()
	if !ok || appServiceRegistry.RegistryOptionsMode != nmeapi.RegistryOptionsModeApply {
		t.Fatalf("expected app service registry options to map with Apply mode")
	}
	if got := request.Properties.ProfileContainer.Locations[0]; got != `\\storage.file.core.windows.net\profile` {
		t.Fatalf("unexpected profile location: %q", got)
	}
}

func TestExpandFSLogixUpdateSendsFullDesiredState(t *testing.T) {
	ctx := context.Background()
	model := sampleFSLogixModel(t)
	var diags diag.Diagnostics

	request := expandFSLogixUpdate(ctx, model, &diags)
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %#v", diags)
	}

	name, ok := request.Name.Get()
	if !ok || name != "profile-a" {
		t.Fatalf("expected update name to be populated")
	}
	if _, ok := request.IsDefault.Get(); ok {
		t.Fatalf("expected normal FSLogix profile update to omit isDefault")
	}
	properties, ok := request.Properties.Get()
	if !ok {
		t.Fatalf("expected update properties to include full desired nested state: %#v", request)
	}
	profileContainer, ok := properties.ProfileContainer.Get()
	if !ok {
		t.Fatalf("expected update profile container to be populated: %#v", properties)
	}
	if !profileContainer.Options.IsSet() {
		t.Fatalf("expected update properties to include full desired nested state: %#v", request)
	}
	appServiceRegistry, ok := properties.AppServiceRegistryOptions.Get()
	if !ok || !appServiceRegistry.RegistryOptionsMode.IsSet() {
		t.Fatalf("expected optional registry block to map when configured")
	}
}

func TestFlattenFSLogixMapsAPIResponseToTerraformModel(t *testing.T) {
	ctx := context.Background()
	var diags diag.Diagnostics
	profile := nmeapi.FsLogixParams{
		ID:        42,
		Name:      "profile-b",
		IsDefault: false,
		Properties: nmeapi.FsLogixProperties{
			Installer:        nmeapi.FsLogixInstaller{Version: "2.9", ForceUpdate: true},
			ProfileContainer: nmeapi.FsLogixRegistry{Locations: []string{`\\storage.file.core.windows.net\profile`}, Options: "profile-options"},
			OfficeContainer:  nmeapi.FsLogixRegistry{Locations: []string{}, Options: "office-options"},
			CloudCache:       true,
			PageBlobs:        false,
			EntraIdKerberos:  true,
			RedirectionsXml:  "<xml />",
			Exclusions: nmeapi.FsLogixExclusions{
				ExclusionMode:          nmeapi.FsLogixLocalAdminExclusionModeNone,
				ExcludedDomainAccounts: nmeapi.NewOptNilStringArray([]string{"CONTOSO\\breakglass"}),
			},
			CloudCacheRegistryOptions: nmeapi.NewOptNilFsLogixCloudCacheRegistrySettings(nmeapi.FsLogixCloudCacheRegistrySettings{
				Common:           nmeapi.NewOptNilString("common"),
				ProfileContainer: nmeapi.NewOptNilString("profile"),
				OfficeContainer:  nmeapi.NewOptNilString("office"),
			}),
			LogRegistryOptions: nmeapi.NewOptNilFsLogixOptionalRegistrySettings(nmeapi.FsLogixOptionalRegistrySettings{
				RegistryOptionsMode: nmeapi.RegistryOptionsModeNone,
				RegistryOptions:     nmeapi.NewOptNilString(""),
			}),
		},
	}

	state := flattenFSLogix(ctx, profile, &diags)
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %#v", diags)
	}

	if state.ID.ValueString() != "42" || state.Name.ValueString() != "profile-b" {
		t.Fatalf("unexpected flattened identity: id=%q name=%q", state.ID.ValueString(), state.Name.ValueString())
	}
	if state.Installer.Version.ValueString() != "2.9" || !state.Installer.ForceUpdate.ValueBool() {
		t.Fatalf("unexpected flattened installer: %#v", state.Installer)
	}
	locations := listStrings(t, state.ProfileContainer.Locations)
	if len(locations) != 1 || locations[0] != `\\storage.file.core.windows.net\profile` {
		t.Fatalf("unexpected flattened locations: %#v", locations)
	}
	if state.CloudCacheRegistryOptions.IsNull() {
		t.Fatalf("expected cloud cache registry options object to be non-null")
	}
	var cloudCache fsLogixCloudCacheRegistryModel
	decodeCloudCacheDiags := state.CloudCacheRegistryOptions.As(ctx, &cloudCache, basetypes.ObjectAsOptions{})
	if decodeCloudCacheDiags.HasError() {
		t.Fatalf("unexpected cloud cache decode diagnostics: %#v", decodeCloudCacheDiags)
	}
	if cloudCache.Common.ValueString() != "common" {
		t.Fatalf("expected cloud cache registry options to flatten")
	}
	if state.LogRegistryOptions.IsNull() {
		t.Fatalf("expected log registry options object to be non-null")
	}
	var logRegistry fsLogixOptionalRegistryModel
	decodeLogDiags := state.LogRegistryOptions.As(ctx, &logRegistry, basetypes.ObjectAsOptions{})
	if decodeLogDiags.HasError() {
		t.Fatalf("unexpected log registry decode diagnostics: %#v", decodeLogDiags)
	}
	if logRegistry.RegistryOptionsMode.ValueString() != string(nmeapi.RegistryOptionsModeNone) {
		t.Fatalf("expected log registry options to flatten")
	}
}

func TestFlattenFSLogixDataSourceIncludesDefaultState(t *testing.T) {
	ctx := context.Background()
	var diags diag.Diagnostics
	profile := sampleAPIFSLogixProfile()
	profile.IsDefault = true

	state := flattenFSLogixDataSource(ctx, profile, &diags)
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %#v", diags)
	}

	if state.ID.ValueString() != "42" || state.Name.ValueString() != "profile-b" {
		t.Fatalf("unexpected flattened identity: id=%q name=%q", state.ID.ValueString(), state.Name.ValueString())
	}
	if !state.IsDefault.ValueBool() {
		t.Fatalf("expected default state")
	}
}

func TestFlattenFSLogixDefaultProfileUsesSingletonID(t *testing.T) {
	state := flattenFSLogixDefaultProfile(sampleAPIFSLogixProfile())

	if state.ID.ValueString() != fsLogixDefaultProfileID {
		t.Fatalf("unexpected singleton id: %q", state.ID.ValueString())
	}
	if state.ProfileID.ValueString() != "42" {
		t.Fatalf("unexpected profile id: %q", state.ProfileID.ValueString())
	}
}

func TestFSLogixPropertiesUpdateFromAPIPreservesProperties(t *testing.T) {
	properties := fsLogixPropertiesUpdateFromAPI(sampleAPIFSLogixProfile().Properties)

	installer, ok := properties.Installer.Get()
	if !ok {
		t.Fatalf("expected installer to be populated")
	}
	version, ok := installer.Version.Get()
	if !ok || version != "2.9" {
		t.Fatalf("expected installer version to be preserved")
	}
	profileContainer, ok := properties.ProfileContainer.Get()
	if !ok {
		t.Fatalf("expected profile container to be populated")
	}
	locations, ok := profileContainer.Locations.Get()
	if !ok || len(locations) != 1 || locations[0] != `\\storage.file.core.windows.net\profile` {
		t.Fatalf("expected profile locations to be preserved: %#v", profileContainer.Locations)
	}
	cloudCache, ok := properties.CloudCache.Get()
	if !ok || !cloudCache {
		t.Fatalf("expected cloud cache to be preserved")
	}
	logRegistry, ok := properties.LogRegistryOptions.Get()
	if !ok || !logRegistry.RegistryOptionsMode.IsSet() {
		t.Fatalf("expected log registry options to be preserved")
	}
}

func sampleFSLogixModel(t *testing.T) fsLogixProfileModel {
	t.Helper()
	return fsLogixProfileModel{
		Name:             types.StringValue("profile-a"),
		CloudCache:       types.BoolValue(true),
		PageBlobs:        types.BoolValue(true),
		EntraIDKerberos:  types.BoolValue(true),
		RedirectionsXML:  types.StringValue("<xml />"),
		Installer:        fsLogixInstallerModel{Version: types.StringValue(""), ForceUpdate: types.BoolValue(false)},
		ProfileContainer: fsLogixRegistryModel{Locations: testList(t, []string{`\\storage.file.core.windows.net\profile`}), Options: types.StringValue("profile-options")},
		OfficeContainer:  fsLogixRegistryModel{Locations: testList(t, []string{}), Options: types.StringValue("office-options")},
		Exclusions: fsLogixExclusionsModel{
			ExclusionMode:          types.StringValue(string(nmeapi.FsLogixLocalAdminExclusionModeAdmins)),
			ExcludedDomainAccounts: testList(t, []string{"CONTOSO\\admin"}),
		},
		CloudCacheRegistryOptions: testObjectValue(t, fsLogixCloudCacheRegistryAttrTypes(), fsLogixCloudCacheRegistryModel{
			Common:           types.StringValue("common"),
			ProfileContainer: types.StringValue("profile"),
			OfficeContainer:  types.StringValue("office"),
		}),
		AppServiceRegistryOptions: testObjectValue(t, fsLogixOptionalRegistryAttrTypes(), fsLogixOptionalRegistryModel{
			RegistryOptionsMode: types.StringValue(string(nmeapi.RegistryOptionsModeApply)),
			RegistryOptions:     types.StringValue(`"CleanupInvalidSessions"=dword:1`),
		}),
		LogRegistryOptions: testObjectValue(t, fsLogixOptionalRegistryAttrTypes(), fsLogixOptionalRegistryModel{
			RegistryOptionsMode: types.StringValue(string(nmeapi.RegistryOptionsModeNone)),
			RegistryOptions:     types.StringValue(""),
		}),
	}
}

func sampleAPIFSLogixProfile() nmeapi.FsLogixParams {
	return nmeapi.FsLogixParams{
		ID:        42,
		Name:      "profile-b",
		IsDefault: false,
		Properties: nmeapi.FsLogixProperties{
			Installer:        nmeapi.FsLogixInstaller{Version: "2.9", ForceUpdate: true},
			ProfileContainer: nmeapi.FsLogixRegistry{Locations: []string{`\\storage.file.core.windows.net\profile`}, Options: "profile-options"},
			OfficeContainer:  nmeapi.FsLogixRegistry{Locations: []string{}, Options: "office-options"},
			CloudCache:       true,
			PageBlobs:        false,
			EntraIdKerberos:  true,
			RedirectionsXml:  "<xml />",
			Exclusions: nmeapi.FsLogixExclusions{
				ExclusionMode:          nmeapi.FsLogixLocalAdminExclusionModeNone,
				ExcludedDomainAccounts: nmeapi.NewOptNilStringArray([]string{"CONTOSO\\breakglass"}),
			},
			CloudCacheRegistryOptions: nmeapi.NewOptNilFsLogixCloudCacheRegistrySettings(nmeapi.FsLogixCloudCacheRegistrySettings{
				Common:           nmeapi.NewOptNilString("common"),
				ProfileContainer: nmeapi.NewOptNilString("profile"),
				OfficeContainer:  nmeapi.NewOptNilString("office"),
			}),
			LogRegistryOptions: nmeapi.NewOptNilFsLogixOptionalRegistrySettings(nmeapi.FsLogixOptionalRegistrySettings{
				RegistryOptionsMode: nmeapi.RegistryOptionsModeNone,
				RegistryOptions:     nmeapi.NewOptNilString(""),
			}),
		},
	}
}

func testList(t *testing.T, values []string) types.List {
	t.Helper()
	value, diags := types.ListValueFrom(context.Background(), types.StringType, values)
	if diags.HasError() {
		t.Fatalf("create list value diagnostics: %#v", diags)
	}
	return value
}

func listStrings(t *testing.T, value types.List) []string {
	t.Helper()
	var values []string
	diags := value.ElementsAs(context.Background(), &values, false)
	if diags.HasError() {
		t.Fatalf("read list diagnostics: %#v", diags)
	}
	return values
}

func testObjectValue[T any](t *testing.T, attrTypes map[string]attr.Type, value T) types.Object {
	t.Helper()
	object, diags := types.ObjectValueFrom(context.Background(), attrTypes, value)
	if diags.HasError() {
		t.Fatalf("create object value diagnostics: %#v", diags)
	}
	return object
}
