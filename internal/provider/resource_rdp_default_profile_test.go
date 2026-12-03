package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	nmeapi "github.com/nerdio/terraform-provider-nme/internal/client/api"
)

func TestRDPDefaultSelectionPreservesEmptySettings(t *testing.T) {
	updated := false
	client := newTestGeneratedClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Method == http.MethodPatch {
			updated = true
			var payload map[string]any
			if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
				t.Error(err)
			}
			if len(payload) != 1 || payload["isDefault"] != true {
				t.Errorf("default selection must not modify profile content: %#v", payload)
			}
			fmt.Fprint(w, `{"jobs":[]}`)
			return
		}
		fmt.Fprint(w, `{"id":42,"name":"empty","settings":"","isDefault":false}`)
	})
	if err := setGeneratedHostPoolRdpProfileDefault(context.Background(), client, 42); err != nil {
		t.Fatal(err)
	}
	if !updated {
		t.Fatal("default selection did not update the profile")
	}
}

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
