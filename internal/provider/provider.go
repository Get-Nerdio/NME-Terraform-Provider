package provider

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	providerschema "github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	nmeapi "github.com/nerdio/terraform-provider-nme/internal/client/api"
)

var _ provider.Provider = (*nmeProvider)(nil)

type nmeProvider struct {
	version string
}

type nmeProviderModel struct {
	BaseURL      types.String `tfsdk:"base_url"`
	TenantID     types.String `tfsdk:"tenant_id"`
	ClientID     types.String `tfsdk:"client_id"`
	ClientSecret types.String `tfsdk:"client_secret"`
	Scope        types.String `tfsdk:"scope"`
}

func New(version string) func() provider.Provider {
	return func() provider.Provider {
		return &nmeProvider{version: version}
	}
}

func (p *nmeProvider) Metadata(ctx context.Context, req provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "nme"
	resp.Version = p.version
}

func (p *nmeProvider) Schema(ctx context.Context, req provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = providerschema.Schema{
		MarkdownDescription: "Terraform provider for Nerdio Manager for Enterprise resources.",
		Attributes: map[string]providerschema.Attribute{
			"base_url": providerschema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Base URL for the NME API. May also be set with `NME_BASE_URL`.",
			},
			"tenant_id": providerschema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Microsoft Entra tenant ID used to request an OAuth token. May also be set with `NME_TENANT_ID`.",
			},
			"client_id": providerschema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Client ID used for OAuth client credentials authentication. May also be set with `NME_CLIENT_ID`.",
			},
			"client_secret": providerschema.StringAttribute{
				Optional:            true,
				Sensitive:           true,
				MarkdownDescription: "Client secret used for OAuth client credentials authentication. May also be set with `NME_CLIENT_SECRET`.",
			},
			"scope": providerschema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "OAuth scope for the NME API, usually in the form `api://<application-id>/.default`. May also be set with `NME_SCOPE`.",
			},
		},
	}
}

func (p *nmeProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	var config nmeProviderModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	baseURL := configuredString(config.BaseURL, "NME_BASE_URL")
	tenantID := configuredString(config.TenantID, "NME_TENANT_ID")
	clientID := configuredString(config.ClientID, "NME_CLIENT_ID")
	clientSecret := configuredString(config.ClientSecret, "NME_CLIENT_SECRET")
	scope := configuredString(config.Scope, "NME_SCOPE")

	validateRequired(&resp.Diagnostics, "base_url", baseURL, "NME_BASE_URL")
	validateRequired(&resp.Diagnostics, "tenant_id", tenantID, "NME_TENANT_ID")
	validateRequired(&resp.Diagnostics, "client_id", clientID, "NME_CLIENT_ID")
	validateRequired(&resp.Diagnostics, "client_secret", clientSecret, "NME_CLIENT_SECRET")
	validateRequired(&resp.Diagnostics, "scope", scope, "NME_SCOPE")
	if resp.Diagnostics.HasError() {
		return
	}

	securitySource := newClientCredentialsSecuritySource(clientCredentialsSecuritySourceConfig{
		TenantID:     tenantID,
		ClientID:     clientID,
		ClientSecret: clientSecret,
		Scope:        scope,
	})

	generatedClient, err := nmeapi.NewClient(
		baseURL,
		securitySource,
		nmeapi.WithRequestEditor(providerUserAgentRequestEditor(p.version)),
	)
	if err != nil {
		resp.Diagnostics.AddError("Unable to configure generated NME client", err.Error())
		return
	}

	clients := &providerClients{
		generated: generatedClient,
	}

	resp.DataSourceData = clients
	resp.ResourceData = clients
}

func (p *nmeProvider) Resources(ctx context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		NewFSLogixProfileResource,
		NewFSLogixDefaultProfileResource,
		NewRDPProfileResource,
		NewRDPDefaultProfileResource,
		NewVMDeploymentProfileResource,
		NewAutoScaleProfileResource,
		NewWorkspaceResource,
		NewUserAssignmentResource,
		NewStaticHostPoolResource,
		NewDynamicHostPoolResource,
		NewLinkedResourceGroupResource,
		NewLinkedNetworkResource,
		NewScriptedActionResource,
		NewScriptedActionGroupResource,
		NewScriptedActionProfileResource,
	}
}

func (p *nmeProvider) DataSources(ctx context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		NewFSLogixProfileDataSource,
		NewFSLogixDefaultProfileDataSource,
		NewRDPProfileDataSource,
		NewRDPDefaultProfileDataSource,
		NewVMDeploymentProfileDataSource,
		NewADConfigDataSource,
		NewAutoScaleProfileDataSource,
		NewWorkspaceDataSource,
		NewUserAssignmentDataSource,
		NewLinkedSubscriptionDataSource,
		NewLinkedResourceGroupDataSource,
		NewLinkedNetworkDataSource,
		NewScriptedActionDataSource,
		NewScriptedActionGroupDataSource,
		NewScriptedActionProfileDataSource,
	}
}

func configuredString(value types.String, envName string) string {
	if !value.IsNull() && !value.IsUnknown() {
		return strings.TrimSpace(value.ValueString())
	}
	return strings.TrimSpace(os.Getenv(envName))
}

func validateRequired(diags *diag.Diagnostics, attributeName string, value string, envName string) {
	if value != "" {
		return
	}
	diags.AddAttributeError(
		path.Root(attributeName),
		"Missing NME Provider Configuration",
		fmt.Sprintf("The provider attribute %q must be configured directly or with the %s environment variable.", attributeName, envName),
	)
}
