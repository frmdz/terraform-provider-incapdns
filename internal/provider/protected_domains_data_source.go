package provider

import (
	"context"
	"fmt"
	"terraform-provider-incapdns/internal/client"
	"terraform-provider-incapdns/internal/generated/datasource_protected_domains"
	"terraform-provider-incapdns/internal/models"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
)

var _ datasource.DataSourceWithConfigure = (*protectedDomainsDataSource)(nil)

func NewProtectedDomainsDataSource() datasource.DataSource {
	return &protectedDomainsDataSource{}
}

type protectedDomainsDataSource struct {
	client *client.IncapdnsClient
}

func (d *protectedDomainsDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_protected_domains"
}

func (d *protectedDomainsDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	s := datasource_protected_domains.ProtectedDomainsDataSourceSchema(ctx)
	s.MarkdownDescription = "Retrieve details of all protected domains for a given account. API operation: " +
		"[Retrieve all protected domain details](https://docs-cybersec.thalesgroup.com/bundle/api-docs/page/dns-api-definition.htm?operationId=operations-Protected_Domain_V3-getAllProtectedDomains)."

	data := s.Attributes["data"].(schema.ListNestedAttribute)
	data.Description = "The protected domains."

	// the generator drops the enum values of the API specification
	fields := data.NestedObject.Attributes
	domainType := fields["type"].(schema.StringAttribute)
	domainType.MarkdownDescription += ". Possible values: Protected, Primary, Secondary."
	fields["type"] = domainType
	status := fields["configuration_status_details"].(schema.SingleNestedAttribute).Attributes
	configurationStatus := status["configuration_status"].(schema.StringAttribute)
	configurationStatus.MarkdownDescription += ". Possible values: DS_VALIDATION_REQUIRED, DNSSEC_VALIDATION_REQUIRED, VALIDATION_REQUIRED, NS_VALIDATION_REQUIRED, DONE."
	status["configuration_status"] = configurationStatus

	// the description in the API specification is incorrect
	adaptiveEnabled := fields["is_adaptive_threshold_enabled"].(schema.BoolAttribute)
	adaptiveEnabled.Description = "Shows if the adaptive threshold is enabled."
	adaptiveEnabled.MarkdownDescription = adaptiveEnabled.Description
	fields["is_adaptive_threshold_enabled"] = adaptiveEnabled

	// the API specification gives no fields for this object
	adaptive := fields["adaptive_threshold"].(schema.SingleNestedAttribute)
	adaptive.Description = "The adaptive threshold configuration. The provider does not show its values."
	fields["adaptive_threshold"] = adaptive
	s.Attributes["data"] = data

	resp.Schema = s
}

func (d *protectedDomainsDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {

	if req.ProviderData == nil {
		return
	}

	client, ok := req.ProviderData.(*client.IncapdnsClient)
	if !ok || client == nil {
		resp.Diagnostics.AddError(
			"Error on protectedDomainsDataSource.Configure",
			fmt.Sprintf("Expected *client.IncapdnsClient, got %T", req.ProviderData),
		)
		return
	}

	d.client = client
}

func (d *protectedDomainsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {

	if d.client == nil {
		resp.Diagnostics.AddError(
			"protectedDomainsDataSource",
			"Client is nil",
		)
		return
	}

	domains, err := d.client.ProtectedDomainV3.GetDomains(ctx)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error while getting ProtectedDomainV3.GetDomains()",
			err.Error(),
		)
		return
	}

	for i := range domains {
		sortProtectedDomain(&domains[i])
	}
	state := protectedDomainsState{Data: domains}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

type protectedDomainsState struct {
	Data []models.ProtectedDomainResponse `tfsdk:"data"`
}
