package provider

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	nmeapi "github.com/nerdio/terraform-provider-nme/internal/client/api"
)

func TestRDPProfileSchemaIDIsComputedOnly(t *testing.T) {
	ctx := context.Background()
	r := NewRDPProfileResource()
	var resp resource.SchemaResponse
	r.Schema(ctx, resource.SchemaRequest{}, &resp)

	idAttr, ok := resp.Schema.Attributes["id"].(schema.StringAttribute)
	if !ok {
		t.Fatalf("expected id to be StringAttribute")
	}
	if !idAttr.IsComputed() || idAttr.IsOptional() || idAttr.IsRequired() {
		t.Fatalf("expected id to be computed only")
	}

	nameAttr, ok := resp.Schema.Attributes["name"].(schema.StringAttribute)
	if !ok {
		t.Fatalf("expected name to be StringAttribute")
	}
	if !nameAttr.IsRequired() || nameAttr.IsComputed() || nameAttr.IsOptional() {
		t.Fatalf("expected name to be required only")
	}

	settingsAttr, ok := resp.Schema.Attributes["settings"].(schema.StringAttribute)
	if !ok {
		t.Fatalf("expected settings to be StringAttribute")
	}
	if !settingsAttr.IsRequired() || settingsAttr.IsComputed() || settingsAttr.IsOptional() {
		t.Fatalf("expected settings to be required only")
	}
}

func TestValidateRDPProfileConfig(t *testing.T) {
	tests := []struct {
		name        string
		model       rdpProfileModel
		expectError bool
	}{
		{
			name: "valid",
			model: rdpProfileModel{
				Name:     types.StringValue("profile-a"),
				Settings: types.StringValue("redirectclipboard:i:1"),
			},
		},
		{
			name: "blank name",
			model: rdpProfileModel{
				Name:     types.StringValue("  "),
				Settings: types.StringValue("redirectclipboard:i:1"),
			},
			expectError: true,
		},
		{
			name: "whitespace settings",
			model: rdpProfileModel{
				Name:     types.StringValue("profile-a"),
				Settings: types.StringValue("  "),
			},
		},
		{
			name: "empty settings",
			model: rdpProfileModel{
				Name:     types.StringValue("profile-a"),
				Settings: types.StringValue(""),
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var diags diag.Diagnostics
			validateRDPProfileConfig(tt.model, &diags)
			if tt.expectError != diags.HasError() {
				t.Fatalf("expected error=%t, got diagnostics: %#v", tt.expectError, diags)
			}
		})
	}
}

func TestRDPProfileEmptySettingsPayloads(t *testing.T) {
	model := rdpProfileModel{Name: types.StringValue("empty"), Settings: types.StringValue("")}
	create := expandRDPProfileCreate(model)
	if err := create.Validate(); err != nil {
		t.Fatalf("empty create settings must be valid: %v", err)
	}
	update := expandRDPProfileUpdate(model)
	if settings, ok := update.Settings.Get(); !ok || settings != "" {
		t.Fatal("update must explicitly send empty settings")
	}
}

func TestExpandRDPProfileCreateMapsTerraformModelToAPI(t *testing.T) {
	model := rdpProfileModel{
		Name:     types.StringValue("profile-a"),
		Settings: types.StringValue("redirectclipboard:i:1;use multimon:i:1"),
	}
	request := expandRDPProfileCreate(model)
	if request.Name != "profile-a" {
		t.Fatalf("unexpected name: %q", request.Name)
	}
	if request.Settings != "redirectclipboard:i:1;use multimon:i:1" {
		t.Fatalf("unexpected settings: %q", request.Settings)
	}
	if request.IsDefault {
		t.Fatalf("expected normal RDP profile create to not set default")
	}
}

func TestExpandRDPProfileUpdateSendsFullDesiredState(t *testing.T) {
	model := rdpProfileModel{
		Name:     types.StringValue("profile-b"),
		Settings: types.StringValue("redirectclipboard:i:0"),
	}

	request := expandRDPProfileUpdate(model)
	name, ok := request.Name.Get()
	if !ok || name != "profile-b" {
		t.Fatalf("expected name to be populated, got %#v", request.Name)
	}
	settings, ok := request.Settings.Get()
	if !ok || settings != "redirectclipboard:i:0" {
		t.Fatalf("expected settings to be populated, got %#v", request.Settings)
	}
	if _, ok := request.IsDefault.Get(); ok {
		t.Fatalf("expected normal RDP profile update to omit is_default, got %#v", request.IsDefault)
	}
}

func TestFlattenRDPProfileMapsAPIResponseToTerraformModel(t *testing.T) {
	profile := nmeapi.HostPoolRdpProfile{
		ID:        7,
		Name:      " profile-c ",
		Settings:  "redirectclipboard:i:1",
		IsDefault: true,
	}

	state := flattenRDPProfile(profile)
	if state.ID.ValueString() != "7" {
		t.Fatalf("unexpected id: %q", state.ID.ValueString())
	}
	if state.Name.ValueString() != "profile-c" {
		t.Fatalf("unexpected name: %q", state.Name.ValueString())
	}
	if state.Settings.ValueString() != "redirectclipboard:i:1" {
		t.Fatalf("unexpected settings: %q", state.Settings.ValueString())
	}
}

func TestFlattenRDPProfileDataSourceIncludesDefaultState(t *testing.T) {
	profile := nmeapi.HostPoolRdpProfile{
		ID:        8,
		Name:      " profile-data ",
		Settings:  "redirectclipboard:i:0",
		IsDefault: true,
	}

	state := flattenRDPProfileDataSource(profile)
	if state.ID.ValueString() != "8" {
		t.Fatalf("unexpected id: %q", state.ID.ValueString())
	}
	if state.Name.ValueString() != "profile-data" {
		t.Fatalf("unexpected name: %q", state.Name.ValueString())
	}
	if state.Settings.ValueString() != "redirectclipboard:i:0" {
		t.Fatalf("unexpected settings: %q", state.Settings.ValueString())
	}
	if !state.IsDefault.ValueBool() {
		t.Fatalf("expected default state")
	}
}

func TestRDPProfileFromResponseUsesPayload(t *testing.T) {
	payload := nmeapi.HostPoolRdpProfile{
		ID:        9,
		Name:      "profile-d",
		Settings:  "redirectclipboard:i:1",
		IsDefault: false,
	}
	response := &nmeapi.ResponseWithMultipleJobsAndHostPoolRdpProfile{
		Payload: nmeapi.NewOptNilHostPoolRdpProfile(payload),
	}

	profile, err := rdpProfileFromResponseOrLookup(context.Background(), nil, response, "profile-d")
	if err != nil {
		t.Fatalf("unexpected error: %s", err)
	}
	if profile.ID != 9 || profile.Name != "profile-d" {
		t.Fatalf("unexpected profile: %#v", profile)
	}
}
