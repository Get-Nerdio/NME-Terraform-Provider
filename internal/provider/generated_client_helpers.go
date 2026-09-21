package provider

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/google/uuid"
	nmeapi "github.com/nerdio/terraform-provider-nme/internal/client/api"
	"github.com/ogen-go/ogen/validate"
)

var errNMEObjectNotFound = errors.New("nme object not found")

func isGeneratedNotFoundError(err error) bool {
	if err == nil {
		return false
	}

	var statusErr *validate.UnexpectedStatusCodeError
	if errors.As(err, &statusErr) {
		return statusErr.StatusCode == http.StatusNotFound
	}

	return false
}

func getGeneratedFSLogixByID(ctx context.Context, apiClient *nmeapi.Client, id int32) (*nmeapi.FsLogixParams, error) {
	profiles, err := apiClient.NmeFSLogixProfilesGet(ctx)
	if err != nil {
		return nil, err
	}

	for i := range profiles {
		if profiles[i].ID != id {
			continue
		}
		profile := profiles[i]
		return &profile, nil
	}

	return nil, errNMEObjectNotFound
}

func getGeneratedFSLogixByName(ctx context.Context, apiClient *nmeapi.Client, name string) (*nmeapi.FsLogixParams, error) {
	profiles, err := apiClient.NmeFSLogixProfilesGet(ctx)
	if err != nil {
		return nil, err
	}

	var found *nmeapi.FsLogixParams
	for i := range profiles {
		if profiles[i].Name != name {
			continue
		}
		if found != nil {
			return nil, fmt.Errorf("multiple FSLogix profiles found with name %q", name)
		}
		profile := profiles[i]
		found = &profile
	}

	if found == nil {
		return nil, errNMEObjectNotFound
	}

	return found, nil
}

func getGeneratedDefaultFSLogixProfile(ctx context.Context, apiClient *nmeapi.Client) (*nmeapi.FsLogixParams, error) {
	profiles, err := apiClient.NmeFSLogixProfilesGet(ctx)
	if err != nil {
		return nil, err
	}

	var found *nmeapi.FsLogixParams
	for i := range profiles {
		if !profiles[i].IsDefault {
			continue
		}
		if found != nil {
			return nil, fmt.Errorf("multiple default FSLogix profiles found")
		}
		profile := profiles[i]
		found = &profile
	}

	if found == nil {
		return nil, errNMEObjectNotFound
	}

	return found, nil
}

func setGeneratedFSLogixProfileDefault(ctx context.Context, apiClient *nmeapi.Client, id int32) error {
	profile, err := getGeneratedFSLogixByID(ctx, apiClient, id)
	if err != nil {
		return err
	}

	_, err = apiClient.NmeFSLogixProfileUpdate(ctx, &nmeapi.FsLogixParamsUpdate{
		Name:       nmeapi.NewOptNilString(profile.Name),
		IsDefault:  nmeapi.NewOptNilBool(true),
		Properties: nmeapi.NewOptNilFsLogixPropertiesUpdate(fsLogixPropertiesUpdateFromAPI(profile.Properties)),
	}, nmeapi.NmeFSLogixProfileUpdateParams{ID: id})
	return err
}

func getGeneratedAutoScaleByID(ctx context.Context, apiClient *nmeapi.Client, id int32) (*nmeapi.AutoScaleProfile, error) {
	profile, err := apiClient.NmeAutoScaleProfileGet(ctx, nmeapi.NmeAutoScaleProfileGetParams{ProfileId: id})
	if err != nil {
		if isGeneratedNotFoundError(err) {
			return nil, errNMEObjectNotFound
		}
		return nil, err
	}
	return profile, nil
}

func getGeneratedAutoScaleByName(ctx context.Context, apiClient *nmeapi.Client, name string) (*nmeapi.AutoScaleProfile, error) {
	profiles, err := apiClient.NmeAutoScaleProfilesGet(ctx)
	if err != nil {
		return nil, err
	}

	var found *nmeapi.AutoScaleProfile
	for i := range profiles {
		if profiles[i].Name != name {
			continue
		}
		if found != nil {
			return nil, fmt.Errorf("multiple auto-scale profiles found with name %q", name)
		}
		profile := profiles[i]
		found = &profile
	}

	if found == nil {
		return nil, errNMEObjectNotFound
	}

	return found, nil
}

func getGeneratedScriptedActionByID(ctx context.Context, apiClient *nmeapi.Client, id int32) (*nmeapi.ScriptedAction, error) {
	actions, err := apiClient.NmeScriptedActionsGet(ctx)
	if err != nil {
		return nil, err
	}

	for i := range actions {
		if actions[i].ID != id {
			continue
		}
		action := actions[i]
		return &action, nil
	}

	return nil, errNMEObjectNotFound
}

