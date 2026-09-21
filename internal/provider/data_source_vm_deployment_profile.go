package provider

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/types"
	nmeapi "github.com/nerdio/terraform-provider-nme/internal/client/api"
)

var _ datasource.DataSource = (*vmDeploymentProfileDataSource)(nil)
var _ datasource.DataSourceWithConfigure = (*vmDeploymentProfileDataSource)(nil)

type vmDeploymentProfileDataSource struct {
	client *nmeapi.Client
}

func NewVMDeploymentProfileDataSource() datasource.DataSource {
	return &vmDeploymentProfileDataSource{}
}

func (d *vmDeploymentProfileDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_vm_deployment_profile"
}

func (d *vmDeploymentProfileDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Reads an NME hostpool VM deployment profile.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "NME hostpool VM deployment profile ID. Specify either `id` or `name` to look up the profile.",
			},
			"name": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Hostpool VM deployment profile name. Specify either `name` or `id` to look up the profile.",
			},
			"description": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Hostpool VM deployment profile description.",
			},
			"configuration": dsVMDeploymentProfileConfigurationSchema(),
		},
	}
}

func (d *vmDeploymentProfileDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	clients, ok := req.ProviderData.(*providerClients)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Data Source Configure Type",
			fmt.Sprintf("Expected *providerClients, got: %T. Please report this issue to the provider developers.", req.ProviderData),
		)
		return
	}

	d.client = clients.generated
}

func (d *vmDeploymentProfileDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var id types.String
	var name types.String
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("id"), &id)...)
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("name"), &name)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if d.client == nil {
		resp.Diagnostics.AddError("Unconfigured NME Client", "The provider client was not configured before reading the hostpool VM deployment profile data source.")
		return
	}

	hasID := configuredDataSourceString(id)
	hasName := configuredDataSourceString(name)
	if hasID == hasName {
		resp.Diagnostics.AddError("Invalid hostpool VM deployment profile lookup", "Specify exactly one of id or name.")
		return
	}

	var profile *nmeapi.HostPoolVmDeploymentProfile
	var err error
	if hasID {
		idValue, parseErr := parseGeneratedInt32ID(id, "hostpool VM deployment profile")
		if parseErr != nil {
			resp.Diagnostics.AddAttributeError(path.Root("id"), "Invalid hostpool VM deployment profile ID", parseErr.Error())
			return
		}
		profile, err = getGeneratedHostPoolVmDeploymentProfileByID(ctx, d.client, idValue)
	} else {
		profile, err = getGeneratedHostPoolVmDeploymentProfileByName(ctx, d.client, strings.TrimSpace(name.ValueString()))
	}

	if errors.Is(err, errNMEObjectNotFound) || isGeneratedNotFoundError(err) {
		resp.Diagnostics.AddError("Hostpool VM deployment profile not found", "No hostpool VM deployment profile matched the configured lookup value.")
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Unable to read hostpool VM deployment profile", generatedClientErrorDetail(err))
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, flattenVMDeploymentProfile(ctx, *profile, &resp.Diagnostics))...)
}

func dsVMDeploymentProfileConfigurationSchema() schema.SingleNestedAttribute {
	return schema.SingleNestedAttribute{
		Computed:            true,
		MarkdownDescription: "VM deployment configuration for session hosts created from this profile.",
		Attributes:          dsVMDeploymentProfileConfigurationSchemaAttributes(),
	}
}

