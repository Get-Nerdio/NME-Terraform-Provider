package provider

import "testing"

func TestARMResourceGroupIDRoundTrip(t *testing.T) {
	const canonical = "/subscriptions/11111111-2222-3333-4444-555555555555/resourceGroups/rg-main"
	parsed, err := parseARMResourceGroupID(" /SUBSCRIPTIONS/11111111-2222-3333-4444-555555555555/resourcegroups/rg-main ")
	if err != nil {
		t.Fatalf("unexpected parse error: %v", err)
	}
	if got := parsed.String(); got != canonical {
		t.Fatalf("String() = %q, want %q", got, canonical)
	}
}

func TestParseARMResourceGroupIDRejectsInvalidValues(t *testing.T) {
	tests := []string{
		"subscription-only",
		"/subscriptions/not-a-uuid/resourceGroups/rg-main",
		"/subscriptions/11111111-2222-3333-4444-555555555555/resourceGroups",
		"/subscriptions/11111111-2222-3333-4444-555555555555/providers/Microsoft.Network/resourceGroups/rg-main",
	}

	for _, test := range tests {
		t.Run(test, func(t *testing.T) {
			if _, err := parseARMResourceGroupID(test); err == nil {
				t.Fatalf("expected parse error for %q", test)
			}
		})
	}
}

func TestARMVirtualNetworkIDRoundTrip(t *testing.T) {
	const canonical = "/subscriptions/11111111-2222-3333-4444-555555555555/resourceGroups/rg-network/providers/Microsoft.Network/virtualNetworks/vnet-main"
	parsed, err := parseARMVirtualNetworkID(" /subscriptions/11111111-2222-3333-4444-555555555555/resourcegroups/rg-network/PROVIDERS/microsoft.network/virtualnetworks/vnet-main ")
	if err != nil {
		t.Fatalf("unexpected parse error: %v", err)
	}
	if got := parsed.String(); got != canonical {
		t.Fatalf("String() = %q, want %q", got, canonical)
	}
}

func TestParseARMVirtualNetworkIDRejectsInvalidValues(t *testing.T) {
	tests := []string{
		"subscription-only",
		"/subscriptions/not-a-uuid/resourceGroups/rg-network/providers/Microsoft.Network/virtualNetworks/vnet-main",
		"/subscriptions/11111111-2222-3333-4444-555555555555/resourceGroups/rg-network/providers/Microsoft.Compute/virtualNetworks/vnet-main",
		"/subscriptions/11111111-2222-3333-4444-555555555555/resourceGroups/rg-network/providers/Microsoft.Network/virtualNetworks",
	}

	for _, test := range tests {
		t.Run(test, func(t *testing.T) {
			if _, err := parseARMVirtualNetworkID(test); err == nil {
				t.Fatalf("expected parse error for %q", test)
			}
		})
	}
}

func TestARMSubnetIDRoundTrip(t *testing.T) {
	const canonical = "/subscriptions/11111111-2222-3333-4444-555555555555/resourceGroups/rg-network/providers/Microsoft.Network/virtualNetworks/vnet-main/subnets/default"
	parsed, err := parseARMSubnetID(" /subscriptions/11111111-2222-3333-4444-555555555555/resourcegroups/rg-network/providers/Microsoft.Network/virtualnetworks/vnet-main/SUBNETS/default ")
	if err != nil {
		t.Fatalf("unexpected parse error: %v", err)
	}
	if got := parsed.String(); got != canonical {
		t.Fatalf("String() = %q, want %q", got, canonical)
	}
}

