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

func TestLinkedNetworkIDRoundTrip(t *testing.T) {
	id := azureSubnetID{SubscriptionID: "11111111-2222-3333-4444-555555555555", ResourceGroup: "rg-network", NetworkName: "vnet-main", SubnetName: "default"}.String()
	parsed, err := parseARMSubnetID(id)
	if err != nil {
		t.Fatalf("expected valid linked network id: %v", err)
	}
	if parsed.SubscriptionID != "11111111-2222-3333-4444-555555555555" || parsed.ResourceGroup != "rg-network" || parsed.NetworkName != "vnet-main" || parsed.SubnetName != "default" {
		t.Fatalf("unexpected parsed linked network id: %#v", parsed)
	}
}

func TestParseLinkedNetworkIDRejectsInvalidValues(t *testing.T) {
	if _, err := parseARMSubnetID("subscription-only"); err == nil {
		t.Fatalf("expected parse error for incomplete linked network id")
	}
	if _, err := parseARMSubnetID("/subscriptions/not-a-uuid/resourceGroups/rg/providers/Microsoft.Network/virtualNetworks/vnet/subnets/default"); err == nil {
		t.Fatalf("expected parse error for invalid subscription id")
	}
	if _, err := parseARMSubnetID("/subscriptions/11111111-2222-3333-4444-555555555555/resourceGroups/rg/providers/Microsoft.Network/virtualNetworks/vnet"); err == nil {
		t.Fatalf("expected parse error for missing subnet segment")
	}
}

func TestFindGeneratedLinkedNetworkByCompositeID(t *testing.T) {
	targetSub := "11111111-2222-3333-4444-555555555555"
	networks := []nmeapi.LinkedNetwork{
		{
			DbId:              uuid.MustParse("aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee"),
			SubscriptionId:    "22222222-3333-4444-5555-666666666666",
			ResourceGroupName: "rg-other",
			Name:              "vnet-other",
			Subnet:            "default",
		},
		{
			DbId:              uuid.MustParse("bbbbbbbb-cccc-dddd-eeee-ffffffffffff"),
			SubscriptionId:    targetSub,
			ResourceGroupName: "RG-Network",
			Name:              "VNET-MAIN",
			Subnet:            "DEFAULT",
			Region:            "eastus2",
			IsDefault:         true,
		},
	}

	network, err := findGeneratedLinkedNetworkByCompositeID(networks, targetSub, "rg-network", "vnet-main", "default")
	if err != nil {
		t.Fatalf("expected linked network to be found: %v", err)
	}
	if network.DbId.String() != "bbbbbbbb-cccc-dddd-eeee-ffffffffffff" || network.Region != "eastus2" || !network.IsDefault {
		t.Fatalf("unexpected linked network: %#v", network)
	}
}

func TestFindGeneratedLinkedNetworkByCompositeIDDetectsDuplicates(t *testing.T) {
	targetSub := "11111111-2222-3333-4444-555555555555"
	networks := []nmeapi.LinkedNetwork{
		{
			DbId:              uuid.MustParse("aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee"),
			SubscriptionId:    targetSub,
			ResourceGroupName: "rg-network",
			Name:              "vnet-main",
			Subnet:            "default",
		},
		{
			DbId:              uuid.MustParse("bbbbbbbb-cccc-dddd-eeee-ffffffffffff"),
			SubscriptionId:    targetSub,
			ResourceGroupName: "RG-NETWORK",
			Name:              "VNET-MAIN",
			Subnet:            "DEFAULT",
		},
	}

	if _, err := findGeneratedLinkedNetworkByCompositeID(networks, targetSub, "rg-network", "vnet-main", "default"); err == nil {
		t.Fatalf("expected duplicate linked network error")
	}
}

