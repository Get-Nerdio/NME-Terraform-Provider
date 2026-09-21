package provider

import (
	"strings"

	"github.com/google/uuid"
)

type hostPoolKind string

type hostPoolType string

type hostPoolAppGroupType string

const (
	hostPoolKindStatic  hostPoolKind = "static"
	hostPoolKindDynamic hostPoolKind = "dynamic"

	hostPoolTypePersonal hostPoolType = "Personal"
	hostPoolTypePooled   hostPoolType = "Pooled"

	hostPoolAppGroupTypeDesktop   hostPoolAppGroupType = "Desktop"
	hostPoolAppGroupTypeRemoteApp hostPoolAppGroupType = "RemoteApp"
)

type hostPoolBaseSpec struct {
	ID               azureHostPoolID
	WorkspaceID      azureWorkspaceID
	Description      string
	FriendlyName     string
	HostPoolType     hostPoolType
	AppGroupType     hostPoolAppGroupType
	LoadBalancerType string
	AssignmentType   *string
	MaxSessionLimit  *int32
	ValidationEnv    bool
	StartVMOnConnect *bool
	Tags             map[string]string
	AppGroupName     string
	AD               hostPoolADConfig
	FSLogix          hostPoolFSLogixConfig
	SessionTimeout   *hostPoolSessionTimeoutConfig
	Tracking         *hostPoolTrackingConfig
	Backup           *hostPoolBackupConfig
	ConsoleConnect   *hostPoolConsoleConnectConfig
	AgentUpdate      *hostPoolAgentUpdateConfig
	ScriptedActions  *hostPoolScriptedActionsConfig
	VMDeployment     *hostPoolVMDeploymentConfig
}

type hostPoolStaticSpec struct {
	Base hostPoolBaseSpec
}

type hostPoolDynamicSpec struct {
	Base      hostPoolBaseSpec
	AutoScale hostPoolAutoScaleConfig
}

type hostPoolState struct {
	ID               azureHostPoolID
	Kind             hostPoolKind
	SubscriptionName string
	Description      string
	FriendlyName     string
	HostPoolType     hostPoolType
	AppGroupType     hostPoolAppGroupType
	LoadBalancerType string
	AssignmentType   *string
	MaxSessionLimit  *int32
	ValidationEnv    *bool
	StartVMOnConnect *bool
	Tags             map[string]string
	AD               hostPoolADConfig
	FSLogix          hostPoolFSLogixConfig
	AutoScale        *hostPoolAutoScaleConfig
	SessionTimeout   *hostPoolSessionTimeoutConfig
	Tracking         *hostPoolTrackingConfig
	Backup           *hostPoolBackupConfig
	ConsoleConnect   *hostPoolConsoleConnectConfig
	AgentUpdate      *hostPoolAgentUpdateConfig
	ScriptedActions  *hostPoolScriptedActionsConfig
	VMDeployment     *hostPoolVMDeploymentConfig
}

type hostPoolADConfig struct {
	PredefinedProfileID *int32
}

type hostPoolFSLogixConfig struct {
	Configured          bool
	Enabled             bool
	PredefinedProfileID *int32
}

type hostPoolAutoScaleConfig struct {
	Enabled    bool
	ProfileID  int32
	TimezoneID string
	VMTemplate hostPoolVMTemplate
}

type hostPoolVMTemplate struct {
	Prefix                   string
	Size                     string
	Image                    string
	StorageType              string
	ResourceGroupID          string
	NetworkID                string
	Subnet                   string
	DiskSize                 *int32
	DiskPerformanceTier      string
	HasEphemeralOSDisk       *bool
	EphemeralOSDiskPlacement string
}

type hostPoolSessionTimeoutConfig struct {
	Enabled                  bool
	FresetBroken             *int32
	MaxIdleTime              *int32
	MaxConnectionTime        *int32
	MaxDisconnectionTime     *int32
	RemoteAppLogoffTimeLimit *int32
}

type hostPoolTrackingConfig struct {
	CPUUsage              *bool
	RAMUsage              *bool
	AverageActiveSessions *bool
	UsageViaLogAnalytics  *bool
}

type hostPoolBackupConfig struct {
	Mode     string
	PolicyID string
}

type hostPoolConsoleConnectConfig struct {
	Enabled bool
	Region  string
}

type hostPoolAgentUpdateConfig struct {
	TimeZone                        string
	Type                            string
	UseSessionHostLocalTime         *bool
	PowerOnHostsInMaintenanceWindow *bool
	ExcludeDrainModeHosts           *bool
	PrimaryWindow                   *hostPoolAgentWindow
	SecondaryWindow                 *hostPoolAgentWindow
}

type hostPoolAgentWindow struct {
	DayOfWeek int32
	Hour      int32
}

type hostPoolScriptedActionsConfig struct {
	ProfileID int32
}

type hostPoolVMDeploymentConfig struct {
	AcceleratedNetworkingEnabled *bool
	ForceVMRestart               *bool
	EnableTimezoneRedirection    *bool
	VMTimezone                   *string
	InstallGPUDrivers            *bool
	UseAvailabilityZones         *bool
	ShadowUserAssignments        []hostPoolShadowUserAssignmentConfig
	IsShadowUsersEnabled         *bool
	EnableVMDeallocation         *bool
	InstallCertificates          *bool
	RDPShortpath                 *string
	ComplianceEnforcement        *string
	ComplianceTimeout            *int32
	EntraIDGroups                []uuid.UUID
	EntraDeviceTimeoutInMinutes  *int32
	PreferredDiskControllerType  *string
	ProximityPlacementGroupIDs   []string
	ApplicationSecurityGroupIDs  []string
	UserAssignedIdentityIDs      []string
	AlwaysPromptForPassword      *bool
	SecurityType                 *string
	SecureBootEnabled            *bool
	VTpmEnabled                  *bool
	IntegrityMonitoring          *bool
	UseDedicatedHosts            *bool
	DedicatedHostGroupID         *string
	DedicatedHostID              *string
	EncryptionAtHost             *bool
	ConfidentialDiskEncryption   *bool
	DiskEncryptionSetIDs         []string
	BootDiagnosticsEnabled       *bool
	BootDiagnosticsStorageIDs    []string
	Watermarking                 *hostPoolWatermarkingConfig
	RunAppPolicies               *bool
	CapacityReservationGroupIDs  []string
	PatchOrchestration           *string
	EnableHEVC                   *bool
	EnableAppVClientService      *bool
}

type hostPoolWatermarkingConfig struct {
	Enabled      *bool
	Scale        *int32
	Opacity      *int32
	WidthFactor  *int32
	HeightFactor *int32
}

type hostPoolShadowUserAssignmentConfig struct {
	ObjectID   string
	ObjectType string
}

func sameHostPoolARMID(a, b string) bool {
	return strings.EqualFold(strings.TrimSpace(a), strings.TrimSpace(b))
}