func dsVMDeploymentProfileConfigurationSchemaAttributes() map[string]schema.Attribute {
	stringListAttr := func(desc string) schema.ListAttribute {
		return schema.ListAttribute{Computed: true, ElementType: types.StringType, MarkdownDescription: desc}
	}

	return map[string]schema.Attribute{
		"apply_virtual_desktop_optimizations": schema.BoolAttribute{Computed: true, MarkdownDescription: "Apply Virtual Desktop optimizations to created VMs."},
		"accelerated_networking_enabled":      schema.BoolAttribute{Computed: true, MarkdownDescription: "Use accelerated networking when possible."},
		"force_vm_restart":                    schema.BoolAttribute{Computed: true, MarkdownDescription: "Restart VMs at the end of creation."},
		"enable_timezone_redirection":         schema.BoolAttribute{Computed: true, MarkdownDescription: "Enable time zone redirection."},
		"vm_timezone":                         schema.StringAttribute{Computed: true, MarkdownDescription: "Windows time zone to set on created VMs."},
		"install_gpu_drivers":                 schema.BoolAttribute{Computed: true, MarkdownDescription: "Install GPU drivers for VMs with discrete GPU cards."},
		"hci_gpu_allocation_mode":             schema.StringAttribute{Computed: true, MarkdownDescription: "HCI GPU allocation mode."},
		"use_availability_zones":              schema.BoolAttribute{Computed: true, MarkdownDescription: "Distribute VMs across availability zones in the Azure region."},
		"availability_zones":                  stringListAttr("Azure availability zones to use for created VMs."),
		"shadow_user_assignments":             dsVMDeploymentProfileShadowUserAssignmentsSchema(),
		"is_shadow_users_enabled":             schema.BoolAttribute{Computed: true, MarkdownDescription: "Allow session shadowing for non-admin users."},
		"enable_vm_deallocation":              schema.BoolAttribute{Computed: true, MarkdownDescription: "Enable automatic deallocation of stopped VMs."},
		"install_certificates":                schema.BoolAttribute{Computed: true, MarkdownDescription: "Install App Attach certificates when available."},
		"certificates":                        dsVMDeploymentProfileCertificatesSchema(),
		"enable_appv_client_service":          schema.BoolAttribute{Computed: true, MarkdownDescription: "Enable the App-V client service."},
		"run_app_policies":                    schema.BoolAttribute{Computed: true, MarkdownDescription: "Install applications."},
		"always_prompt_for_password":          schema.BoolAttribute{Computed: true, MarkdownDescription: "Prompt users for passwords when logging on to Remote Desktop Services."},
		"security_type":                       schema.StringAttribute{Computed: true, MarkdownDescription: "Trusted launch or Confidential security type."},
		"secure_boot_enabled":                 schema.BoolAttribute{Computed: true, MarkdownDescription: "Enable secure boot when supported by the security type."},
		"vtpm_enabled":                        schema.BoolAttribute{Computed: true, MarkdownDescription: "Enable vTPM when supported by the security type."},
		"integrity_monitoring":                schema.BoolAttribute{Computed: true, MarkdownDescription: "Enable integrity monitoring when supported by the security type."},
		"encryption_at_host":                  schema.BoolAttribute{Computed: true, MarkdownDescription: "Enable encryption at host."},
		"confidential_disk_encryption":        schema.BoolAttribute{Computed: true, MarkdownDescription: "Enable confidential disk encryption."},
		"disk_encryption_set_ids":             stringListAttr("Disk encryption set IDs for customer-managed keys."),
		"use_dedicated_hosts":                 schema.BoolAttribute{Computed: true, MarkdownDescription: "Place VMs on Dedicated Hosts."},
		"dedicated_host_group_id":             schema.StringAttribute{Computed: true, MarkdownDescription: "Dedicated Host Group resource ID."},
		"dedicated_host_id":                   schema.StringAttribute{Computed: true, MarkdownDescription: "Dedicated Host resource ID."},
		"hibernation_mode":                    schema.StringAttribute{Computed: true, MarkdownDescription: "Session host hibernation mode."},
		"boot_diagnostics_enabled":            schema.BoolAttribute{Computed: true, MarkdownDescription: "Enable boot diagnostics."},
		"boot_diagnostics_storage_ids":        stringListAttr("Storage account IDs for boot diagnostics."),
		"watermarking":                        dsVMDeploymentProfileWatermarkingSchema(),
		"entra_id_groups":                     stringListAttr("Default Entra group IDs assigned to new session hosts."),
		"compliance_enforcement":              schema.StringAttribute{Computed: true, MarkdownDescription: "Intune compliance enforcement mode."},
		"compliance_timeout":                  schema.Int64Attribute{Computed: true, MarkdownDescription: "Compliance timeout in hours."},
		"entra_device_timeout_in_minutes":     schema.Int64Attribute{Computed: true, MarkdownDescription: "Entra device timeout in minutes."},
		"capacity_reservation_group_ids":      stringListAttr("On-demand Capacity Reservation Group IDs."),
		"preferred_disk_controller_type":      schema.StringAttribute{Computed: true, MarkdownDescription: "Preferred disk controller type."},
		"proximity_placement_group_ids":       stringListAttr("Proximity Placement Group IDs where newly created VMs can be placed."),
		"patch_orchestration":                 schema.StringAttribute{Computed: true, MarkdownDescription: "Patch orchestration mode."},
		"application_security_group_ids":      stringListAttr("Application Security Group IDs to associate with session host NICs."),
		"user_assigned_identity_ids":          stringListAttr("User-assigned managed identity ARM IDs to attach to session host VMs."),
		"enable_hevc":                         schema.BoolAttribute{Computed: true, MarkdownDescription: "Enable H.265 encoding on supported VM sizes."},
	}
}

func dsVMDeploymentProfileShadowUserAssignmentsSchema() schema.ListNestedAttribute {
	return schema.ListNestedAttribute{
		Computed:            true,
		MarkdownDescription: "Non-admin users or groups allowed to shadow sessions.",
		NestedObject: schema.NestedAttributeObject{Attributes: map[string]schema.Attribute{
			"object_id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "User or group object ID.",
			},
			"object_type": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Assignment object type.",
			},
		}},
	}
}

func dsVMDeploymentProfileCertificatesSchema() schema.SingleNestedAttribute {
	return schema.SingleNestedAttribute{
		Computed:            true,
		MarkdownDescription: "Certificate settings for VM deployment.",
		Attributes: map[string]schema.Attribute{
			"script_signing_certificate_id": schema.Int64Attribute{Computed: true, MarkdownDescription: "Script signing certificate ID."},
		},
	}
}

func dsVMDeploymentProfileWatermarkingSchema() schema.SingleNestedAttribute {
	return schema.SingleNestedAttribute{
		Computed:            true,
		MarkdownDescription: "Watermarking settings for remote desktops.",
		Attributes: map[string]schema.Attribute{
			"enabled":       schema.BoolAttribute{Computed: true, MarkdownDescription: "Enable watermarking."},
			"scale":         schema.Int64Attribute{Computed: true, MarkdownDescription: "QR code dot size in pixels."},
			"opacity":       schema.Int64Attribute{Computed: true, MarkdownDescription: "QR code opacity."},
			"width_factor":  schema.Int64Attribute{Computed: true, MarkdownDescription: "Horizontal QR code spacing factor."},
			"height_factor": schema.Int64Attribute{Computed: true, MarkdownDescription: "Vertical QR code spacing factor."},
		},
	}
}