func getGeneratedScriptedActionByName(ctx context.Context, apiClient *nmeapi.Client, name string) (*nmeapi.ScriptedAction, error) {
	actions, err := apiClient.NmeScriptedActionsGet(ctx)
	if err != nil {
		return nil, err
	}

	var found *nmeapi.ScriptedAction
	for i := range actions {
		if actions[i].Name != name {
			continue
		}
		if found != nil {
			return nil, fmt.Errorf("multiple scripted actions found with name %q", name)
		}
		action := actions[i]
		found = &action
	}

	if found == nil {
		return nil, errNMEObjectNotFound
	}

	return found, nil
}

func getGeneratedScriptedActionsGroupByID(ctx context.Context, apiClient *nmeapi.Client, id int32) (*nmeapi.ScriptedActionsGroup, error) {
	group, err := apiClient.NmeScriptedActionsGroupGet(ctx, nmeapi.NmeScriptedActionsGroupGetParams{ID: id})
	if err != nil {
		if isGeneratedNotFoundError(err) {
			return nil, errNMEObjectNotFound
		}
		return nil, err
	}
	if group == nil {
		return nil, errNMEObjectNotFound
	}

	return group, nil
}

func getGeneratedScriptedActionsGroupByName(ctx context.Context, apiClient *nmeapi.Client, name string) (*nmeapi.ScriptedActionsGroup, error) {
	groups, err := apiClient.NmeScriptedActionsGroupsGet(ctx)
	if err != nil {
		return nil, err
	}

	var found *nmeapi.ScriptedActionsGroup
	for i := range groups {
		if groups[i].Name != name {
			continue
		}
		if found != nil {
			return nil, fmt.Errorf("multiple scripted action groups found with name %q", name)
		}
		group := groups[i]
		found = &group
	}

	if found == nil {
		return nil, errNMEObjectNotFound
	}

	return found, nil
}

func getGeneratedHostPoolScriptedActionProfileByID(ctx context.Context, apiClient *nmeapi.Client, id int32) (*nmeapi.HostPoolScriptedActionProfile, error) {
	profile, err := apiClient.NmeHostPoolScriptedActionProfileGet(ctx, nmeapi.NmeHostPoolScriptedActionProfileGetParams{ID: id})
	if err != nil {
		if isGeneratedNotFoundError(err) {
			return nil, errNMEObjectNotFound
		}
		return nil, err
	}
	if profile == nil {
		return nil, errNMEObjectNotFound
	}

	return profile, nil
}

func getGeneratedHostPoolScriptedActionProfileByName(ctx context.Context, apiClient *nmeapi.Client, name string) (*nmeapi.HostPoolScriptedActionProfile, error) {
	profiles, err := apiClient.NmeHostPoolScriptedActionProfilesGet(ctx)
	if err != nil {
		return nil, err
	}

	var found *nmeapi.HostPoolScriptedActionProfile
	for i := range profiles {
		if profiles[i].Name != name {
			continue
		}
		if found != nil {
			return nil, fmt.Errorf("multiple hostpool scripted action profiles found with name %q", name)
		}
		profile := profiles[i]
		found = &profile
	}

	if found == nil {
		return nil, errNMEObjectNotFound
	}

	return found, nil
}

func getGeneratedHostPoolVmDeploymentProfileByID(ctx context.Context, apiClient *nmeapi.Client, id int32) (*nmeapi.HostPoolVmDeploymentProfile, error) {
	profile, err := apiClient.NmeHostPoolVmDeploymentProfileGet(ctx, nmeapi.NmeHostPoolVmDeploymentProfileGetParams{ID: id})
	if err != nil {
		if isGeneratedNotFoundError(err) {
			return nil, errNMEObjectNotFound
		}
		return nil, err
	}
	if profile == nil {
		return nil, errNMEObjectNotFound
	}

	return profile, nil
}

func getGeneratedHostPoolVmDeploymentProfileByName(ctx context.Context, apiClient *nmeapi.Client, name string) (*nmeapi.HostPoolVmDeploymentProfile, error) {
	profiles, err := apiClient.NmeHostPoolVmDeploymentProfilesGet(ctx)
	if err != nil {
		return nil, err
	}

	var found *nmeapi.HostPoolVmDeploymentProfile
	for i := range profiles {
		if profiles[i].Name != name {
			continue
		}
		if found != nil {
			return nil, fmt.Errorf("multiple hostpool VM deployment profiles found with name %q", name)
		}
		profile := profiles[i]
		found = &profile
	}

	if found == nil {
		return nil, errNMEObjectNotFound
	}

	return found, nil
}

