package provider

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"strings"

	"github.com/google/uuid"
	nmeapi "github.com/nerdio/terraform-provider-nme/internal/client/api"
)

type hostPoolAPI struct {
	client *nmeapi.Client
}

func newHostPoolAPI(client *nmeapi.Client) *hostPoolAPI {
	return &hostPoolAPI{client: client}
}

func (api *hostPoolAPI) CreateStatic(ctx context.Context, spec hostPoolStaticSpec) (*hostPoolState, error) {
	if err := api.validate(); err != nil {
		return nil, err
	}
	if err := api.createBase(ctx, spec.Base, hostPoolKindStatic); err != nil {
		return nil, err
	}
	return api.Get(ctx, spec.Base.ID, hostPoolKindStatic)
}

func (api *hostPoolAPI) CreateDynamic(ctx context.Context, spec hostPoolDynamicSpec) (*hostPoolState, error) {
	if err := api.validate(); err != nil {
		return nil, err
	}
	if spec.AutoScale.ProfileID == 0 {
		return nil, fmt.Errorf("auto-scale profile_id must be set for dynamic host pools")
	}

	request, err := expandHostPoolCreate(spec.Base)
	if err != nil {
		return nil, err
	}
	response, err := api.client.NmeHostPoolNew(ctx, &request, nmeapi.NmeHostPoolNewParams(hostPoolParams(spec.Base.ID)))
	if err != nil {
		return nil, err
	}
	fail := func(stage string, err error) (*hostPoolState, error) {
		return nil, api.cleanupHostPoolCreateFailure(ctx, spec.Base.ID, stage, err)
	}
	if err := waitGeneratedJob(ctx, api.client, response); err != nil {
		return fail("create base host pool", err)
	}
	if err := api.patchAVDProperties(ctx, spec.Base.ID, spec.Base); err != nil {
		return fail("apply host pool AVD properties", err)
	}

	if err := api.applyExtendedProperties(ctx, spec.Base.ID, nil, spec.Base, hostPoolKindDynamic); err != nil {
		return fail("apply host pool properties", err)
	}

	params := hostPoolAutoScaleParams(spec.Base.ID)
	converted, err := api.client.NmeHostPoolAutoScaleNew(ctx, nmeapi.NmeHostPoolAutoScaleNewParams(params))
	if err != nil {
		return fail("convert host pool to dynamic", err)
	}
	if err := waitGeneratedJob(ctx, api.client, converted); err != nil {
		return fail("convert host pool to dynamic", err)
	}

	profile, err := getGeneratedAutoScaleByID(ctx, api.client, spec.AutoScale.ProfileID)
	if err != nil {
		return fail("read auto-scale profile", err)
	}

	config, err := dynamicPoolConfigurationFromProfile(*profile, spec.AutoScale, false)
	if err != nil {
		return fail("build dynamic host pool configuration", err)
	}
	setResp, err := api.client.NmeHostPoolAutoScaleSet(ctx, &config, nmeapi.NmeHostPoolAutoScaleSetParams{
		SubscriptionId: params.SubscriptionId,
		ResourceGroup:  params.ResourceGroup,
		HostPoolName:   params.HostPoolName,
		MultiTriggers:  true,
	})
	if err != nil {
		return fail("set dynamic host pool auto-scale configuration", err)
	}
	if err := waitGeneratedJob(ctx, api.client, setResp); err != nil {
		return fail("set dynamic host pool auto-scale configuration", err)
	}

	if _, err := api.assignAutoScaleProfile(ctx, spec.Base.ID, spec.AutoScale.ProfileID); err != nil {
		return fail("assign auto-scale profile", err)
	}

	if err := api.updateAutoScaleEnabled(ctx, spec.Base.ID, spec.AutoScale.Enabled); err != nil {
		return fail("update auto-scale enabled state", err)
	}

	return api.Get(ctx, spec.Base.ID, hostPoolKindDynamic)
}

func (api *hostPoolAPI) Get(ctx context.Context, id azureHostPoolID, expectedKind hostPoolKind) (*hostPoolState, error) {
	if err := api.validate(); err != nil {
		return nil, err
	}

	params := hostPoolParams(id)
	hostPool, err := api.client.NmeHostPoolGet(ctx, params)
	if err != nil {
		if isGeneratedNotFoundError(err) {
			return nil, errNMEObjectNotFound
		}
		return nil, err
	}
	if hostPool == nil {
		return nil, errNMEObjectNotFound
	}

	state := &hostPoolState{
		ID:               id,
		Kind:             expectedKind,
		SubscriptionName: hostPool.SubscriptionName,
	}
	if dyn, ok := hostPool.DynamicPoolConfig.Get(); ok && dyn.IsAutoScaleEnabled {
		state.Kind = hostPoolKindDynamic
	} else if expectedKind == "" {
		state.Kind = hostPoolKindStatic
	}

	ad, err := api.client.NmeHostPoolActiveDirectoryConfigurationGet(ctx, nmeapi.NmeHostPoolActiveDirectoryConfigurationGetParams(params))
	if err != nil && !isGeneratedNotFoundError(err) {
		return nil, err
	}
	state.AD = flattenHostPoolAD(ad)

	fslogix, err := api.client.NmeHostPoolFSLogixConfigurationGet(ctx, nmeapi.NmeHostPoolFSLogixConfigurationGetParams(params))
	if err != nil && !isGeneratedNotFoundError(err) {
		return nil, err
	}
	state.FSLogix = flattenHostPoolFSLogix(fslogix)

	sessionTimeout, err := api.client.NmeHostPoolSessionTimeoutsGet(ctx, nmeapi.NmeHostPoolSessionTimeoutsGetParams(params))
	if err != nil && !isGeneratedNotFoundError(err) {
		return nil, err
	}
	state.SessionTimeout = flattenHostPoolSessionTimeout(sessionTimeout)

	if state.Kind == hostPoolKindDynamic {
		tracking, err := api.client.NmeHostPoolUsageTrackingPropertiesGet(ctx, nmeapi.NmeHostPoolUsageTrackingPropertiesGetParams(params))
		if err != nil && !isGeneratedNotFoundError(err) {
			return nil, err
		}
		state.Tracking = flattenHostPoolTracking(tracking)
	} else {
		state.Tracking = nil
	}

	backup, err := api.client.NmeHostPoolBackupPropertiesGet(ctx, nmeapi.NmeHostPoolBackupPropertiesGetParams(params))
	if err != nil && !isGeneratedNotFoundError(err) {
		return nil, err
	}
	state.Backup = flattenHostPoolBackup(backup)

	consoleConnect, err := api.client.NmeHostPoolConsoleConnectPropertiesGet(ctx, nmeapi.NmeHostPoolConsoleConnectPropertiesGetParams(params))
	if err != nil && !isGeneratedNotFoundError(err) {
		return nil, err
	}
	state.ConsoleConnect = flattenHostPoolConsoleConnect(consoleConnect)

	avd, err := api.client.NmeHostPoolAvdPropertiesGet(ctx, nmeapi.NmeHostPoolAvdPropertiesGetParams(params))
	if err != nil && !isGeneratedNotFoundError(err) {
		return nil, err
	}
	flattenHostPoolAVDPropertiesIntoState(state, avd)
	if avd != nil {
		if description, ok := avd.Description.Get(); ok {
			state.Description = description
		}
	}

	tags, err := api.client.NmeHostPoolTagsGet(ctx, nmeapi.NmeHostPoolTagsGetParams(params))
	if err != nil && !isGeneratedNotFoundError(err) {
		return nil, err
	}
	if tags != nil {
		state.Tags = map[string]string(tags.Tags)
	}

	scriptedActions, err := api.client.NmeHostPoolScriptedActionsGet(ctx, hostPoolScriptedActionsGetParams(id))
	if err != nil && !isGeneratedNotFoundError(err) {
		return nil, err
	}
	state.ScriptedActions = flattenHostPoolScriptedActions(scriptedActions)

	vmDeployment, err := api.client.NmeHostPoolVmDeploymentPropertiesGet(ctx, hostPoolVMDeploymentGetParams(id))
	if err != nil && !isGeneratedNotFoundError(err) {
		return nil, err
	}
	state.VMDeployment = flattenHostPoolVMDeployment(vmDeployment)

	if state.Kind == hostPoolKindDynamic {
		autoScale, err := api.readAutoScale(ctx, id)
		if err != nil {
			return nil, err
		}
		state.AutoScale = autoScale
	}

	return state, nil
}

func (api *hostPoolAPI) UpdateStatic(ctx context.Context, current *hostPoolState, desired hostPoolStaticSpec) (*hostPoolState, error) {
	if err := api.updateBaseConfigurations(ctx, desired.Base.ID, current, desired.Base, hostPoolKindStatic); err != nil {
		return nil, err
	}
	return api.Get(ctx, desired.Base.ID, hostPoolKindStatic)
}

