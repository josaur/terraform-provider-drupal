// Package provider implements a Terraform provider for Drupal users and roles.
package provider

import (
	"context"
	"os"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type drupalProvider struct {
	version string
}

func New(version string) func() provider.Provider {
	return func() provider.Provider { return &drupalProvider{version: version} }
}

func (p *drupalProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "drupal"
	resp.Version = p.version
}

func (p *drupalProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages Drupal users through the JSON:API module and reads roles.",
		Attributes: map[string]schema.Attribute{
			"url":      schema.StringAttribute{Optional: true, Description: "Base URL of the Drupal site. Or set DRUPAL_URL."},
			"username": schema.StringAttribute{Optional: true, Description: "Account used for HTTP basic authentication. Or set DRUPAL_USERNAME."},
			"password": schema.StringAttribute{Optional: true, Sensitive: true, Description: "Password of that account. Or set DRUPAL_PASSWORD."},
		},
	}
}

func (p *drupalProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	var config struct {
		URL      types.String `tfsdk:"url"`
		Username types.String `tfsdk:"username"`
		Password types.String `tfsdk:"password"`
	}
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	setting := func(attribute string, value types.String, env string) string {
		if value.IsUnknown() {
			resp.Diagnostics.AddAttributeError(path.Root(attribute), "Unknown provider setting",
				"The value of "+attribute+" must be known before the provider can be used.")
			return ""
		}
		result := value.ValueString()
		if value.IsNull() {
			result = os.Getenv(env)
		}
		if result == "" {
			resp.Diagnostics.AddAttributeError(path.Root(attribute), "Missing provider setting",
				"Set "+attribute+" in the provider block or the environment variable "+env+".")
		}
		return result
	}
	url := setting("url", config.URL, "DRUPAL_URL")
	username := setting("username", config.Username, "DRUPAL_USERNAME")
	password := setting("password", config.Password, "DRUPAL_PASSWORD")
	if resp.Diagnostics.HasError() {
		return
	}
	client := NewClient(url, username, password)
	resp.ResourceData = client
	resp.DataSourceData = client
}

func (p *drupalProvider) Resources(context.Context) []func() resource.Resource {
	return []func() resource.Resource{newUserResource, newRoleResource}
}

func (p *drupalProvider) DataSources(context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{newRoleDataSource, newRolesDataSource, newUserDataSource}
}
