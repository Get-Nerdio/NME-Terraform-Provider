package provider

import (
	"fmt"
	"strings"

	"github.com/google/uuid"
)

type azureResourceGroupID struct {
	SubscriptionID string
	ResourceGroup  string
}

type azureSubnetID struct {
	SubscriptionID string
	ResourceGroup  string
	NetworkName    string
	SubnetName     string
}

type azureVirtualNetworkID struct {
	SubscriptionID string
	ResourceGroup  string
	NetworkName    string
}

type azureWorkspaceID struct {
	SubscriptionID string
	ResourceGroup  string
	Name           string
}

type azureHostPoolID struct {
	SubscriptionID string
	ResourceGroup  string
	Name           string
}

func (id azureResourceGroupID) String() string {
	return fmt.Sprintf("/subscriptions/%s/resourceGroups/%s",
		strings.TrimSpace(id.SubscriptionID), strings.TrimSpace(id.ResourceGroup))
}

func (id azureSubnetID) String() string {
	return fmt.Sprintf("/subscriptions/%s/resourceGroups/%s/providers/Microsoft.Network/virtualNetworks/%s/subnets/%s",
		strings.TrimSpace(id.SubscriptionID), strings.TrimSpace(id.ResourceGroup),
		strings.TrimSpace(id.NetworkName), strings.TrimSpace(id.SubnetName))
}

func (id azureSubnetID) ResourceGroupID() azureResourceGroupID {
	return azureResourceGroupID{SubscriptionID: id.SubscriptionID, ResourceGroup: id.ResourceGroup}
}

func (id azureSubnetID) VirtualNetworkID() azureVirtualNetworkID {
	return azureVirtualNetworkID{SubscriptionID: id.SubscriptionID, ResourceGroup: id.ResourceGroup, NetworkName: id.NetworkName}
}

func (id azureVirtualNetworkID) String() string {
	return fmt.Sprintf("/subscriptions/%s/resourceGroups/%s/providers/Microsoft.Network/virtualNetworks/%s",
		strings.TrimSpace(id.SubscriptionID), strings.TrimSpace(id.ResourceGroup),
		strings.TrimSpace(id.NetworkName))
}

func (id azureVirtualNetworkID) SubnetID(subnetName string) azureSubnetID {
	return azureSubnetID{SubscriptionID: id.SubscriptionID, ResourceGroup: id.ResourceGroup, NetworkName: id.NetworkName, SubnetName: subnetName}
}

func (id azureWorkspaceID) String() string {
	return fmt.Sprintf("/subscriptions/%s/resourceGroups/%s/providers/Microsoft.DesktopVirtualization/workspaces/%s",
		strings.TrimSpace(id.SubscriptionID), strings.TrimSpace(id.ResourceGroup),
		strings.TrimSpace(id.Name))
}

func (id azureWorkspaceID) ResourceGroupID() azureResourceGroupID {
	return azureResourceGroupID{SubscriptionID: id.SubscriptionID, ResourceGroup: id.ResourceGroup}
}

func (id azureHostPoolID) String() string {
	return fmt.Sprintf("/subscriptions/%s/resourceGroups/%s/providers/Microsoft.DesktopVirtualization/hostPools/%s",
		strings.TrimSpace(id.SubscriptionID), strings.TrimSpace(id.ResourceGroup),
		strings.TrimSpace(id.Name))
}

func (id azureHostPoolID) ResourceGroupID() azureResourceGroupID {
	return azureResourceGroupID{SubscriptionID: id.SubscriptionID, ResourceGroup: id.ResourceGroup}
}

// armSpec describes an ARM resource ID as the alternating /key/value segments
// that follow the leading slash. A pair either captures its value (capture set)
// or pins it to a fixed literal (fixed set, e.g. providers/Microsoft.Network).
type armSpec struct {
	kind  string // for errors, e.g. "Azure subnet ID"
	pairs []armPair
}

type armPair struct {
	key     string // literal segment, matched case-insensitively
	fixed   string // required value, or "" when captured
	capture string // placeholder name for error text, or "" when fixed
	isUUID  bool   // when true, value is validated and normalised as a UUID
}

var resourceGroupSpec = armSpec{kind: "Azure resource group ID", pairs: []armPair{
	{key: "subscriptions", capture: "subscription_id", isUUID: true},
	{key: "resourceGroups", capture: "resource_group"},
}}