func (api *hostPoolAPI) UpdateDynamic(ctx context.Context, current *hostPoolState, desired hostPoolDynamicSpec) (*hostPoolState, error) {
	if desired.AutoScale.ProfileID == 0 {
		return nil, fmt.Errorf("auto-scale profile_id must be set for dynamic host pools")
	}
	if err := api.updateBaseConfigurations(ctx, desired.Base.ID, current, desired.Base, hostPoolKindDynamic); err != nil {
		return nil, err
	}

	profile, err := getGeneratedAutoScaleByID(ctx, api.client, desired.AutoScale.ProfileID)
	if err != nil {
		return nil, err
	}
	config, err := dynamicPoolConfigurationFromProfile(*profile, desired.AutoScale, desired.AutoScale.Enabled)
	if err != nil {
		return nil, err
	}
	params := hostPoolAutoScaleParams(desired.Base.ID)
	setResp, err := api.client.NmeHostPoolAutoScaleSet(ctx, &config, nmeapi.NmeHostPoolAutoScaleSetParams{
		SubscriptionId: params.SubscriptionId,
		ResourceGroup:  params.ResourceGroup,
		HostPoolName:   params.HostPoolName,
		MultiTriggers:  true,
	})
	if err != nil {
		return nil, err
	}
	if err := waitGeneratedJob(ctx, api.client, setResp); err != nil {
		return nil, err
	}

	assignments, err := api.autoScaleAssignmentsForHostPool(ctx, desired.Base.ID)
	if err != nil {
		return nil, err
	}
	for _, assignment := range assignments {
		if assignment.ProfileId == desired.AutoScale.ProfileID {
			continue
		}
		if err := api.client.NmeAutoScaleProfileAssignmentRemove(ctx, nmeapi.NmeAutoScaleProfileAssignmentRemoveParams{
			ProfileId:    assignment.ProfileId,
			AssignmentId: assignment.ID,
		}); err != nil && !isGeneratedNotFoundError(err) {
			return nil, err
		}
	}
	if !hasAutoScaleAssignment(assignments, desired.AutoScale.ProfileID) {
		if _, err := api.assignAutoScaleProfile(ctx, desired.Base.ID, desired.AutoScale.ProfileID); err != nil {
			return nil, err
		}
	}

	if err := api.updateAutoScaleEnabled(ctx, desired.Base.ID, desired.AutoScale.Enabled); err != nil {
		return nil, err
	}

	return api.Get(ctx, desired.Base.ID, hostPoolKindDynamic)
}

func (api *hostPoolAPI) Delete(ctx context.Context, id azureHostPoolID) error {
	if err := api.validate(); err != nil {
		return err
	}
	response, err := api.client.NmeHostPoolRemove(ctx, nmeapi.NmeHostPoolRemoveParams(hostPoolParams(id)))
	if err != nil {
		if isGeneratedNotFoundError(err) {
			return nil
		}
		return err
	}
	return waitGeneratedJob(ctx, api.client, response)
}

func (api *hostPoolAPI) cleanupHostPoolCreateFailure(ctx context.Context, id azureHostPoolID, stage string, createErr error) error {
	cleanupErr := api.Delete(ctx, id)
	return hostPoolCreateCleanupError(id, stage, createErr, cleanupErr)
}

func hostPoolCreateCleanupError(id azureHostPoolID, stage string, createErr, cleanupErr error) error {
	if cleanupErr != nil {
		return fmt.Errorf("%s: %w; additionally failed to clean up partially created host pool %q: %v. Import ID for manual recovery: %s", stage, createErr, id.String(), cleanupErr, id.String())
	}
	return fmt.Errorf("%s: %w; cleaned up partially created host pool %q", stage, createErr, id.String())
}

func (api *hostPoolAPI) createBase(ctx context.Context, spec hostPoolBaseSpec, kind hostPoolKind) error {
	request, err := expandHostPoolCreate(spec)
	if err != nil {
		return err
	}
	response, err := api.client.NmeHostPoolNew(ctx, &request, nmeapi.NmeHostPoolNewParams(hostPoolParams(spec.ID)))
	if err != nil {
		return err
	}
	fail := func(stage string, err error) error {
		return api.cleanupHostPoolCreateFailure(ctx, spec.ID, stage, err)
	}
	if err := waitGeneratedJob(ctx, api.client, response); err != nil {
		return fail("create base host pool", err)
	}
	if err := api.patchAVDProperties(ctx, spec.ID, spec); err != nil {
		return fail("apply host pool AVD properties", err)
	}
	if err := api.applyExtendedProperties(ctx, spec.ID, nil, spec, kind); err != nil {
		return fail("apply host pool properties", err)
	}
	return nil
}

func (api *hostPoolAPI) updateBaseConfigurations(ctx context.Context, id azureHostPoolID, current *hostPoolState, desired hostPoolBaseSpec, kind hostPoolKind) error {
	if err := api.validate(); err != nil {
		return err
	}

	if current == nil || !sameADConfig(current.AD, desired.AD) {
		if _, err := api.client.NmeHostPoolActiveDirectoryConfigurationSet(ctx, expandHostPoolADUpdate(desired.AD), nmeapi.NmeHostPoolActiveDirectoryConfigurationSetParams(hostPoolParams(id))); err != nil {
			return err
		}
	}
	if current == nil || !sameFSLogixConfig(current.FSLogix, desired.FSLogix) {
		if _, err := api.client.NmeHostPoolFSLogixConfigurationSet(ctx, expandHostPoolFSLogixUpdate(desired.FSLogix), nmeapi.NmeHostPoolFSLogixConfigurationSetParams(hostPoolParams(id))); err != nil {
			return err
		}
	}
	return api.applyExtendedProperties(ctx, id, current, desired, kind)
}

func (api *hostPoolAPI) readAutoScale(ctx context.Context, id azureHostPoolID) (*hostPoolAutoScaleConfig, error) {
	params := hostPoolAutoScaleParams(id)
	config, err := api.client.NmeHostPoolAutoScaleGet(ctx, nmeapi.NmeHostPoolAutoScaleGetParams(params))
	if err != nil {
		return nil, err
	}
	if config == nil {
		return nil, nil
	}
	assignments, err := api.autoScaleAssignmentsForHostPool(ctx, id)
	if err != nil {
		return nil, err
	}
	autoScale := flattenHostPoolAutoScale(config)
	if len(assignments) > 0 {
		autoScale.ProfileID = assignments[0].ProfileId
	}
	return &autoScale, nil
}

func (api *hostPoolAPI) assignAutoScaleProfile(ctx context.Context, id azureHostPoolID, profileID int32) (*nmeapi.AutoScaleProfileAssignment, error) {
	request := nmeapi.NmeAutoScaleProfileAssignmentSetApplicationJSON(nmeapi.AutoScaleProfileAssignmentCreate{
		HostPoolId: id.String(),
		Type:       nmeapi.AutoScaleTemplateAssignmentTypePrimary,
	})
	return api.client.NmeAutoScaleProfileAssignmentSet(ctx, &request, nmeapi.NmeAutoScaleProfileAssignmentSetParams{ProfileId: profileID})
}

func (api *hostPoolAPI) autoScaleAssignmentsForHostPool(ctx context.Context, id azureHostPoolID) ([]nmeapi.AutoScaleProfileAssignment, error) {
	profiles, err := api.client.NmeAutoScaleProfilesGet(ctx)
	if err != nil {
		return nil, err
	}

	expectedID := id.String()
	var result []nmeapi.AutoScaleProfileAssignment
	for _, profile := range profiles {
		assignments, err := api.client.NmeAutoScaleProfileAssignmentsGet(ctx, nmeapi.NmeAutoScaleProfileAssignmentsGetParams{ProfileId: profile.ID})
		if err != nil {
			return nil, err
		}
		for _, assignment := range assignments {
			if assignment.Type != nmeapi.AutoScaleTemplateAssignmentTypePrimary {
				continue
			}
			hostPoolID, ok := assignment.HostPoolId.Get()
			if ok && sameHostPoolARMID(hostPoolID, expectedID) {
				result = append(result, assignment)
			}
		}
	}
	return result, nil
}

func (api *hostPoolAPI) updateAutoScaleEnabled(ctx context.Context, id azureHostPoolID, enabled bool) error {
	params := hostPoolAutoScaleParams(id)
	response, err := api.client.NmeHostPoolAutoScaleUpdate(ctx, &nmeapi.AutoScaleUpdate{IsEnabled: enabled}, nmeapi.NmeHostPoolAutoScaleUpdateParams(params))
	if err != nil {
		return err
	}
	return waitGeneratedJob(ctx, api.client, response)
}

func (api *hostPoolAPI) validate() error {
	if api == nil || api.client == nil {
		return errors.New("unconfigured NME host pool API client")
	}
	return nil
}

