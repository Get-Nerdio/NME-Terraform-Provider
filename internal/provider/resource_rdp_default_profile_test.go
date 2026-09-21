package provider

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	nmeapi "github.com/nerdio/terraform-provider-nme/internal/client/api"
)

func TestRDPDefaultProfileSchemaIsMinimal(t *testing.T) {
	ctx := context.Background()
	r := NewRDPDefaultProfileResource()
	var resp resource.SchemaResponse
	r.Schema(ctx, resource.SchemaRequest{}, &resp)

	if len(resp.Schema.Attributes) != 2 {
		t.Fatalf("expected exactly two attributes, got %d", len(resp.Schema.Attributes))
	}

	idAttr, ok := resp.Schema.Attributes["id"].(schema.StringAttribute)
	if !ok {
		t.Fatalf("expected id to be StringAttribute")
	}
	if !idAttr.IsComputed() || idAttr.IsOptional() || idAttr.IsRequired() {
		t.Fatalf("expected id to be computed only")
	}

	profileIDAttr, ok := resp.Schema.Attributes["profile_id"].(schema.StringAttribute)
	if !ok {
		t.Fatalf("expected profile_id to be StringAttribute")
	}
	if !profileIDAttr.IsRequired() || profileIDAttr.IsComputed() || profileIDAttr.IsOptional() {
		t.Fatalf("expected profile_id to be required only")
	}

	if _, ok := resp.Schema.Attributes["name"]; ok {
		t.Fatalf("default profile resource must not expose name")
	}
	if _, ok := resp.Schema.Attributes["settings"]; ok {
		t.Fatalf("default profile resource must not expose settings")
	}
}

func TestFlattenRDPDefaultProfileMapsOnlySingletonIDAndProfileID(t *testing.T) {
	state := flattenRDPDefaultProfile(nmeapi.HostPoolRdpProfile{
		ID:        42,
		Name:      "profile-a",
		Settings:  "redirectclipboard:i:1",
		IsDefault: true,
	})

	if state.ID.ValueString() != rdpDefaultProfileID {
		t.Fatalf("unexpected singleton id: %q", state.ID.ValueString())
	}
	if state.ProfileID.ValueString() != "42" {
		t.Fatalf("unexpected profile id: %q", state.ProfileID.ValueString())
	}
}