func TestParseARMSubnetIDRejectsInvalidValues(t *testing.T) {
	tests := []string{
		"subscription-only",
		"/subscriptions/not-a-uuid/resourceGroups/rg-network/providers/Microsoft.Network/virtualNetworks/vnet-main/subnets/default",
		"/subscriptions/11111111-2222-3333-4444-555555555555/resourceGroups/rg-network/providers/Microsoft.Compute/virtualNetworks/vnet-main/subnets/default",
		"/subscriptions/11111111-2222-3333-4444-555555555555/resourceGroups/rg-network/providers/Microsoft.Network/virtualNetworks/vnet-main",
	}

	for _, test := range tests {
		t.Run(test, func(t *testing.T) {
			if _, err := parseARMSubnetID(test); err == nil {
				t.Fatalf("expected parse error for %q", test)
			}
		})
	}
}

func TestARMWorkspaceIDRoundTrip(t *testing.T) {
	const canonical = "/subscriptions/11111111-2222-3333-4444-555555555555/resourceGroups/rg-workspace/providers/Microsoft.DesktopVirtualization/workspaces/ws-main"
	parsed, err := parseARMWorkspaceID(" /subscriptions/11111111-2222-3333-4444-555555555555/resourcegroups/rg-workspace/providers/microsoft.desktopvirtualization/WORKSPACES/ws-main ")
	if err != nil {
		t.Fatalf("unexpected parse error: %v", err)
	}
	if got := parsed.String(); got != canonical {
		t.Fatalf("String() = %q, want %q", got, canonical)
	}
}

func TestParseARMWorkspaceIDRejectsInvalidValues(t *testing.T) {
	tests := []string{
		"a/b",
		"/subscriptions/not-a-uuid/resourceGroups/rg-workspace/providers/Microsoft.DesktopVirtualization/workspaces/ws-main",
		"/subscriptions/11111111-2222-3333-4444-555555555555/resourceGroups/rg-workspace/providers/Microsoft.Network/workspaces/ws-main",
		"/subscriptions/11111111-2222-3333-4444-555555555555/resourceGroups/rg-workspace/providers/Microsoft.DesktopVirtualization/hostPools/ws-main",
	}

	for _, test := range tests {
		t.Run(test, func(t *testing.T) {
			if _, err := parseARMWorkspaceID(test); err == nil {
				t.Fatalf("expected parse error for %q", test)
			}
		})
	}
}

func TestARMHostPoolIDRoundTrip(t *testing.T) {
	const canonical = "/subscriptions/11111111-2222-3333-4444-555555555555/resourceGroups/rg-host/providers/Microsoft.DesktopVirtualization/hostPools/hp-main"
	parsed, err := parseARMHostPoolID(" /subscriptions/11111111-2222-3333-4444-555555555555/resourcegroups/rg-host/providers/microsoft.desktopvirtualization/HOSTPOOLS/hp-main ")
	if err != nil {
		t.Fatalf("unexpected parse error: %v", err)
	}
	if got := parsed.String(); got != canonical {
		t.Fatalf("String() = %q, want %q", got, canonical)
	}
	const canonicalRG = "/subscriptions/11111111-2222-3333-4444-555555555555/resourceGroups/rg-host"
	if got := parsed.ResourceGroupID().String(); got != canonicalRG {
		t.Fatalf("ResourceGroupID() = %q, want %q", got, canonicalRG)
	}
}

func TestParseARMHostPoolIDRejectsInvalidValues(t *testing.T) {
	tests := []string{
		"subscription/resource-group",
		"/subscriptions/not-a-uuid/resourceGroups/rg-host/providers/Microsoft.DesktopVirtualization/hostPools/hp-main",
		"/subscriptions/11111111-2222-3333-4444-555555555555/resourceGroups/rg-host/providers/Microsoft.Network/hostPools/hp-main",
		"/subscriptions/11111111-2222-3333-4444-555555555555/resourceGroups/rg-host/providers/Microsoft.DesktopVirtualization/workspaces/hp-main",
	}

	for _, test := range tests {
		t.Run(test, func(t *testing.T) {
			if _, err := parseARMHostPoolID(test); err == nil {
				t.Fatalf("expected parse error for %q", test)
			}
		})
	}
}