func expandHostPoolCreate(spec hostPoolBaseSpec) (nmeapi.ArmHostPoolCreate, error) {
	workspaceSubscriptionID, err := uuid.Parse(strings.TrimSpace(spec.WorkspaceID.SubscriptionID))
	if err != nil {
		return nmeapi.ArmHostPoolCreate{}, fmt.Errorf("invalid workspace subscription_id: %w", err)
	}

	request := nmeapi.ArmHostPoolCreate{
		WorkspaceId: nmeapi.WvdObjectId{
			SubscriptionId: workspaceSubscriptionID,
			ResourceGroup:  strings.TrimSpace(spec.WorkspaceID.ResourceGroup),
			Name:           strings.TrimSpace(spec.WorkspaceID.Name),
		},
	}
	switch spec.HostPoolType {
	case hostPoolTypePersonal:
		assignmentType := nmeapi.PersonalHostPoolAssignmentType(strings.TrimSpace(stringValue(spec.AssignmentType)))
		request.PersonalParams = nmeapi.NewOptNilArmHostPoolPersonalConfig(nmeapi.ArmHostPoolPersonalConfig{
			AssignmentType:     assignmentType,
			MultiplePersistent: nmeapi.NewOptNilBool(spec.LoadBalancerType == string(nmeapi.HostLoadBalancingEnumMultiplePersistent)),
		})
	case hostPoolTypePooled:
		request.PooledParams = nmeapi.NewOptNilArmHostPoolPooledConfig(nmeapi.ArmHostPoolPooledConfig{
			IsDesktop:    nmeapi.NewOptNilBool(spec.AppGroupType == hostPoolAppGroupTypeDesktop),
			IsSingleUser: spec.MaxSessionLimit != nil && *spec.MaxSessionLimit == 1,
		})
	default:
		return nmeapi.ArmHostPoolCreate{}, fmt.Errorf("unsupported host_pool_type %q", spec.HostPoolType)
	}
	if strings.TrimSpace(spec.Description) != "" {
		request.Description = nmeapi.NewOptNilString(strings.TrimSpace(spec.Description))
	}
	if strings.TrimSpace(spec.AppGroupName) != "" {
		request.AppGroupName = nmeapi.NewOptNilString(strings.TrimSpace(spec.AppGroupName))
	}
	if len(spec.Tags) > 0 {
		request.Tags = nmeapi.NewOptNilArmHostPoolCreateTags(nmeapi.ArmHostPoolCreateTags(spec.Tags))
	}
	if spec.AD.PredefinedProfileID != nil {
		request.ActiveDirectory = nmeapi.NewOptNilHostPoolAdConfig(nmeapi.HostPoolAdConfig{AdProfileId: nmeapi.NewOptNilInt32(*spec.AD.PredefinedProfileID)})
	}
	if spec.FSLogix.Configured {
		request.FsLogix = nmeapi.NewOptNilHostPoolFsLogixUpdate(*expandHostPoolFSLogixUpdate(spec.FSLogix))
	}
	return request, nil
}

