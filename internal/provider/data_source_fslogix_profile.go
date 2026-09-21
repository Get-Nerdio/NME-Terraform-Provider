package provider

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/types"
	nmeapi "github.com/nerdio/terraform-provider-nme/internal/client/api"
)

var _ datasource.DataSource = (*fsLogixProfileDataSource)(nil)
var _ datasource.DataSourceWithConfigure = (*fsLogixProfileDataSource)(nil)

type fsLogixProfileDataSource struct {
	client *nmeapi.Client
}

type fsLogixProfileDataSourceModel struct {
	ID                        types.String           `tfsdk:"id"`
	Name                      types.String           `tfsdk:"name"`
	IsDefault                 types.Bool             `tfsdk:"is_default"`
	CloudCache                types.Bool             `tfsdk:"cloud_cache"`
	PageBlobs                 types.Bool             `tfsdk:"page_blobs"`
	EntraIDKerberos           types.Bool             `tfsdk:"entra_id_kerberos"`
	RedirectionsXML           types.String           `tfsdk:"redirections_xml"`
	Installer                 fsLogixInstallerModel  `tfsdk:"installer"`
	ProfileContainer          fsLogixRegistryModel   `tfsdk:"profile_container"`
	OfficeContainer           fsLogixRegistryModel   `tfsdk:"office_container"`
	Exclusions                fsLogixExclusionsModel `tfsdk:"exclusions"`
	CloudCacheRegistryOptions types.Object           `tfsdk:"cloud_cache_registry_options"`
	AppServiceRegistryOptions types.Object           `tfsdk:"app_service_registry_options"`
	LogRegistryOptions        types.Object           `tfsdk:"log_registry_options"`
}

func NewFSLogixProfileDataSource() datasource.DataSource {
	return &fsLogixProfileDataSource{}
}

func (d *fsLogixProfileDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_fslogix_profile"
}

func (d *fsLogixProfileDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Reads an NME FSLogix profile.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "NME FSLogix profile ID. Specify either `id` or `name` to look up the profile.",
			},
			"name": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "FSLogix profile name. Specify either `name` or `id` to look up the profile.",
			},
			"is_default": schema.BoolAttribute{
				Computed:            true,
				MarkdownDescription: "Whether this FSLogix profile is the default profile.",
			},
			"cloud_cache": schema.BoolAttribute{
				Computed:            true,
				MarkdownDescription: "Whether FSLogix Cloud Cache is enabled.",
			},
			"page_blobs": schema.BoolAttribute{
				Computed:            true,
				MarkdownDescription: "Whether page blobs are used for FSLogix containers.",
			},
			"entra_id_kerberos": schema.BoolAttribute{
				Computed:            true,
				MarkdownDescription: "Whether Entra ID Kerberos is enabled.",
			},
			"redirections_xml": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "FSLogix redirections.xml content.",
			},
			"installer":                    dataSourceInstallerSchema(),
			"profile_container":            dataSourceRegistrySchema("Profile container storage locations and registry options."),
			"office_container":             dataSourceRegistrySchema("Office container storage locations and registry options."),
			"exclusions":                   dataSourceExclusionsSchema(),
			"cloud_cache_registry_options": dataSourceCloudCacheRegistrySchema(),
			"app_service_registry_options": dataSourceOptionalRegistrySchema("App service registry options."),
			"log_registry_options":         dataSourceOptionalRegistrySchema("FSLogix logging registry options."),
		},
	}
}

func dataSourceInstallerSchema() schema.SingleNestedAttribute {
	return schema.SingleNestedAttribute{
		Computed:            true,
		MarkdownDescription: "FSLogix installer configuration.",
		Attributes: map[string]schema.Attribute{
			"version": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "FSLogix installer version.",
			},
			"force_update": schema.BoolAttribute{
				Computed:            true,
				MarkdownDescription: "Whether to force an FSLogix installer update.",
			},
		},
	}
}

func dataSourceRegistrySchema(description string) schema.SingleNestedAttribute {
	return schema.SingleNestedAttribute{
		Computed:            true,
		MarkdownDescription: description,
		Attributes: map[string]schema.Attribute{
			"locations": schema.ListAttribute{
				Computed:            true,
				ElementType:         types.StringType,
				MarkdownDescription: "UNC storage locations for this container.",
			},
			"options": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Raw FSLogix registry options string for this container.",
			},
		},
	}
}

