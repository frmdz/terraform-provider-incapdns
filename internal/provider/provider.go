package provider

import (
	"context"
	"fmt"
	"net/url"
	"terraform-provider-incapdns/internal/client"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// whoever wrote the code generator likes java and misses the way Java does interfaces
var _ provider.Provider = (*incapdnsProvider)(nil)

type incapdnsProvider struct {
}

const defaultBaseURL = "https://api.imperva.com/dns/"

func New() func() provider.Provider {
	return func() provider.Provider {
		return &incapdnsProvider{}
	}
}

//	provider "incapdns" {
//	  api_key = "xxxx"
//	  api_id  = "xxxx"
//	}
func (p *incapdnsProvider) Schema(ctx context.Context, req provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Unofficial provider for Imperva DNS. Manage your configuration for the Imperva DNS Protection service. " +
			"For full feature documentation, see [DNS Protection](https://docs.imperva.com/bundle/cloud-application-security/page/dns-overview.htm).",
		Attributes: map[string]schema.Attribute{
			"api_id": schema.StringAttribute{
				Description: "An API ID created and managed in the Imperva Cloud Security Console and used for authentication.",
				Required:    true,
				Sensitive:   true,
			},
			"api_key": schema.StringAttribute{
				Description: "An API key created and managed in the Imperva Cloud Security Console and used for authentication.",
				Required:    true,
				Sensitive:   true,
			},
			"base_url": schema.StringAttribute{
				Description: "The URL of the API. The default is " + defaultBaseURL + ". " +
					"The provider sends your credentials to this URL. Change it only for tests.",
				Optional: true,
			},
		},
	}
}

type incapdnsProviderModel struct {
	APIID   types.String `tfsdk:"api_id"`
	APIKey  types.String `tfsdk:"api_key"`
	BaseURL types.String `tfsdk:"base_url"`
}

func (p *incapdnsProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	var config incapdnsProviderModel
	diags := req.Config.Get(ctx, &config)
	resp.Diagnostics.Append(diags...)

	//TODO: put some checks and error handling on the values
	if resp.Diagnostics.HasError() {
		return
	}

	// TODO: check errors
	credentials := client.IncapdnsCredentials{
		APIID:  config.APIID.ValueString(),
		APIKey: config.APIKey.ValueString(),
	}

	// only a null value gets the default. An unknown or empty value is "" and fails
	address := defaultBaseURL
	if !config.BaseURL.IsNull() {
		address = config.BaseURL.ValueString()
	}

	baseUrl, err := url.Parse(address)
	if err != nil || (baseUrl.Scheme != "http" && baseUrl.Scheme != "https") || baseUrl.Host == "" {
		resp.Diagnostics.AddAttributeError(path.Root("base_url"), "Invalid base URL",
			"Use a full URL, for example "+defaultBaseURL)
		return
	}

	client := client.NewIncapdnsClient(credentials, *baseUrl)

	// this saves the client I think
	resp.DataSourceData = client
	resp.ResourceData = client
}

// shared by the Configure methods of the resources and data sources
func configureClient(providerData any, diags *diag.Diagnostics) *client.IncapdnsClient {
	// terraform can call Configure before the provider has a client
	if providerData == nil {
		return nil
	}

	incapdns, ok := providerData.(*client.IncapdnsClient)
	if !ok || incapdns == nil {
		diags.AddError("Unexpected provider data",
			fmt.Sprintf("Expected *client.IncapdnsClient, got %T", providerData))
		return nil
	}

	return incapdns
}

func (p *incapdnsProvider) Metadata(ctx context.Context, req provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "incapdns"
}

func (p *incapdnsProvider) DataSources(ctx context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		NewManagedDomainsDataSource,
		NewManagedDomainRecordsDataSource,
	}
}

func (p *incapdnsProvider) Resources(ctx context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		NewManagedDomainsResource,
		NewManagedDomainRecordResource,
	}
}