func TestFindGeneratedLinkedNetworkByCompositeIDRejectsInvalidSubscriptionID(t *testing.T) {
	if _, err := findGeneratedLinkedNetworkByCompositeID(nil, "not-a-uuid", "rg-network", "vnet-main", "default"); err == nil {
		t.Fatalf("expected invalid subscription_id error")
	}
}

func TestLinkedNetworkSchemaRequiresReplacement(t *testing.T) {
	ctx := context.Background()

	r := NewLinkedNetworkResource()
	var resp resource.SchemaResponse
	r.Schema(ctx, resource.SchemaRequest{}, &resp)

	for _, attrName := range []string{"resource_group_id", "name", "subnet"} {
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
	for _, attrName := range []string{"subscription_id", "resource_group_name"} {
		if _, ok := resp.Schema.Attributes[attrName]; ok {
			t.Fatalf("expected %s attribute to be removed", attrName)
		}
	}
}

func TestExpandLinkedNetworkCreateMapsTerraformModelToAPI(t *testing.T) {
	model := linkedNetworkModel{
		ResourceGroupID: types.StringValue(" /subscriptions/11111111-2222-3333-4444-555555555555/resourceGroups/rg-network "),
		Name:            types.StringValue(" vnet-main "),
		Subnet:          types.StringValue(" default "),
	}

	var diags diag.Diagnostics
	input := expandLinkedNetworkCreate(model, &diags)
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %#v", diags)
	}
	if input.SubscriptionId != "11111111-2222-3333-4444-555555555555" || input.ResourceGroupName != "rg-network" || input.NetworkName != "vnet-main" || input.SubnetName != "default" {
		t.Fatalf("unexpected linked network create mapping: %#v", input)
	}
}

func TestExpandLinkedNetworkCreateRejectsInvalidResourceGroupID(t *testing.T) {
	model := linkedNetworkModel{
		ResourceGroupID: types.StringValue("/subscriptions/not-a-uuid/resourceGroups/rg-network"),
		Name:            types.StringValue("vnet-main"),
		Subnet:          types.StringValue("default"),
	}

	var diags diag.Diagnostics
	_ = expandLinkedNetworkCreate(model, &diags)
	if !diags.HasError() {
		t.Fatalf("expected diagnostics for invalid resource_group_id")
	}

	model.ResourceGroupID = types.StringValue("rg-network")
	diags = diag.Diagnostics{}
	_ = expandLinkedNetworkCreate(model, &diags)
	if !diags.HasError() {
		t.Fatalf("expected diagnostics for malformed resource_group_id")
	}
}

func TestFlattenLinkedNetworkMapsGeneratedModel(t *testing.T) {
	network := nmeapi.LinkedNetwork{
		DbId:              uuid.MustParse("bbbbbbbb-cccc-dddd-eeee-ffffffffffff"),
		SubscriptionId:    "11111111-2222-3333-4444-555555555555",
		ResourceGroupName: "rg-network",
		Name:              "vnet-main",
		Subnet:            "default",
		Region:            "eastus",
		IsDefault:         true,
	}

	state := flattenLinkedNetwork(network)
	if state.ID.ValueString() != (azureSubnetID{SubscriptionID: "11111111-2222-3333-4444-555555555555", ResourceGroup: "rg-network", NetworkName: "vnet-main", SubnetName: "default"}.String()) {
		t.Fatalf("unexpected linked network id: %s", state.ID.ValueString())
	}
	if state.DbID.ValueString() != "bbbbbbbb-cccc-dddd-eeee-ffffffffffff" || state.Region.ValueString() != "eastus" || !state.IsDefault.ValueBool() {
		t.Fatalf("unexpected flattened linked network state: %#v", state)
	}
	if state.ResourceGroupID.ValueString() != (azureResourceGroupID{SubscriptionID: "11111111-2222-3333-4444-555555555555", ResourceGroup: "rg-network"}.String()) {
		t.Fatalf("unexpected resource group id: %s", state.ResourceGroupID.ValueString())
	}
}