func stringValue(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

func expandHostPoolADUpdate(config hostPoolADConfig) *nmeapi.HostPoolActiveDirectoryUpdate {
	request := &nmeapi.HostPoolActiveDirectoryUpdate{Type: nmeapi.AdConfigTypeEnumDefault}
	if config.PredefinedProfileID != nil {
		request.Type = nmeapi.AdConfigTypeEnumPredefined
		request.PredefinedConfigId = nmeapi.NewOptNilInt32(*config.PredefinedProfileID)
	}
	return request
}

func expandHostPoolFSLogixUpdate(config hostPoolFSLogixConfig) *nmeapi.HostPoolFsLogixUpdate {
	request := &nmeapi.HostPoolFsLogixUpdate{Enable: config.Enabled}
	if config.Enabled && config.PredefinedProfileID != nil {
		request.Type = nmeapi.NewOptNilFsLogixConfigType(nmeapi.FsLogixConfigTypePredefined)
		request.PredefinedConfigId = nmeapi.NewOptNilInt32(*config.PredefinedProfileID)
	}
	return request
}

func flattenHostPoolAD(config *nmeapi.HostPoolActiveDirectory) hostPoolADConfig {
	if config == nil || config.Type != nmeapi.AdConfigTypeEnumPredefined {
		return hostPoolADConfig{}
	}
	if id, ok := config.PredefinedConfigId.Get(); ok {
		return hostPoolADConfig{PredefinedProfileID: &id}
	}
	return hostPoolADConfig{}
}

func flattenHostPoolFSLogix(config *nmeapi.HostPoolFsLogixConfig) hostPoolFSLogixConfig {
	if config == nil {
		return hostPoolFSLogixConfig{}
	}
	result := hostPoolFSLogixConfig{Configured: true, Enabled: config.Enable}
	if config.Enable && config.Type == nmeapi.FsLogixConfigTypePredefined {
		if id, ok := config.PredefinedConfigId.Get(); ok {
			result.PredefinedProfileID = &id
		}
	}
	return result
}

func (api *hostPoolAPI) applyExtendedProperties(ctx context.Context, id azureHostPoolID, current *hostPoolState, desired hostPoolBaseSpec, kind hostPoolKind) error {
	if desired.SessionTimeout != nil && (current == nil || !reflect.DeepEqual(current.SessionTimeout, desired.SessionTimeout)) {
		if _, err := api.client.NmeHostPoolSessionTimeoutsSet(ctx, expandHostPoolSessionTimeout(desired.SessionTimeout), nmeapi.NmeHostPoolSessionTimeoutsSetParams(hostPoolParams(id))); err != nil {
			return err
		}
	}
	if kind == hostPoolKindDynamic && desired.Tracking != nil && (current == nil || !reflect.DeepEqual(current.Tracking, desired.Tracking)) {
		if _, err := api.client.NmeHostPoolUsageTrackingPropertiesUpdate(ctx, expandHostPoolTracking(desired.Tracking), nmeapi.NmeHostPoolUsageTrackingPropertiesUpdateParams(hostPoolParams(id))); err != nil {
			return err
		}
	}
	if desired.Backup != nil && (current == nil || !reflect.DeepEqual(current.Backup, desired.Backup)) {
		if _, err := api.client.NmeHostPoolBackupPropertiesUpdate(ctx, expandHostPoolBackup(desired.Backup), nmeapi.NmeHostPoolBackupPropertiesUpdateParams(hostPoolParams(id))); err != nil {
			return err
		}
	}
	if desired.ConsoleConnect != nil && (current == nil || !reflect.DeepEqual(current.ConsoleConnect, desired.ConsoleConnect)) {
		if _, err := api.client.NmeHostPoolConsoleConnectPropertiesUpdate(ctx, expandHostPoolConsoleConnect(desired.ConsoleConnect), nmeapi.NmeHostPoolConsoleConnectPropertiesUpdateParams(hostPoolParams(id))); err != nil {
			return err
		}
	}
	if err := api.updateScriptedActions(ctx, id, current, desired); err != nil {
		return err
	}
	if err := api.updateVMDeployment(ctx, id, current, desired); err != nil {
		return err
	}
	maxSessionLimitChanged := current != nil && desired.HostPoolType != hostPoolTypePersonal && !samePtr(current.MaxSessionLimit, desired.MaxSessionLimit)
	avdChanged := current == nil || current.FriendlyName != desired.FriendlyName || current.LoadBalancerType != desired.LoadBalancerType || !samePtr(current.AssignmentType, desired.AssignmentType) || maxSessionLimitChanged || !samePtr(current.ValidationEnv, &desired.ValidationEnv) || !samePtr(current.StartVMOnConnect, desired.StartVMOnConnect) || !reflect.DeepEqual(current.AgentUpdate, desired.AgentUpdate)
	descChanged := current != nil && strings.TrimSpace(desired.Description) != "" && current.Description != desired.Description
	if avdChanged || descChanged {
		if err := api.patchAVDProperties(ctx, id, desired); err != nil {
			return err
		}
	}
	if len(desired.Tags) > 0 && (current == nil || !reflect.DeepEqual(current.Tags, desired.Tags)) {
		if err := api.setTags(ctx, id, desired.Tags); err != nil {
			return err
		}
	}
	return nil
}

func (api *hostPoolAPI) updateScriptedActions(ctx context.Context, id azureHostPoolID, current *hostPoolState, desired hostPoolBaseSpec) error {
	if current != nil && current.ScriptedActions != nil && desired.ScriptedActions == nil {
		_, err := api.client.NmeHostPoolScriptedActionsRemove(ctx, hostPoolScriptedActionsRemoveParams(id))
		if isGeneratedNotFoundError(err) {
			return nil
		}
		return err
	}
	if desired.ScriptedActions == nil || (current != nil && reflect.DeepEqual(current.ScriptedActions, desired.ScriptedActions)) {
		return nil
	}
	_, err := api.client.NmeHostPoolScriptedActionsUpdate(ctx, expandHostPoolScriptedActionsAssignment(desired.ScriptedActions), hostPoolScriptedActionsUpdateParams(id))
	return err
}

func (api *hostPoolAPI) updateVMDeployment(ctx context.Context, id azureHostPoolID, current *hostPoolState, desired hostPoolBaseSpec) error {
	if desired.VMDeployment == nil || (current != nil && sameHostPoolVMDeployment(current.VMDeployment, desired.VMDeployment)) {
		return nil
	}
	_, err := api.client.NmeHostPoolVmDeploymentPropertiesUpdate(ctx, expandHostPoolVMDeploymentUpdate(desired.VMDeployment), hostPoolVMDeploymentUpdateParams(id))
	return err
}

func (api *hostPoolAPI) patchAVDProperties(ctx context.Context, id azureHostPoolID, desired hostPoolBaseSpec) error {
	_, err := api.client.NmeHostPoolAvdPropertiesUpdate(ctx, expandHostPoolAVDProperties(desired), nmeapi.NmeHostPoolAvdPropertiesUpdateParams(hostPoolParams(id)))
	return err
}

func (api *hostPoolAPI) setTags(ctx context.Context, id azureHostPoolID, tags map[string]string) error {
	request := &nmeapi.HostPoolTagsUpdate{
		Tags:          nmeapi.HostPoolTagsUpdateTags(tags),
		UpdateObjects: true,
	}
	result, err := api.client.NmeHostPoolTagsSet(ctx, request, nmeapi.NmeHostPoolTagsSetParams(hostPoolParams(id)))
	if err != nil {
		return err
	}
	if result != nil {
		if job, ok := result.UpdateObjectsJob.Get(); ok {
			return waitGeneratedJobID(ctx, api.client, job.ID)
		}
	}
	return nil
}

func expandHostPoolSessionTimeout(cfg *hostPoolSessionTimeoutConfig) *nmeapi.HostPoolSessionTimeout {
	request := &nmeapi.HostPoolSessionTimeout{IsSessionTimeoutsEnabled: cfg.Enabled}
	if cfg.FresetBroken != nil {
		request.FresetBroken = nmeapi.NewOptNilInt32(*cfg.FresetBroken)
	}
	if cfg.MaxIdleTime != nil {
		request.MaxIdleTime = nmeapi.NewOptNilInt32(*cfg.MaxIdleTime)
	}
	if cfg.MaxConnectionTime != nil {
		request.MaxConnectionTime = nmeapi.NewOptNilInt32(*cfg.MaxConnectionTime)
	}
	if cfg.MaxDisconnectionTime != nil {
		request.MaxDisconnectionTime = nmeapi.NewOptNilInt32(*cfg.MaxDisconnectionTime)
	}
	if cfg.RemoteAppLogoffTimeLimit != nil {
		request.RemoteAppLogoffTimeLimit = nmeapi.NewOptNilInt32(*cfg.RemoteAppLogoffTimeLimit)
	}
	return request
}

func flattenHostPoolSessionTimeout(resp *nmeapi.HostPoolSessionTimeout) *hostPoolSessionTimeoutConfig {
	if resp == nil {
		return nil
	}
	cfg := &hostPoolSessionTimeoutConfig{Enabled: resp.IsSessionTimeoutsEnabled}
	if v, ok := resp.FresetBroken.Get(); ok {
		cfg.FresetBroken = &v
	}
	if v, ok := resp.MaxIdleTime.Get(); ok {
		cfg.MaxIdleTime = &v
	}
	if v, ok := resp.MaxConnectionTime.Get(); ok {
		cfg.MaxConnectionTime = &v
	}
	if v, ok := resp.MaxDisconnectionTime.Get(); ok {
		cfg.MaxDisconnectionTime = &v
	}
	if v, ok := resp.RemoteAppLogoffTimeLimit.Get(); ok {
		cfg.RemoteAppLogoffTimeLimit = &v
	}
	return cfg
}

func expandHostPoolTracking(cfg *hostPoolTrackingConfig) *nmeapi.HostPoolTracking {
	request := &nmeapi.HostPoolTracking{}
	if cfg.CPUUsage != nil {
		request.TrackCpuUsage = nmeapi.NewOptNilBool(*cfg.CPUUsage)
	}
	if cfg.RAMUsage != nil {
		request.TrackRamUsage = nmeapi.NewOptNilBool(*cfg.RAMUsage)
	}
	if cfg.AverageActiveSessions != nil {
		request.TrackAverageActiveSessions = nmeapi.NewOptNilBool(*cfg.AverageActiveSessions)
	}
	if cfg.UsageViaLogAnalytics != nil {
		request.TrackUsageViaLogAnalytics = nmeapi.NewOptNilBool(*cfg.UsageViaLogAnalytics)
	}
	return request
}

func flattenHostPoolTracking(resp *nmeapi.HostPoolTracking) *hostPoolTrackingConfig {
	if resp == nil {
		return nil
	}
	cfg := &hostPoolTrackingConfig{}
	if v, ok := resp.TrackCpuUsage.Get(); ok {
		cfg.CPUUsage = &v
	}
	if v, ok := resp.TrackRamUsage.Get(); ok {
		cfg.RAMUsage = &v
	}
	if v, ok := resp.TrackAverageActiveSessions.Get(); ok {
		cfg.AverageActiveSessions = &v
	}
	if v, ok := resp.TrackUsageViaLogAnalytics.Get(); ok {
		cfg.UsageViaLogAnalytics = &v
	}
	return cfg
}

func expandHostPoolBackup(cfg *hostPoolBackupConfig) *nmeapi.HostPoolBackup {
	request := &nmeapi.HostPoolBackup{}
	if strings.TrimSpace(cfg.Mode) != "" {
		request.BackupMode = nmeapi.NewOptNilHostPoolBackupMode(nmeapi.HostPoolBackupMode(strings.TrimSpace(cfg.Mode)))
	}
	if strings.TrimSpace(cfg.PolicyID) != "" {
		request.BackupPolicyId = nmeapi.NewOptNilString(strings.TrimSpace(cfg.PolicyID))
	}
	return request
}

func flattenHostPoolBackup(resp *nmeapi.HostPoolBackup) *hostPoolBackupConfig {
	if resp == nil {
		return nil
	}
	cfg := &hostPoolBackupConfig{}
	if v, ok := resp.BackupMode.Get(); ok {
		cfg.Mode = string(v)
	}
	if v, ok := resp.BackupPolicyId.Get(); ok {
		cfg.PolicyID = v
	}
	return cfg
}

func expandHostPoolConsoleConnect(cfg *hostPoolConsoleConnectConfig) *nmeapi.HostPoolConsoleConnectUpdate {
	request := &nmeapi.HostPoolConsoleConnectUpdate{Enable: nmeapi.NewOptNilBool(cfg.Enabled)}
	if strings.TrimSpace(cfg.Region) != "" {
		request.Region = nmeapi.NewOptNilConsoleConnectLocation(nmeapi.ConsoleConnectLocation(strings.TrimSpace(cfg.Region)))
	}
	return request
}

func flattenHostPoolConsoleConnect(resp *nmeapi.HostPoolConsoleConnect) *hostPoolConsoleConnectConfig {
	if resp == nil {
		return nil
	}
	cfg := &hostPoolConsoleConnectConfig{Enabled: resp.IsEnabled}
	if v, ok := resp.Region.Get(); ok {
		cfg.Region = string(v)
	}
	return cfg
}

func expandHostPoolScriptedActionsAssignment(cfg *hostPoolScriptedActionsConfig) *nmeapi.HostPoolScriptedActionsAssignment {
	request := &nmeapi.HostPoolScriptedActionsAssignment{}
	if cfg != nil && cfg.ProfileID != 0 {
		request.ProfileId = nmeapi.NewOptNilInt32(cfg.ProfileID)
	}
	return request
}

func flattenHostPoolScriptedActions(resp *nmeapi.HostPoolScriptedActionsAssignment) *hostPoolScriptedActionsConfig {
	if resp == nil {
		return nil
	}
	profileID, ok := resp.ProfileId.Get()
	if !ok || profileID == 0 {
		return nil
	}
	return &hostPoolScriptedActionsConfig{ProfileID: profileID}
}

func expandHostPoolVMDeploymentUpdate(cfg *hostPoolVMDeploymentConfig) *nmeapi.HostPoolVmDeploymentUpdate {
	request := &nmeapi.HostPoolVmDeploymentUpdate{}
	if cfg == nil {
		return request
	}
	if cfg.AcceleratedNetworkingEnabled != nil {
		request.IsAcceleratedNetworkingEnabled = nmeapi.NewOptNilBool(*cfg.AcceleratedNetworkingEnabled)
	}
	if cfg.ForceVMRestart != nil {
		request.ForceVMRestart = nmeapi.NewOptNilBool(*cfg.ForceVMRestart)
	}
	if cfg.EnableTimezoneRedirection != nil {
		request.EnableTimezoneRedirection = nmeapi.NewOptNilBool(*cfg.EnableTimezoneRedirection)
	}
	if cfg.VMTimezone != nil {
		request.VmTimezone = nmeapi.NewOptNilString(*cfg.VMTimezone)
	}
	if cfg.InstallGPUDrivers != nil {
		request.InstallGPUDrivers = nmeapi.NewOptNilBool(*cfg.InstallGPUDrivers)
	}
	if cfg.UseAvailabilityZones != nil {
		request.UseAvailabilityZones = nmeapi.NewOptNilBool(*cfg.UseAvailabilityZones)
	}
	if cfg.ShadowUserAssignments != nil {
		request.ShadowUserAssignments = nmeapi.NewOptNilHostPoolAssignmentArray(expandHostPoolShadowUserAssignments(cfg.ShadowUserAssignments))
	}
	if cfg.IsShadowUsersEnabled != nil {
		request.IsShadowUsersEnabled = nmeapi.NewOptNilBool(*cfg.IsShadowUsersEnabled)
	}
	if cfg.EnableVMDeallocation != nil {
		request.EnableVmDeallocation = nmeapi.NewOptNilBool(*cfg.EnableVMDeallocation)
	}
	if cfg.InstallCertificates != nil {
		request.InstallCertificates = nmeapi.NewOptNilBool(*cfg.InstallCertificates)
	}
	if cfg.RDPShortpath != nil {
		request.RdpShortpath = nmeapi.NewOptNilRdpShortpathOption(nmeapi.RdpShortpathOption(*cfg.RDPShortpath))
	}
	if cfg.ComplianceEnforcement != nil {
		request.ComplianceEnforcement = nmeapi.NewOptNilComplianceEnforcement(nmeapi.ComplianceEnforcement(*cfg.ComplianceEnforcement))
	}
	if cfg.ComplianceTimeout != nil {
		request.ComplianceTimeout = nmeapi.NewOptNilInt32(*cfg.ComplianceTimeout)
	}
	if cfg.EntraIDGroups != nil {
		request.EntraIdGroups = nmeapi.NewOptNilUUIDArray(cfg.EntraIDGroups)
	}
	if cfg.EntraDeviceTimeoutInMinutes != nil {
		request.EntraDeviceTimeoutInMinutes = nmeapi.NewOptNilInt32(*cfg.EntraDeviceTimeoutInMinutes)
	}
	if cfg.PreferredDiskControllerType != nil {
		request.PreferredDiskControllerType = nmeapi.NewOptNilDiskControllerType(nmeapi.DiskControllerType(*cfg.PreferredDiskControllerType))
	}
	if cfg.ProximityPlacementGroupIDs != nil {
		request.ProximityPlacementGroupIds = nmeapi.NewOptNilStringArray(cfg.ProximityPlacementGroupIDs)
	}
	if cfg.ApplicationSecurityGroupIDs != nil {
		request.ApplicationSecurityGroupIds = nmeapi.NewOptNilStringArray(cfg.ApplicationSecurityGroupIDs)
	}
	if cfg.UserAssignedIdentityIDs != nil {
		request.UserAssignedIdentityIds = nmeapi.NewOptNilStringArray(cfg.UserAssignedIdentityIDs)
	}
	if cfg.AlwaysPromptForPassword != nil {
		request.AlwaysPromptForPassword = nmeapi.NewOptNilBool(*cfg.AlwaysPromptForPassword)
	}
	if cfg.SecurityType != nil {
		request.SecurityType = nmeapi.NewOptNilSecurityType(nmeapi.SecurityType(*cfg.SecurityType))
	}
	if cfg.SecureBootEnabled != nil {
		request.SecureBootEnabled = nmeapi.NewOptNilBool(*cfg.SecureBootEnabled)
	}
	if cfg.VTpmEnabled != nil {
		request.VTpmEnabled = nmeapi.NewOptNilBool(*cfg.VTpmEnabled)
	}
	if cfg.IntegrityMonitoring != nil {
		request.IntegrityMonitoring = nmeapi.NewOptNilBool(*cfg.IntegrityMonitoring)
	}
	if cfg.UseDedicatedHosts != nil {
		request.UseDedicatedHosts = nmeapi.NewOptNilBool(*cfg.UseDedicatedHosts)
	}
	if cfg.DedicatedHostGroupID != nil {
		request.DedicatedHostGroupId = nmeapi.NewOptNilString(*cfg.DedicatedHostGroupID)
	}
	if cfg.DedicatedHostID != nil {
		request.DedicatedHostId = nmeapi.NewOptNilString(*cfg.DedicatedHostID)
	}
	if cfg.EncryptionAtHost != nil {
		request.EncryptionAtHost = nmeapi.NewOptNilBool(*cfg.EncryptionAtHost)
	}
	if cfg.ConfidentialDiskEncryption != nil {
		request.ConfidentialDiskEncryption = nmeapi.NewOptNilBool(*cfg.ConfidentialDiskEncryption)
	}
	if cfg.DiskEncryptionSetIDs != nil {
		request.DiskEncryptionSetsIds = nmeapi.NewOptNilStringArray(cfg.DiskEncryptionSetIDs)
	}
	if cfg.BootDiagnosticsEnabled != nil {
		request.BootDiagEnabled = nmeapi.NewOptNilBool(*cfg.BootDiagnosticsEnabled)
	}
	if cfg.BootDiagnosticsStorageIDs != nil {
		request.BootDiagStorageAccountsIds = nmeapi.NewOptNilStringArray(cfg.BootDiagnosticsStorageIDs)
	}
	if cfg.Watermarking != nil {
		request.Watermarking = nmeapi.NewOptNilWatermarkingProperties(expandHostPoolWatermarking(cfg.Watermarking))
	}
	if cfg.RunAppPolicies != nil {
		request.RunAppPolicies = nmeapi.NewOptNilBool(*cfg.RunAppPolicies)
	}
	if cfg.CapacityReservationGroupIDs != nil {
		request.CapacityReservationGroupsIds = nmeapi.NewOptNilStringArray(cfg.CapacityReservationGroupIDs)
	}
	if cfg.PatchOrchestration != nil {
		request.PatchOrchestration = nmeapi.NewOptNilPatchOrchestration(nmeapi.PatchOrchestration(*cfg.PatchOrchestration))
	}
	if cfg.EnableHEVC != nil {
		request.EnableHEVC = nmeapi.NewOptNilBool(*cfg.EnableHEVC)
	}
	if cfg.EnableAppVClientService != nil {
		request.EnableAppvClientService = nmeapi.NewOptNilBool(*cfg.EnableAppVClientService)
	}
	return request
}

func expandHostPoolShadowUserAssignments(cfg []hostPoolShadowUserAssignmentConfig) []nmeapi.HostPoolAssignment {
	result := make([]nmeapi.HostPoolAssignment, 0, len(cfg))
	for _, assignment := range cfg {
		result = append(result, nmeapi.HostPoolAssignment{
			ObjectId:   strings.TrimSpace(assignment.ObjectID),
			ObjectType: nmeapi.HostPoolAdObjectType(strings.TrimSpace(assignment.ObjectType)),
		})
	}
	return result
}

func expandHostPoolWatermarking(cfg *hostPoolWatermarkingConfig) nmeapi.WatermarkingProperties {
	result := nmeapi.WatermarkingProperties{}
	if cfg.Enabled != nil {
		result.Enabled = *cfg.Enabled
	}
	if cfg.Scale != nil {
		result.Scale = *cfg.Scale
	}
	if cfg.Opacity != nil {
		result.Opacity = *cfg.Opacity
	}
	if cfg.WidthFactor != nil {
		result.WidthFactor = *cfg.WidthFactor
	}
	if cfg.HeightFactor != nil {
		result.HeightFactor = *cfg.HeightFactor
	}
	return result
}

func flattenHostPoolVMDeployment(resp *nmeapi.HostPoolVmDeployment) *hostPoolVMDeploymentConfig {
	if resp == nil {
		return nil
	}
	result := &hostPoolVMDeploymentConfig{
		AcceleratedNetworkingEnabled: ptr(resp.IsAcceleratedNetworkingEnabled),
		ForceVMRestart:               ptr(resp.ForceVMRestart),
		EnableTimezoneRedirection:    ptr(resp.EnableTimezoneRedirection),
		InstallGPUDrivers:            ptr(resp.InstallGPUDrivers),
		UseAvailabilityZones:         ptr(resp.UseAvailabilityZones),
		ShadowUserAssignments:        flattenHostPoolShadowUserAssignments(resp.ShadowUserAssignments),
		IsShadowUsersEnabled:         ptr(resp.IsShadowUsersEnabled),
		EnableVMDeallocation:         ptr(resp.EnableVmDeallocation),
		InstallCertificates:          ptr(resp.InstallCertificates),
		RDPShortpath:                 ptr(string(resp.RdpShortpath)),
		ComplianceEnforcement:        ptr(string(resp.ComplianceEnforcement)),
		EntraIDGroups:                resp.EntraIdGroups,
		EntraDeviceTimeoutInMinutes:  ptr(resp.EntraDeviceTimeoutInMinutes),
		PreferredDiskControllerType:  ptr(string(resp.PreferredDiskControllerType)),
		AlwaysPromptForPassword:      boolPtrFromOptNil(resp.AlwaysPromptForPassword),
		SecurityType:                 ptr(string(resp.SecurityType)),
		SecureBootEnabled:            boolPtrFromOptNil(resp.SecureBootEnabled),
		VTpmEnabled:                  boolPtrFromOptNil(resp.VTpmEnabled),
		IntegrityMonitoring:          boolPtrFromOptNil(resp.IntegrityMonitoring),
		UseDedicatedHosts:            boolPtrFromOptNil(resp.UseDedicatedHosts),
		DedicatedHostGroupID:         stringPtrFromOptNil(resp.DedicatedHostGroupId),
		DedicatedHostID:              stringPtrFromOptNil(resp.DedicatedHostId),
		EncryptionAtHost:             ptr(resp.EncryptionAtHost),
		ConfidentialDiskEncryption:   ptr(resp.ConfidentialDiskEncryption),
		DiskEncryptionSetIDs:         stringArrayFromOptNil(resp.DiskEncryptionSetsIds),
		BootDiagnosticsEnabled:       ptr(resp.BootDiagEnabled),
		BootDiagnosticsStorageIDs:    stringArrayFromOptNil(resp.BootDiagStorageAccountsIds),
		RunAppPolicies:               boolPtrFromOptNil(resp.RunAppPolicies),
		CapacityReservationGroupIDs:  stringArrayFromOptNil(resp.CapacityReservationGroupsIds),
		PatchOrchestration:           ptr(string(resp.PatchOrchestration)),
		EnableHEVC:                   boolPtrFromOptNil(resp.EnableHEVC),
		EnableAppVClientService:      ptr(resp.EnableAppvClientService),
	}
	if value, ok := resp.VmTimezone.Get(); ok {
		result.VMTimezone = &value
	}
	if value, ok := resp.Watermarking.Get(); ok {
		result.Watermarking = flattenHostPoolWatermarking(value)
	}
	if value, ok := resp.ComplianceTimeout.Get(); ok {
		result.ComplianceTimeout = &value
	}
	if value, ok := resp.ProximityPlacementGroupIds.Get(); ok {
		result.ProximityPlacementGroupIDs = value
	}
	if value, ok := resp.ApplicationSecurityGroupIds.Get(); ok {
		result.ApplicationSecurityGroupIDs = value
	}
	if value, ok := resp.UserAssignedIdentityIds.Get(); ok {
		result.UserAssignedIdentityIDs = value
	}
	return result
}

func flattenHostPoolShadowUserAssignments(resp []nmeapi.HostPoolAssignment) []hostPoolShadowUserAssignmentConfig {
	if resp == nil {
		return nil
	}
	result := make([]hostPoolShadowUserAssignmentConfig, 0, len(resp))
	for _, assignment := range resp {
		result = append(result, hostPoolShadowUserAssignmentConfig{
			ObjectID:   assignment.ObjectId,
			ObjectType: string(assignment.ObjectType),
		})
	}
	return result
}

func flattenHostPoolWatermarking(resp nmeapi.WatermarkingProperties) *hostPoolWatermarkingConfig {
	return &hostPoolWatermarkingConfig{
		Enabled:      ptr(resp.Enabled),
		Scale:        ptr(resp.Scale),
		Opacity:      ptr(resp.Opacity),
		WidthFactor:  ptr(resp.WidthFactor),
		HeightFactor: ptr(resp.HeightFactor),
	}
}

func expandHostPoolAVDProperties(spec hostPoolBaseSpec) *nmeapi.ArmHostPoolProperties {
	request := &nmeapi.ArmHostPoolProperties{
		Description:      nmeapi.NewOptNilString(strings.TrimSpace(spec.Description)),
		FriendlyName:     nmeapi.NewOptNilString(strings.TrimSpace(spec.FriendlyName)),
		LoadBalancerType: nmeapi.NewOptNilHostLoadBalancingEnum(nmeapi.HostLoadBalancingEnum(strings.TrimSpace(spec.LoadBalancerType))),
		ValidationEnv:    nmeapi.NewOptNilBool(spec.ValidationEnv),
	}
	if spec.HostPoolType != hostPoolTypePersonal && spec.MaxSessionLimit != nil {
		request.MaxSessionLimit = nmeapi.NewOptNilInt32(*spec.MaxSessionLimit)
	}
	if spec.HostPoolType == hostPoolTypePersonal && spec.AssignmentType != nil {
		request.AssignmentType = nmeapi.NewOptNilPersonalHostPoolAssignmentType(nmeapi.PersonalHostPoolAssignmentType(strings.TrimSpace(*spec.AssignmentType)))
	}
	if spec.StartVMOnConnect != nil {
		request.StartVMOnConnect = nmeapi.NewOptNilBool(*spec.StartVMOnConnect)
	}
	if spec.AgentUpdate != nil {
		request.AgentUpdate = nmeapi.NewOptNilAvdAgentUpdate(expandHostPoolAgentUpdate(spec.AgentUpdate))
	}
	return request
}

func flattenHostPoolAVDPropertiesIntoState(state *hostPoolState, resp *nmeapi.ArmHostPoolProperties) {
	if resp == nil {
		return
	}
	if v, ok := resp.FriendlyName.Get(); ok {
		state.FriendlyName = v
	}
	if v, ok := resp.LoadBalancerType.Get(); ok {
		state.LoadBalancerType = string(v)
	}
	if v, ok := resp.AssignmentType.Get(); ok {
		value := string(v)
		state.AssignmentType = &value
	}
	if v, ok := resp.MaxSessionLimit.Get(); ok {
		state.MaxSessionLimit = &v
	}
	if v, ok := resp.ValidationEnv.Get(); ok {
		state.ValidationEnv = &v
	}
	if v, ok := resp.StartVMOnConnect.Get(); ok {
		state.StartVMOnConnect = &v
	}
	if v, ok := resp.AgentUpdate.Get(); ok {
		state.AgentUpdate = flattenHostPoolAgentUpdate(v)
	}
}

func expandHostPoolAgentUpdate(cfg *hostPoolAgentUpdateConfig) nmeapi.AvdAgentUpdate {
	result := nmeapi.AvdAgentUpdate{
		Type: nmeapi.AvdAgentUpdateTypeEnum(strings.TrimSpace(cfg.Type)),
	}
	if cfg.UseSessionHostLocalTime != nil {
		result.UseSessionHostLocalTime = *cfg.UseSessionHostLocalTime
	}
	if cfg.PowerOnHostsInMaintenanceWindow != nil {
		result.PowerOnHostsInMaintenanceWindow = *cfg.PowerOnHostsInMaintenanceWindow
	}
	if cfg.ExcludeDrainModeHosts != nil {
		result.ExcludeDrainModeHosts = *cfg.ExcludeDrainModeHosts
	}
	if strings.TrimSpace(cfg.TimeZone) != "" {
		result.MaintenanceWindowTimeZone = nmeapi.NewOptNilString(strings.TrimSpace(cfg.TimeZone))
	}
	if cfg.PrimaryWindow != nil {
		result.PrimaryWindow = nmeapi.NewOptNilAvdAgentMaintenanceWindow(expandHostPoolAgentWindow(cfg.PrimaryWindow))
	}
	if cfg.SecondaryWindow != nil {
		result.SecondaryWindow = nmeapi.NewOptNilAvdAgentMaintenanceWindow(expandHostPoolAgentWindow(cfg.SecondaryWindow))
	}
	return result
}

func flattenHostPoolAgentUpdate(v nmeapi.AvdAgentUpdate) *hostPoolAgentUpdateConfig {
	cfg := &hostPoolAgentUpdateConfig{
		Type:                            string(v.Type),
		UseSessionHostLocalTime:         &v.UseSessionHostLocalTime,
		PowerOnHostsInMaintenanceWindow: &v.PowerOnHostsInMaintenanceWindow,
		ExcludeDrainModeHosts:           &v.ExcludeDrainModeHosts,
	}
	if tz, ok := v.MaintenanceWindowTimeZone.Get(); ok {
		cfg.TimeZone = tz
	}
	if w, ok := v.PrimaryWindow.Get(); ok {
		cfg.PrimaryWindow = &hostPoolAgentWindow{DayOfWeek: int32(w.DayOfWeek), Hour: w.Hour}
	}
	if w, ok := v.SecondaryWindow.Get(); ok {
		cfg.SecondaryWindow = &hostPoolAgentWindow{DayOfWeek: int32(w.DayOfWeek), Hour: w.Hour}
	}
	return cfg
}

func expandHostPoolAgentWindow(w *hostPoolAgentWindow) nmeapi.AvdAgentMaintenanceWindow {
	return nmeapi.AvdAgentMaintenanceWindow{
		DayOfWeek: nmeapi.DayOfWeek(w.DayOfWeek),
		Hour:      w.Hour,
	}
}

func flattenHostPoolAutoScale(config *nmeapi.DynamicPoolConfiguration) hostPoolAutoScaleConfig {
	result := hostPoolAutoScaleConfig{
		Enabled:    config.IsEnabled,
		VMTemplate: flattenHostPoolVMTemplate(config.VmTemplate),
	}
	if timezone, ok := config.TimezoneId.Get(); ok {
		result.TimezoneID = timezone
	}
	return result
}

func flattenHostPoolVMTemplate(template nmeapi.VmTemplateParams) hostPoolVMTemplate {
	result := hostPoolVMTemplate{}
	if v, ok := template.Prefix.Get(); ok {
		result.Prefix = v
	}
	if v, ok := template.Size.Get(); ok {
		result.Size = v
	}
	if v, ok := template.Image.Get(); ok {
		result.Image = v
	}
	if v, ok := template.StorageType.Get(); ok {
		result.StorageType = v
	}
	if v, ok := template.ResourceGroupId.Get(); ok {
		result.ResourceGroupID = v
	}
	if v, ok := template.NetworkId.Get(); ok {
		result.NetworkID = v
	}
	if v, ok := template.Subnet.Get(); ok {
		result.Subnet = v
	}
	if v, ok := template.DiskSize.Get(); ok {
		result.DiskSize = &v
	}
	if v, ok := template.DiskPerformanceTier.Get(); ok {
		result.DiskPerformanceTier = v
	}
	if v, ok := template.HasEphemeralOSDisk.Get(); ok {
		result.HasEphemeralOSDisk = &v
	}
	if v, ok := template.EphemeralOSDiskPlacement.Get(); ok {
		result.EphemeralOSDiskPlacement = string(v)
	}
	return result
}

func dynamicPoolConfigurationFromProfile(profile nmeapi.AutoScaleProfile, config hostPoolAutoScaleConfig, enabled bool) (nmeapi.DynamicPoolConfiguration, error) {
	result := nmeapi.DynamicPoolConfiguration{
		IsEnabled:            enabled,
		TimezoneId:           nmeapi.NewOptNilString(strings.TrimSpace(config.TimezoneID)),
		VmTemplate:           expandHostPoolVMTemplate(config.VMTemplate),
		ScalingMode:          profile.Mode,
		ReImageUsedHostsMode: nmeapi.ReImageUsedHostsModeDisabled,
	}

	switch profile.Mode {
	case nmeapi.ScalingModeEnumDefault:
		cfg, ok := profile.Default.Get()
		if !ok {
			return result, fmt.Errorf("auto-scale profile %d is missing default configuration", profile.ID)
		}
		applyDefaultAutoScaleProfile(&result, cfg)
	case nmeapi.ScalingModeEnumUserDriven:
		cfg, ok := profile.UserDriven.Get()
		if !ok {
			return result, fmt.Errorf("auto-scale profile %d is missing user-driven configuration", profile.ID)
		}
		applyUserDrivenAutoScaleProfile(&result, cfg)
	case nmeapi.ScalingModeEnumWorkingHours:
		cfg, ok := profile.WorkingHours.Get()
		if !ok {
			return result, fmt.Errorf("auto-scale profile %d is missing working-hours configuration", profile.ID)
		}
		applyWorkingHoursAutoScaleProfile(&result, cfg)
	default:
		return result, fmt.Errorf("unsupported auto-scale profile mode %q", profile.Mode)
	}
	return result, nil
}

func applyDefaultAutoScaleProfile(result *nmeapi.DynamicPoolConfiguration, cfg nmeapi.AutoScaleDefaultConfiguration) {
	result.AutoScaleMethod = cfg.AutoScaleMethod
	result.IsSingleUserDesktop = false
	result.ActiveHostType = cfg.Size.ActiveHostType
	result.HostPoolCapacity = cfg.Size.HostPoolCapacity
	result.MinActiveHostsCount = cfg.Size.MinActiveHostsCount
	result.BurstCapacity = cfg.Size.BurstCapacity
	result.ScaleInAggressiveness = cfg.ScaleInPolicy.Aggressiveness
	result.ScaleInRestriction = cfg.ScaleInPolicy.Restriction
	result.RemoveMessaging = cfg.ScaleInPolicy.Messaging
	result.PreStageHosts = cfg.PreStage
	result.AutoHeal = cfg.AutoHeal
	result.AutoScaleTriggers = nmeapi.NewOptNilDynamicPoolTriggerInfoArray(cfg.Triggers)
	result.RollingDrainMode = nmeapi.NewOptNilRollingDrainModeConfiguration(cfg.RollingDrainMode)
	applyLegacyTriggerFields(result, cfg.Triggers)
	applySharedAVDProperties(result, cfg.AvdProperties)
}

func applyUserDrivenAutoScaleProfile(result *nmeapi.DynamicPoolConfiguration, cfg nmeapi.AutoScaleUserDrivenConfiguration) {
	result.IsSingleUserDesktop = true
	result.AutoHeal = cfg.AutoHeal
	result.AutoScaleTriggers = nmeapi.NewOptNilDynamicPoolTriggerInfoArray(cfg.Triggers)
	result.UserDrivenPreStageHosts = nmeapi.NewOptNilUserDrivenPreStageHostsConfiguration(cfg.PreStageHosts)
	applyLegacyTriggerFields(result, cfg.Triggers)
}

func applyWorkingHoursAutoScaleProfile(result *nmeapi.DynamicPoolConfiguration, cfg nmeapi.AutoScaleWorkingHoursConfiguration) {
	result.IsSingleUserDesktop = true
	result.ScaleInAggressiveness = cfg.ScaleInPolicy.Aggressiveness
	result.RemoveMessaging = cfg.ScaleInPolicy.Messaging
	result.WorkingHoursScaleOutBehavior = nmeapi.NewOptNilWorkingHoursScalingBehaviorEnum(cfg.PowerTiming.PowerOnTiming)
	result.WorkingHoursScaleInBehavior = nmeapi.NewOptNilWorkingHoursScalingBehaviorEnum(cfg.PowerTiming.PowerOffTiming)
	result.AutoHeal = cfg.AutoHeal
	result.AutoScaleTriggers = nmeapi.NewOptNilDynamicPoolTriggerInfoArray(cfg.Triggers)
	result.UserDrivenPreStageHosts = nmeapi.NewOptNilUserDrivenPreStageHostsConfiguration(nmeapi.UserDrivenPreStageHostsConfiguration{
		Enable: false,
	})
	applyLegacyTriggerFields(result, cfg.Triggers)
}

func applySharedAVDProperties(result *nmeapi.DynamicPoolConfiguration, props nmeapi.SharedAvdProperties) {
	_ = result
	_ = props
}

func applyLegacyTriggerFields(result *nmeapi.DynamicPoolConfiguration, triggers []nmeapi.DynamicPoolTriggerInfo) {
	if len(triggers) == 0 {
		return
	}

	first := triggers[0]
	result.AutoScaleCriteria = nmeapi.NewOptNilAutoScaleCriteriaType(first.TriggerType)
	if value, ok := first.AverageSessions.Get(); ok {
		result.ActiveSessionsScaleCriteria = nmeapi.NewOptNilActiveSessionsConfiguration(value)
	}
	if value, ok := first.AvailableSessions.Get(); ok {
		result.AvailableUserSessionsScaleCriteria = nmeapi.NewOptNilAvailableUserSessionsConfiguration(value)
	}
	if value, ok := first.CPU.Get(); ok {
		result.HostUsageScaleCriteria = nmeapi.NewOptNilHostUsageConfiguration(value)
	}
	if value, ok := first.RAM.Get(); ok {
		result.HostUsageScaleCriteria = nmeapi.NewOptNilHostUsageConfiguration(value)
	}
	if value, ok := first.UserDriven.Get(); ok {
		result.UserDriven = nmeapi.NewOptNilUserDrivenConfiguration(value)
	}
}

func expandHostPoolVMTemplate(template hostPoolVMTemplate) nmeapi.VmTemplateParams {
	result := nmeapi.VmTemplateParams{}
	if strings.TrimSpace(template.Prefix) != "" {
		result.Prefix = nmeapi.NewOptNilString(strings.TrimSpace(template.Prefix))
	}
	if strings.TrimSpace(template.Size) != "" {
		result.Size = nmeapi.NewOptNilString(strings.TrimSpace(template.Size))
	}
	if strings.TrimSpace(template.Image) != "" {
		result.Image = nmeapi.NewOptNilString(strings.TrimSpace(template.Image))
	}
	if strings.TrimSpace(template.StorageType) != "" {
		result.StorageType = nmeapi.NewOptNilString(strings.TrimSpace(template.StorageType))
	}
	if strings.TrimSpace(template.ResourceGroupID) != "" {
		result.ResourceGroupId = nmeapi.NewOptNilString(strings.TrimSpace(template.ResourceGroupID))
	}
	if strings.TrimSpace(template.NetworkID) != "" {
		result.NetworkId = nmeapi.NewOptNilString(strings.TrimSpace(template.NetworkID))
	}
	if strings.TrimSpace(template.Subnet) != "" {
		result.Subnet = nmeapi.NewOptNilString(strings.TrimSpace(template.Subnet))
	}
	if template.DiskSize != nil {
		result.DiskSize = nmeapi.NewOptNilInt32(*template.DiskSize)
	}
	if strings.TrimSpace(template.DiskPerformanceTier) != "" {
		result.DiskPerformanceTier = nmeapi.NewOptNilString(strings.TrimSpace(template.DiskPerformanceTier))
	}
	if template.HasEphemeralOSDisk != nil {
		result.HasEphemeralOSDisk = nmeapi.NewOptNilBool(*template.HasEphemeralOSDisk)
	}
	if strings.TrimSpace(template.EphemeralOSDiskPlacement) != "" {
		result.EphemeralOSDiskPlacement = nmeapi.NewOptNilEphemeralOSDiskPlacementEnum(nmeapi.EphemeralOSDiskPlacementEnum(template.EphemeralOSDiskPlacement))
	}
	return result
}

func sameADConfig(a, b hostPoolADConfig) bool {
	return samePtr(a.PredefinedProfileID, b.PredefinedProfileID)
}

func sameFSLogixConfig(a, b hostPoolFSLogixConfig) bool {
	return a.Enabled == b.Enabled && samePtr(a.PredefinedProfileID, b.PredefinedProfileID)
}

func hasAutoScaleAssignment(assignments []nmeapi.AutoScaleProfileAssignment, profileID int32) bool {
	for _, assignment := range assignments {
		if assignment.ProfileId == profileID {
			return true
		}
	}
	return false
}

func sameHostPoolVMDeployment(current, desired *hostPoolVMDeploymentConfig) bool {
	if desired == nil {
		return true
	}
	if current == nil {
		return false
	}
	return sameDesiredPtr(current.AcceleratedNetworkingEnabled, desired.AcceleratedNetworkingEnabled) &&
		sameDesiredPtr(current.ForceVMRestart, desired.ForceVMRestart) &&
		sameDesiredPtr(current.EnableTimezoneRedirection, desired.EnableTimezoneRedirection) &&
		sameDesiredPtr(current.VMTimezone, desired.VMTimezone) &&
		sameDesiredPtr(current.InstallGPUDrivers, desired.InstallGPUDrivers) &&
		sameDesiredPtr(current.UseAvailabilityZones, desired.UseAvailabilityZones) &&
		sameDesiredSlice(current.ShadowUserAssignments, desired.ShadowUserAssignments) &&
		sameDesiredPtr(current.IsShadowUsersEnabled, desired.IsShadowUsersEnabled) &&
		sameDesiredPtr(current.EnableVMDeallocation, desired.EnableVMDeallocation) &&
		sameDesiredPtr(current.InstallCertificates, desired.InstallCertificates) &&
		sameDesiredPtr(current.RDPShortpath, desired.RDPShortpath) &&
		sameDesiredPtr(current.ComplianceEnforcement, desired.ComplianceEnforcement) &&
		sameDesiredPtr(current.ComplianceTimeout, desired.ComplianceTimeout) &&
		sameDesiredSlice(current.EntraIDGroups, desired.EntraIDGroups) &&
		sameDesiredPtr(current.EntraDeviceTimeoutInMinutes, desired.EntraDeviceTimeoutInMinutes) &&
		sameDesiredPtr(current.PreferredDiskControllerType, desired.PreferredDiskControllerType) &&
		sameDesiredSlice(current.ProximityPlacementGroupIDs, desired.ProximityPlacementGroupIDs) &&
		sameDesiredSlice(current.ApplicationSecurityGroupIDs, desired.ApplicationSecurityGroupIDs) &&
		sameDesiredSlice(current.UserAssignedIdentityIDs, desired.UserAssignedIdentityIDs) &&
		sameDesiredPtr(current.AlwaysPromptForPassword, desired.AlwaysPromptForPassword) &&
		sameDesiredPtr(current.SecurityType, desired.SecurityType) &&
		sameDesiredPtr(current.SecureBootEnabled, desired.SecureBootEnabled) &&
		sameDesiredPtr(current.VTpmEnabled, desired.VTpmEnabled) &&
		sameDesiredPtr(current.IntegrityMonitoring, desired.IntegrityMonitoring) &&
		sameDesiredPtr(current.UseDedicatedHosts, desired.UseDedicatedHosts) &&
		sameDesiredPtr(current.DedicatedHostGroupID, desired.DedicatedHostGroupID) &&
		sameDesiredPtr(current.DedicatedHostID, desired.DedicatedHostID) &&
		sameDesiredPtr(current.EncryptionAtHost, desired.EncryptionAtHost) &&
		sameDesiredPtr(current.ConfidentialDiskEncryption, desired.ConfidentialDiskEncryption) &&
		sameDesiredSlice(current.DiskEncryptionSetIDs, desired.DiskEncryptionSetIDs) &&
		sameDesiredPtr(current.BootDiagnosticsEnabled, desired.BootDiagnosticsEnabled) &&
		sameDesiredSlice(current.BootDiagnosticsStorageIDs, desired.BootDiagnosticsStorageIDs) &&
		sameHostPoolWatermarking(current.Watermarking, desired.Watermarking) &&
		sameDesiredPtr(current.RunAppPolicies, desired.RunAppPolicies) &&
		sameDesiredSlice(current.CapacityReservationGroupIDs, desired.CapacityReservationGroupIDs) &&
		sameDesiredPtr(current.PatchOrchestration, desired.PatchOrchestration) &&
		sameDesiredPtr(current.EnableHEVC, desired.EnableHEVC) &&
		sameDesiredPtr(current.EnableAppVClientService, desired.EnableAppVClientService)
}

func sameHostPoolWatermarking(current, desired *hostPoolWatermarkingConfig) bool {
	if desired == nil {
		return true
	}
	if current == nil {
		return false
	}
	return sameDesiredPtr(current.Enabled, desired.Enabled) &&
		sameDesiredPtr(current.Scale, desired.Scale) &&
		sameDesiredPtr(current.Opacity, desired.Opacity) &&
		sameDesiredPtr(current.WidthFactor, desired.WidthFactor) &&
		sameDesiredPtr(current.HeightFactor, desired.HeightFactor)
}

func hostPoolParams(id azureHostPoolID) nmeapi.NmeHostPoolGetParams {
	return nmeapi.NmeHostPoolGetParams{
		SubscriptionId: id.SubscriptionID,
		ResourceGroup:  id.ResourceGroup,
		HostPoolName:   id.Name,
	}
}

func hostPoolAutoScaleParams(id azureHostPoolID) nmeapi.NmeHostPoolAutoScaleGetParams {
	return nmeapi.NmeHostPoolAutoScaleGetParams{
		SubscriptionId: id.SubscriptionID,
		ResourceGroup:  id.ResourceGroup,
		HostPoolName:   id.Name,
	}
}

func hostPoolScriptedActionsGetParams(id azureHostPoolID) nmeapi.NmeHostPoolScriptedActionsGetParams {
	return nmeapi.NmeHostPoolScriptedActionsGetParams{
		SubscriptionId: id.SubscriptionID,
		ResourceGroup:  id.ResourceGroup,
		HostPoolName:   id.Name,
	}
}

func hostPoolScriptedActionsUpdateParams(id azureHostPoolID) nmeapi.NmeHostPoolScriptedActionsUpdateParams {
	return nmeapi.NmeHostPoolScriptedActionsUpdateParams{
		SubscriptionId: id.SubscriptionID,
		ResourceGroup:  id.ResourceGroup,
		HostPoolName:   id.Name,
	}
}

func hostPoolScriptedActionsRemoveParams(id azureHostPoolID) nmeapi.NmeHostPoolScriptedActionsRemoveParams {
	return nmeapi.NmeHostPoolScriptedActionsRemoveParams{
		SubscriptionId: id.SubscriptionID,
		ResourceGroup:  id.ResourceGroup,
		HostPoolName:   id.Name,
	}
}

func hostPoolVMDeploymentGetParams(id azureHostPoolID) nmeapi.NmeHostPoolVmDeploymentPropertiesGetParams {
	return nmeapi.NmeHostPoolVmDeploymentPropertiesGetParams{
		SubscriptionId: id.SubscriptionID,
		ResourceGroup:  id.ResourceGroup,
		HostPoolName:   id.Name,
	}
}

func hostPoolVMDeploymentUpdateParams(id azureHostPoolID) nmeapi.NmeHostPoolVmDeploymentPropertiesUpdateParams {
	return nmeapi.NmeHostPoolVmDeploymentPropertiesUpdateParams{
		SubscriptionId: id.SubscriptionID,
		ResourceGroup:  id.ResourceGroup,
		HostPoolName:   id.Name,
	}
}