func getGeneratedHostPoolRdpProfileByID(ctx context.Context, apiClient *nmeapi.Client, id int32) (*nmeapi.HostPoolRdpProfile, error) {
	profile, err := apiClient.NmeHostPoolRdpProfileGet(ctx, nmeapi.NmeHostPoolRdpProfileGetParams{ID: id})
	if err != nil {
		if isGeneratedNotFoundError(err) {
			return nil, errNMEObjectNotFound
		}
		return nil, err
	}
	if profile == nil {
		return nil, errNMEObjectNotFound
	}

	return profile, nil
}

func getGeneratedHostPoolRdpProfileByName(ctx context.Context, apiClient *nmeapi.Client, name string) (*nmeapi.HostPoolRdpProfile, error) {
	profiles, err := apiClient.NmeHostPoolRdpProfilesGet(ctx)
	if err != nil {
		return nil, err
	}

	var found *nmeapi.HostPoolRdpProfile
	for i := range profiles {
		if profiles[i].Name != name {
			continue
		}
		if found != nil {
			return nil, fmt.Errorf("multiple hostpool RDP profiles found with name %q", name)
		}
		profile := profiles[i]
		found = &profile
	}

	if found == nil {
		return nil, errNMEObjectNotFound
	}

	return found, nil
}

func getGeneratedDefaultHostPoolRdpProfile(ctx context.Context, apiClient *nmeapi.Client) (*nmeapi.HostPoolRdpProfile, error) {
	profiles, err := apiClient.NmeHostPoolRdpProfilesGet(ctx)
	if err != nil {
		return nil, err
	}

	var found *nmeapi.HostPoolRdpProfile
	for i := range profiles {
		if !profiles[i].IsDefault {
			continue
		}
		if found != nil {
			return nil, fmt.Errorf("multiple default hostpool RDP profiles found")
		}
		profile := profiles[i]
		found = &profile
	}

	if found == nil {
		return nil, errNMEObjectNotFound
	}

	return found, nil
}

func setGeneratedHostPoolRdpProfileDefault(ctx context.Context, apiClient *nmeapi.Client, id int32) error {
	updated, err := apiClient.NmeHostPoolRdpProfileUpdate(ctx, &nmeapi.HostPoolRdpProfileUpdate{
		IsDefault: nmeapi.NewOptNilBool(true),
	}, nmeapi.NmeHostPoolRdpProfileUpdateParams{ID: id})
	if err != nil {
		return err
	}
	return waitGeneratedHostPoolRdpProfileJobs(ctx, apiClient, updated)
}

func getGeneratedWorkspaceByCompositeID(ctx context.Context, apiClient *nmeapi.Client, subscriptionID, resourceGroup, name string) (*nmeapi.ArmWorkspace, error) {
	workspaces, err := apiClient.NmeWorkspacesGet(ctx)
	if err != nil {
		return nil, err
	}

	return findGeneratedWorkspaceByCompositeID(workspaces, subscriptionID, resourceGroup, name)
}

func findGeneratedWorkspaceByCompositeID(workspaces []nmeapi.ArmWorkspace, subscriptionID, resourceGroup, name string) (*nmeapi.ArmWorkspace, error) {
	parsedSubscriptionID, err := uuid.Parse(strings.TrimSpace(subscriptionID))
	if err != nil {
		return nil, err
	}

	var found *nmeapi.ArmWorkspace
	for i := range workspaces {
		workspaceID := workspaces[i].ID
		if workspaceID.SubscriptionId != parsedSubscriptionID {
			continue
		}
		if !strings.EqualFold(workspaceID.ResourceGroup, strings.TrimSpace(resourceGroup)) {
			continue
		}
		if !strings.EqualFold(workspaceID.Name, strings.TrimSpace(name)) {
			continue
		}
		if found != nil {
			return nil, fmt.Errorf("multiple workspaces found with subscription_id %q, resource_group %q, and name %q", subscriptionID, resourceGroup, name)
		}
		workspace := workspaces[i]
		found = &workspace
	}

	if found == nil {
		return nil, errNMEObjectNotFound
	}

	return found, nil
}

