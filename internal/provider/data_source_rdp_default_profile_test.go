package provider

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
)

func TestRDPDefaultProfileDataSourceSchemaIsMinimal(t *testing.T) {
	ctx := context.Background()
	d := NewRDPDefaultProfileDataSource()
	var resp datasource.SchemaResponse
	d.Schema(ctx, datasource.SchemaRequest{}, &resp)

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
	if !profileIDAttr.IsComputed() || profileIDAttr.IsOptional() || profileIDAttr.IsRequired() {
		t.Fatalf("expected profile_id to be computed only")
	}

	if _, ok := resp.Schema.Attributes["name"]; ok {
		t.Fatalf("default profile data source must not expose name")
	}
	if _, ok := resp.Schema.Attributes["settings"]; ok {
		t.Fatalf("default profile data source must not expose settings")
	}
}