var virtualNetworkSpec = armSpec{kind: "Azure virtual network ID", pairs: []armPair{
	{key: "subscriptions", capture: "subscription_id", isUUID: true},
	{key: "resourceGroups", capture: "resource_group"},
	{key: "providers", fixed: "Microsoft.Network"},
	{key: "virtualNetworks", capture: "network_name"},
}}

var subnetSpec = armSpec{kind: "Azure subnet ID", pairs: []armPair{
	{key: "subscriptions", capture: "subscription_id", isUUID: true},
	{key: "resourceGroups", capture: "resource_group"},
	{key: "providers", fixed: "Microsoft.Network"},
	{key: "virtualNetworks", capture: "network_name"},
	{key: "subnets", capture: "subnet_name"},
}}

var workspaceSpec = armSpec{kind: "Azure workspace ID", pairs: []armPair{
	{key: "subscriptions", capture: "subscription_id", isUUID: true},
	{key: "resourceGroups", capture: "resource_group"},
	{key: "providers", fixed: "Microsoft.DesktopVirtualization"},
	{key: "workspaces", capture: "workspace_name"},
}}

var hostPoolSpec = armSpec{kind: "Azure host pool ID", pairs: []armPair{
	{key: "subscriptions", capture: "subscription_id", isUUID: true},
	{key: "resourceGroups", capture: "resource_group"},
	{key: "providers", fixed: "Microsoft.DesktopVirtualization"},
	{key: "hostPools", capture: "host_pool_name"},
}}

func parseARMResourceGroupID(id string) (azureResourceGroupID, error) {
	c, err := resourceGroupSpec.parse(id)
	if err != nil {
		return azureResourceGroupID{}, err
	}
	return azureResourceGroupID{SubscriptionID: c[0], ResourceGroup: c[1]}, nil
}

func parseARMVirtualNetworkID(id string) (azureVirtualNetworkID, error) {
	c, err := virtualNetworkSpec.parse(id)
	if err != nil {
		return azureVirtualNetworkID{}, err
	}
	return azureVirtualNetworkID{SubscriptionID: c[0], ResourceGroup: c[1], NetworkName: c[2]}, nil
}

func parseARMSubnetID(id string) (azureSubnetID, error) {
	c, err := subnetSpec.parse(id)
	if err != nil {
		return azureSubnetID{}, err
	}
	return azureSubnetID{SubscriptionID: c[0], ResourceGroup: c[1], NetworkName: c[2], SubnetName: c[3]}, nil
}

func parseARMWorkspaceID(id string) (azureWorkspaceID, error) {
	c, err := workspaceSpec.parse(id)
	if err != nil {
		return azureWorkspaceID{}, err
	}
	return azureWorkspaceID{SubscriptionID: c[0], ResourceGroup: c[1], Name: c[2]}, nil
}

func parseARMHostPoolID(id string) (azureHostPoolID, error) {
	c, err := hostPoolSpec.parse(id)
	if err != nil {
		return azureHostPoolID{}, err
	}
	return azureHostPoolID{SubscriptionID: c[0], ResourceGroup: c[1], Name: c[2]}, nil
}

func (s armSpec) parse(id string) ([]string, error) {
	parts := strings.Split(strings.TrimSpace(id), "/")
	if len(parts) != 1+2*len(s.pairs) || parts[0] != "" {
		return nil, s.errf()
	}
	captured := make([]string, 0, len(s.pairs))
	for i, p := range s.pairs {
		key, val := parts[1+2*i], strings.TrimSpace(parts[2+2*i])
		if !strings.EqualFold(key, p.key) {
			return nil, s.errf()
		}
		if p.fixed != "" {
			if !strings.EqualFold(val, p.fixed) {
				return nil, s.errf()
			}
			continue
		}
		if val == "" {
			return nil, s.errf()
		}
		if p.isUUID {
			uid, err := uuid.Parse(val)
			if err != nil {
				return nil, fmt.Errorf("invalid %s in %s: %w", p.capture, s.kind, err)
			}
			val = uid.String()
		}
		captured = append(captured, val)
	}
	return captured, nil
}

func (s armSpec) errf() error {
	var sb strings.Builder
	for _, p := range s.pairs {
		sb.WriteString("/")
		sb.WriteString(p.key)
		sb.WriteString("/")
		if p.fixed != "" {
			sb.WriteString(p.fixed)
		} else {
			sb.WriteString("{")
			sb.WriteString(p.capture)
			sb.WriteString("}")
		}
	}
	return fmt.Errorf("expected %s in the form %s", s.kind, sb.String())
}