func getGeneratedLinkedSubscriptionByID(ctx context.Context, apiClient *nmeapi.Client, subscriptionID string) (*nmeapi.LinkedSubscription, error) {
	subscriptionID = strings.TrimSpace(subscriptionID)
	if subscriptionID == "" {
		return nil, errNMEObjectNotFound
	}

	subscription, err := apiClient.NmeLinkedSubscriptionGet(ctx, nmeapi.NmeLinkedSubscriptionGetParams{SubscriptionId: subscriptionID})
	if err != nil {
		if isGeneratedNotFoundError(err) {
			return nil, errNMEObjectNotFound
		}
		return nil, err
	}
	if subscription == nil {
		return nil, errNMEObjectNotFound
	}

	return subscription, nil
}

func getGeneratedLinkedResourceGroupByCompositeID(ctx context.Context, apiClient *nmeapi.Client, subscriptionID, resourceGroup string) (*nmeapi.LinkedResourceGroup, error) {
	resourceGroups, err := apiClient.NmeLinkedResourceGroupsGet(ctx)
	if err != nil {
		return nil, err
	}

	return findGeneratedLinkedResourceGroupByCompositeID(resourceGroups, subscriptionID, resourceGroup)
}

func findGeneratedLinkedResourceGroupByCompositeID(resourceGroups []nmeapi.LinkedResourceGroup, subscriptionID, resourceGroup string) (*nmeapi.LinkedResourceGroup, error) {
	parsedSubscriptionID, err := uuid.Parse(strings.TrimSpace(subscriptionID))
	if err != nil {
		return nil, err
	}

	var found *nmeapi.LinkedResourceGroup
	for i := range resourceGroups {
		groupSubscriptionID, err := uuid.Parse(strings.TrimSpace(resourceGroups[i].SubscriptionId))
		if err != nil || groupSubscriptionID != parsedSubscriptionID {
			continue
		}
		if !strings.EqualFold(resourceGroups[i].Name, strings.TrimSpace(resourceGroup)) {
			continue
		}
		if found != nil {
			return nil, fmt.Errorf("multiple linked resource groups found with subscription_id %q and name %q", subscriptionID, resourceGroup)
		}
		group := resourceGroups[i]
		found = &group
	}

	if found == nil {
		return nil, errNMEObjectNotFound
	}

	return found, nil
}

func getGeneratedLinkedNetworkByCompositeID(ctx context.Context, apiClient *nmeapi.Client, subscriptionID, resourceGroup, networkName, subnetName string) (*nmeapi.LinkedNetwork, error) {
	networks, err := apiClient.NmeLinkedNetworksGet(ctx)
	if err != nil {
		return nil, err
	}

	return findGeneratedLinkedNetworkByCompositeID(networks, subscriptionID, resourceGroup, networkName, subnetName)
}

func findGeneratedLinkedNetworkByCompositeID(networks []nmeapi.LinkedNetwork, subscriptionID, resourceGroup, networkName, subnetName string) (*nmeapi.LinkedNetwork, error) {
	parsedSubscriptionID, err := uuid.Parse(strings.TrimSpace(subscriptionID))
	if err != nil {
		return nil, err
	}

	resourceGroup = strings.TrimSpace(resourceGroup)
	networkName = strings.TrimSpace(networkName)
	subnetName = strings.TrimSpace(subnetName)

	var found *nmeapi.LinkedNetwork
	for i := range networks {
		networkSubscriptionID, err := uuid.Parse(strings.TrimSpace(networks[i].SubscriptionId))
		if err != nil || networkSubscriptionID != parsedSubscriptionID {
			continue
		}
		if !strings.EqualFold(networks[i].ResourceGroupName, resourceGroup) {
			continue
		}
		if !strings.EqualFold(networks[i].Name, networkName) {
			continue
		}
		if !strings.EqualFold(networks[i].Subnet, subnetName) {
			continue
		}
		if found != nil {
			return nil, fmt.Errorf("multiple linked networks found with subscription_id %q, resource_group_name %q, name %q, and subnet %q", subscriptionID, resourceGroup, networkName, subnetName)
		}
		network := networks[i]
		found = &network
	}

	if found == nil {
		return nil, errNMEObjectNotFound
	}

	return found, nil
}

func getGeneratedRbacAssignmentByObjectID(ctx context.Context, apiClient *nmeapi.Client, objectID uuid.UUID) (*nmeapi.RbacAssignment, error) {
	assignment, err := apiClient.NmeRbacAssignmentGet(ctx, nmeapi.NmeRbacAssignmentGetParams{ObjectId: objectID})
	if err != nil {
		if isGeneratedNotFoundError(err) {
			return nil, errNMEObjectNotFound
		}
		return nil, err
	}
	if assignment == nil {
		return nil, errNMEObjectNotFound
	}

	return assignment, nil
}
