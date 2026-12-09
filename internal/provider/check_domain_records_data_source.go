package provider

import (
	"context"
	"fmt"
	"terraform-provider-incapdns/internal/client"
	"terraform-provider-incapdns/internal/generated/datasource_check_domain_records"
	"terraform-provider-incapdns/internal/models"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ datasource.DataSourceWithConfigure = (*checkDomainRecordsDataSource)(nil)

func NewCheckDomainRecordsDataSource() datasource.DataSource {
	return &checkDomainRecordsDataSource{}
}

type checkDomainRecordsDataSource struct {
	client *client.IncapdnsClient
}

// the response has no domain_id and type, so they are added to the tagged model
type checkDomainRecordsState struct {
	DomainID types.Int64  `tfsdk:"domain_id"`
	Type     types.String `tfsdk:"type"`
	models.RecordValidationResponse
}

func (d *checkDomainRecordsDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_check_domain_records"
}

func (d *checkDomainRecordsDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	s := datasource_check_domain_records.CheckDomainRecordsDataSourceSchema(ctx)
	s.MarkdownDescription = "Check the domain record configuration for a given domain ID. " +
		"If the domain has no relevant records, the API returns an error. API operation: " +
		"[Check domain records](https://docs-cybersec.thalesgroup.com/bundle/api-docs/page/dns-api-definition.htm?operationId=operations-Domains-validateDomainRecords)."

	// the generator validates the values, but does not show them in the description
	recordType := s.Attributes["type"].(schema.StringAttribute)
	recordType.MarkdownDescription += ". Possible values: TXT, DNSSEC, NS."
	s.Attributes["type"] = recordType

	resp.Schema = s
}

func (d *checkDomainRecordsDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	client, ok := req.ProviderData.(*client.IncapdnsClient)
	if !ok || client == nil {
		resp.Diagnostics.AddError(
			"Error on checkDomainRecordsDataSource.Configure",
			fmt.Sprintf("Expected *client.IncapdnsClient, got %T", req.ProviderData),
		)
		return
	}

	d.client = client
}

func (d *checkDomainRecordsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	if d.client == nil {
		resp.Diagnostics.AddError("checkDomainRecordsDataSource", "Client is nil")
		return
	}

	var config datasource_check_domain_records.CheckDomainRecordsModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	result, err := d.client.Domains.ValidateRecords(ctx, config.DomainId.ValueInt64(), config.Type.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Error checking records", err.Error())
		return
	}

	// a nil map becomes an empty one, so that for expressions work
	if result.RecordValidationMap == nil {
		result.RecordValidationMap = map[string]bool{}
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &checkDomainRecordsState{
		DomainID:                 config.DomainId,
		Type:                     config.Type,
		RecordValidationResponse: result,
	})...)
}
