package provider

import (
	"context"
	"fmt"
	"strings"
	"terraform-provider-incapdns/internal/client"
	"terraform-provider-incapdns/internal/models"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ datasource.DataSourceWithConfigure = (*managedDomainRecordsDataSource)(nil)

func NewManagedDomainRecordsDataSource() datasource.DataSource {
	return &managedDomainRecordsDataSource{}
}

type managedDomainRecordsDataSource struct {
	client *client.IncapdnsClient
}

// the models in internal/models carry the tfsdk tags the framework needs
type managedDomainRecordsState struct {
	DomainID              types.Int64                         `tfsdk:"domain_id"`
	DnsRecords            []models.ManagedDomainRecordRequest `tfsdk:"dns_records"`
	UnsupportedDnsRecords []models.ManagedDomainRecordRequest `tfsdk:"unsupported_dns_records"`
}

func (d *managedDomainRecordsDataSource) Metadata(ctx context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_managed_domain_records"
}

// the generator only made a resource schema for records, so this one is written here
func (d *managedDomainRecordsDataSource) Schema(ctx context.Context, req datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	record := schema.NestedAttributeObject{
		Attributes: map[string]schema.Attribute{
			"id":         schema.Int64Attribute{Computed: true, Description: "The Record id"},
			"name":       schema.StringAttribute{Computed: true, Description: "The Record name"},
			"ttl":        schema.Int64Attribute{Computed: true, Description: "The Record TTL. 0 means that it is not set."},
			"type":       schema.StringAttribute{Computed: true, Description: "The Record type"},
			"class_type": schema.StringAttribute{Computed: true, Description: "The Record class"},
			"data":       schema.ListAttribute{Computed: true, Description: "The Record data", ElementType: types.StringType},
			"comment":    schema.StringAttribute{Computed: true, Description: "The Record comment"},
		},
	}

	resp.Schema = schema.Schema{
		MarkdownDescription: "Get records for a given domain ID. API operation: " +
			"[Get domain records](https://docs-cybersec.thalesgroup.com/bundle/api-docs/page/dns-api-definition.htm?operationId=operations-Primary_%28managed%29_Domain_DNS_Records-getRecords).",
		Attributes: map[string]schema.Attribute{
			"domain_id":               schema.Int64Attribute{Required: true, Description: "The domain’s Imperva ID."},
			"dns_records":             schema.ListNestedAttribute{Computed: true, Description: "A List of domain records", NestedObject: record},
			"unsupported_dns_records": schema.ListNestedAttribute{Computed: true, Description: "A List of unsupported domain records", NestedObject: record},
		},
	}
}

func (d *managedDomainRecordsDataSource) Configure(ctx context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	client, ok := req.ProviderData.(*client.IncapdnsClient)
	if !ok || client == nil {
		resp.Diagnostics.AddError(
			"Error on managedDomainRecordsDataSource.Configure",
			fmt.Sprintf("Expected *client.IncapdnsClient, got %T", req.ProviderData),
		)
		return
	}

	d.client = client
}

func (d *managedDomainRecordsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var state managedDomainRecordsState

	if d.client == nil {
		resp.Diagnostics.AddError("managedDomainRecordsDataSource", "Client is nil")
		return
	}

	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("domain_id"), &state.DomainID)...)
	if resp.Diagnostics.HasError() {
		return
	}

	zone, err := d.client.PrimaryDomainRecords.GetRecords(ctx, state.DomainID.ValueInt64())
	if err != nil {
		resp.Diagnostics.AddError("Error reading records", err.Error())
		return
	}

	state.DnsRecords = withoutFinalDot(zone.DnsRecords)
	state.UnsupportedDnsRecords = withoutFinalDot(zone.UnsupportedDnsRecords)

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// names match the way the resource writes them. A nil list becomes an empty one,
// so that for expressions work
func withoutFinalDot(records []models.ManagedDomainRecordRequest) []models.ManagedDomainRecordRequest {
	result := make([]models.ManagedDomainRecordRequest, len(records))
	for i, record := range records {
		record.Name = strings.TrimSuffix(record.Name, ".")
		result[i] = record
	}

	return result
}
