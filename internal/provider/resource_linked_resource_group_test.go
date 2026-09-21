package provider

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	nmeapi "github.com/nerdio/terraform-provider-nme/internal/client/api"
)

func TestLinkedResourceGroupIDRoundTrip(t *testing.T) {
	id := azureResourceGroupID{SubscriptionID: "11111111-2222-3333-4444-555555555555", ResourceGroup: "rg-linked"}.String()
	parsed, err := parseARMResourceGroupID(id)
	if err != nil {
		t.Fatalf("expected valid linked resource group id: %v", err)
	}
	if parsed.SubscriptionID != "11111111-2222-3333-4444-555555555555" || parsed.ResourceGroup != "rg-linked" {
		t.Fatalf("unexpected parsed linked resource group id: %#v", parsed)
	}
}

func TestParseLinkedResourceGroupIDRejectsInvalidValues(t *testing.T) {
	if _, err := parseARMResourceGroupID("subscription-only"); err == nil {
		t.Fatalf("expected parse error for incomplete linked resource group id")
	}
	if _, err := parseARMResourceGroupID("/rg-linked"); err == nil {
		t.Fatalf("expected parse error for empty subscription id")
	}
	if _, err := parseARMResourceGroupID("/subscriptions/not-a-uuid/resourceGroups/rg-linked"); err == nil {
		t.Fatalf("expected parse error for invalid subscription id")
	}
}

func TestFindGeneratedLinkedResourceGroupByCompositeID(t *testing.T) {
	targetSub := "11111111-2222-3333-4444-555555555555"
	groups := []nmeapi.LinkedResourceGroup{
		{
			DbId:           uuid.MustParse("aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee"),
			SubscriptionId: "22222222-3333-4444-5555-666666666666",
			Name:           "rg-other",
		},
		{
			DbId:           uuid.MustParse("bbbbbbbb-cccc-dddd-eeee-ffffffffffff"),
			SubscriptionId: targetSub,
			Name:           "RG-Linked",
			IsDefault:      true,
		},
	}

	group, err := findGeneratedLinkedResourceGroupByCompositeID(groups, targetSub, "rg-linked")
	if err != nil {
		t.Fatalf("expected linked resource group to be found: %v", err)
	}
	if group.DbId.String() != "bbbbbbbb-cccc-dddd-eeee-ffffffffffff" || !group.IsDefault {
		t.Fatalf("unexpected linked resource group: %#v", group)
	}
}

func TestFindGeneratedLinkedResourceGroupByCompositeIDDetectsDuplicates(t *testing.T) {
	targetSub := "11111111-2222-3333-4444-555555555555"
	groups := []nmeapi.LinkedResourceGroup{
		{DbId: uuid.MustParse("aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee"), SubscriptionId: targetSub, Name: "rg-linked"},
		{DbId: uuid.MustParse("bbbbbbbb-cccc-dddd-eeee-ffffffffffff"), SubscriptionId: targetSub, Name: "RG-Linked"},
	}

	if _, err := findGeneratedLinkedResourceGroupByCompositeID(groups, targetSub, "rg-linked"); err == nil {
		t.Fatalf("expected duplicate linked resource group error")
	}
}

func TestLinkedResourceGroupSchemaRequiresReplacement(t *testing.T) {
	ctx := context.Background()

	r := NewLinkedResourceGroupResource()
	var resp resource.SchemaResponse
	r.Schema(ctx, resource.SchemaRequest{}, &resp)

	for _, attrName := range []string{"subscription_id", "name"} {
		attr, ok := resp.Schema.Attributes[attrName]
		if !ok {
			t.Fatalf("expected %s attribute to be present", attrName)
		}
		stringAttr, ok := attr.(schema.StringAttribute)
		if !ok {
			t.Fatalf("expected %s to be StringAttribute, got %T", attrName, attr)
		}
		if !stringPlanRequiresReplace(ctx, stringAttr.PlanModifiers, "old", "new") {
			t.Fatalf("expected %s to require replacement when changed", attrName)
		}
	}
}

func TestFlattenSubscriptionMapsGeneratedModel(t *testing.T) {
	ctx := context.Background()
	var diags diag.Diagnostics

	state := flattenSubscription(ctx, nmeapi.LinkedSubscription{
		SubscriptionId:        "11111111-2222-3333-4444-555555555555",
		TenantId:              "22222222-3333-4444-5555-666666666666",
		AzureType:             nmeapi.NewOptNilAzureTypeEnum(nmeapi.AzureTypeEnumAzureCloud),
		AppId:                 nmeapi.NewOptNilString("app-id"),
		AppsIds:               []string{"app-a", "app-b"},
		AvdEnabled:            true,
		CostManagementEnabled: false,
	}, &diags)
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %#v", diags)
	}

	if state.ID.ValueString() != "11111111-2222-3333-4444-555555555555" || state.SubscriptionID.ValueString() != state.ID.ValueString() {
		t.Fatalf("expected id to match subscription_id")
	}
	if state.TenantID.ValueString() != "22222222-3333-4444-5555-666666666666" || state.AzureType.ValueString() != string(nmeapi.AzureTypeEnumAzureCloud) {
		t.Fatalf("unexpected subscription fields: %#v", state)
	}
	if !state.AVDEnabled.ValueBool() || state.CostManagementEnabled.ValueBool() {
		t.Fatalf("unexpected subscription booleans: %#v", state)
	}
	if state.AppsIDs.IsNull() || state.AppsIDs.IsUnknown() {
		t.Fatalf("expected apps_ids to be known")
	}

	var apps []string
	diags.Append(state.AppsIDs.ElementsAs(ctx, &apps, false)...)
	if diags.HasError() {
		t.Fatalf("unexpected apps_ids diagnostics: %#v", diags)
	}
	if len(apps) != 2 || apps[0] != "app-a" || apps[1] != "app-b" {
		t.Fatalf("unexpected apps_ids: %#v", apps)
	}
}

func TestLinkedResourceGroupParamsRejectsInvalidSubscriptionID(t *testing.T) {
	var diags diag.Diagnostics
	_ = linkedResourceGroupNewParams(types.StringValue("not-a-uuid"), types.StringValue("rg-linked"), &diags)
	if !diags.HasError() {
		t.Fatalf("expected diagnostics for invalid subscription_id")
	}
}