func dataSourceExclusionsSchema() schema.SingleNestedAttribute {
	return schema.SingleNestedAttribute{
		Computed:            true,
		MarkdownDescription: "Local administrator exclusion configuration.",
		Attributes: map[string]schema.Attribute{
			"exclusion_mode": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Local administrator exclusion mode.",
			},
			"excluded_domain_accounts": schema.ListAttribute{
				Computed:            true,
				ElementType:         types.StringType,
				MarkdownDescription: "Domain accounts excluded from FSLogix processing.",
			},
		},
	}
}

func dataSourceCloudCacheRegistrySchema() schema.SingleNestedAttribute {
	return schema.SingleNestedAttribute{
		Computed:            true,
		MarkdownDescription: "Cloud Cache registry settings.",
		Attributes: map[string]schema.Attribute{
			"common": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Common Cloud Cache registry options.",
			},
			"profile_container": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Profile container Cloud Cache registry options.",
			},
			"office_container": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Office container Cloud Cache registry options.",
			},
		},
	}
}

func dataSourceOptionalRegistrySchema(description string) schema.SingleNestedAttribute {
	return schema.SingleNestedAttribute{
		Computed:            true,
		MarkdownDescription: description,
		Attributes: map[string]schema.Attribute{
			"registry_options_mode": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Registry options mode.",
			},
			"registry_options": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Raw Windows registry options string.",
			},
		},
	}
}

func (d *fsLogixProfileDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

func (d *fsLogixProfileDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var id types.String
	var name types.String
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("id"), &id)...)
	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("name"), &name)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if d.client == nil {
		resp.Diagnostics.AddError("Unconfigured NME Client", "The provider client was not configured before reading the FSLogix profile data source.")
		return
	}

	hasID := configuredDataSourceString(id)
	hasName := configuredDataSourceString(name)
	if hasID == hasName {
		resp.Diagnostics.AddError("Invalid FSLogix profile lookup", "Specify exactly one of id or name.")
		return
	}

	var profile *nmeapi.FsLogixParams
	var err error
	if hasID {
		idValue, parseErr := strconv.ParseInt(strings.TrimSpace(id.ValueString()), 10, 32)
		if parseErr != nil {
			resp.Diagnostics.AddAttributeError(path.Root("id"), "Invalid FSLogix profile ID", parseErr.Error())
			return
		}
		profile, err = getGeneratedFSLogixByID(ctx, d.client, int32(idValue))
	} else {
		profile, err = getGeneratedFSLogixByName(ctx, d.client, strings.TrimSpace(name.ValueString()))
	}

	if errors.Is(err, errNMEObjectNotFound) || isGeneratedNotFoundError(err) {
		resp.Diagnostics.AddError("FSLogix profile not found", "No FSLogix profile matched the configured lookup value.")
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Unable to read FSLogix profile", generatedClientErrorDetail(err))
		return
	}

	state := flattenFSLogixDataSource(ctx, *profile, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func flattenFSLogixDataSource(ctx context.Context, profile nmeapi.FsLogixParams, diags *diag.Diagnostics) fsLogixProfileDataSourceModel {
	state := flattenFSLogix(ctx, profile, diags)
	return fsLogixProfileDataSourceModel{
		ID:                        state.ID,
		Name:                      state.Name,
		IsDefault:                 types.BoolValue(profile.IsDefault),
		CloudCache:                state.CloudCache,
		PageBlobs:                 state.PageBlobs,
		EntraIDKerberos:           state.EntraIDKerberos,
		RedirectionsXML:           state.RedirectionsXML,
		Installer:                 state.Installer,
		ProfileContainer:          state.ProfileContainer,
		OfficeContainer:           state.OfficeContainer,
		Exclusions:                state.Exclusions,
		CloudCacheRegistryOptions: state.CloudCacheRegistryOptions,
		AppServiceRegistryOptions: state.AppServiceRegistryOptions,
		LogRegistryOptions:        state.LogRegistryOptions,
	}
}

func configuredDataSourceString(value types.String) bool {
	return !value.IsNull() && !value.IsUnknown() && strings.TrimSpace(value.ValueString()) != ""
}
