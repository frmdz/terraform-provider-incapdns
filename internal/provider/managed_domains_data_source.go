package provider

import (
	"context"
	"fmt"
	"terraform-provider-incapdns/internal/client"
	"terraform-provider-incapdns/internal/models"
	"terraform-provider-incapdns/internal/provider/datasource_managed_domains"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
)

// needs to implement the configure method to be able to reuse the client
var _ datasource.DataSourceWithConfigure = (*managedDomainsDataSource)(nil)

func NewManagedDomainsDataSource() datasource.DataSource {
	return &managedDomainsDataSource{}
}

type managedDomainsDataSource struct {
	client *client.IncapdnsClient
}

// trying to match the generated resource scalfolding with the generated models
type managedDomainsDataSourceModel = datasource_managed_domains.ManagedDomainsModel

func (d *managedDomainsDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_managed_domains"
}

func (d *managedDomainsDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	s := datasource_managed_domains.ManagedDomainsDataSourceSchema(ctx)
	s.MarkdownDescription = "Retrieve details of all primary domains for a given account. API operation: " +
		"[Retrieve all primary domain details](https://docs-cybersec.thalesgroup.com/bundle/api-docs/page/dns-api-definition.htm?operationId=operations-Primary_%28managed%29_Domain_V3-getAllPrimaryDomains)."

	data := s.Attributes["data"].(schema.ListNestedAttribute)
	data.Description = "The primary domains."

	// the generator drops the enum values of the API specification
	fields := data.NestedObject.Attributes
	domainType := fields["type"].(schema.StringAttribute)
	domainType.MarkdownDescription += ". Possible values: Protected, Primary, Secondary."
	fields["type"] = domainType
	status := fields["configuration_status_details"].(schema.SingleNestedAttribute).Attributes
	configurationStatus := status["configuration_status"].(schema.StringAttribute)
	configurationStatus.MarkdownDescription += ". Possible values: DS_VALIDATION_REQUIRED, DNSSEC_VALIDATION_REQUIRED, VALIDATION_REQUIRED, NS_VALIDATION_REQUIRED, DONE."
	status["configuration_status"] = configurationStatus
	s.Attributes["data"] = data

	resp.Schema = s
}

func (d *managedDomainsDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {

	if req.ProviderData == nil {
		return
	}

	client, ok := req.ProviderData.(*client.IncapdnsClient)
	if !ok || client == nil {
		resp.Diagnostics.AddError(
			"Error on managedDomainsDataSource.Configure",
			fmt.Sprintf("Expected *client.IncapdnsClient, got %T, client %T", req.ProviderData, client),
		)
		return
	}

	d.client = client
}

func (d *managedDomainsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {

	if d.client == nil {
		resp.Diagnostics.AddError(
			"managedDomainsDataSource",
			"Client is nil",
		)
		return
	}

	// Read API call logic
	domains, err := d.client.PrimaryDomainV3.GetDomains()
	if err != nil {
		resp.Diagnostics.AddError(
			"Error while getting PrimaryDomainV3.GetDomains()",
			err.Error(),
		)
		return
	}

	state := managedDomainsState{Data: domains}

	// the framework converts the tagged models to the schema's types by reflection:
	// int32 -> int64, []string -> list, nil pointer -> null object
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// the models in internal/models carry the tfsdk tags the framework needs
type managedDomainsState struct {
	Data []models.PrimaryDomainResponse `tfsdk:"data"`
}
