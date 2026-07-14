package provider

import (
	"context"
	"fmt"
	"terraform-provider-incapdns/internal/client"
	"terraform-provider-incapdns/internal/models"
	"terraform-provider-incapdns/internal/provider/datasource_managed_domains"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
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
	resp.Schema = datasource_managed_domains.ManagedDomainsDataSourceSchema(ctx)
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

	// for each domain returned from the api converts into DataValue, and puts it on a slice
	attributeTypes := datasource_managed_domains.DataValue{}.AttributeTypes(ctx)
	dataValueSlice := make([]datasource_managed_domains.DataValue, 0, len(domains))
	for _, domain := range domains {
		dataValue, d2vDiags := domainToDataValue(ctx, domain)

		resp.Diagnostics.Append(d2vDiags...)
		if resp.Diagnostics.HasError() {
			return
		}

		dataValueSlice = append(dataValueSlice, dataValue)
	}

	// takes the slice created previously and converts to ListValue
	domainsListValue, diags := types.ListValueFrom(
		ctx,
		basetypes.ObjectType{AttrTypes: attributeTypes},
		dataValueSlice,
	)

	resp.Diagnostics.Append(diags...)

	if resp.Diagnostics.HasError() {
		return
	}

	// saves the data to the state
	data := datasource_managed_domains.ManagedDomainsModel{
		Data: domainsListValue,
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

// conversts models.PrimaryDomainResponse to datasource_managed_domains.DataValue
// there might be a better way to do it hidden on the autogenerate code for DataValue
// it  might need to be reused for resource_managed_domain
func domainToDataValue(ctx context.Context, domain models.PrimaryDomainResponse) (datasource_managed_domains.DataValue, diag.Diagnostics) {
	var diags diag.Diagnostics

	attributeTypes := datasource_managed_domains.DataValue{}.AttributeTypes(ctx)

	// attributes map,
	attributes := map[string]attr.Value{
		"account_id":     types.Int64Value(domain.AccountId),
		"creation_date":  types.Int64Value(domain.CreationDate),
		"ddos_threshold": types.Int64Value(int64(domain.DdosThreshold)),
		"default_ttl":    types.Int64Value(int64(domain.DefaultTtl)),
		"id":             types.Int64Value(domain.Id),
		"last_saved_at":  types.Int64Value(domain.LastSavedAt),
		"min_ttl":        types.Int64Value(int64(domain.MinTtl)),
		"name":           types.StringValue(domain.Name),
		"owner_email":    types.StringValue(domain.OwnerEmail),
		"type":           types.StringValue(domain.Type_),

		// by default the objects are set up as NewObjectNull and later is populated if needed
		"registrar_details": basetypes.NewObjectNull(
			datasource_managed_domains.RegistrarDetailsValue{}.AttributeTypes(ctx),
		),
		"configuration_status_details": basetypes.NewObjectNull(
			datasource_managed_domains.ConfigurationStatusDetailsValue{}.AttributeTypes(ctx),
		),
	}

	// here we set up the nested objects
	if domain.RegistrarDetails != nil {
		registarDetails, objectDiags := basetypes.NewObjectValue(
			datasource_managed_domains.RegistrarDetailsValue{}.AttributeTypes(ctx),
			map[string]attr.Value{
				"registrar":     types.StringValue(domain.RegistrarDetails.Registrar),
				"registrar_url": types.StringValue(domain.RegistrarDetails.RegistrarUrl),
			},
		)

		diags.Append(objectDiags...)
		if diags.HasError() {
			return datasource_managed_domains.DataValue{}, diags
		}

		attributes["registrar_details"] = registarDetails
	}

	if domain.ConfigurationStatusDetails != nil {
		impervaNsRecords, recordsDiags := types.ListValueFrom(
			ctx,
			basetypes.StringType{},
			domain.ConfigurationStatusDetails.ImpervaNsRecords,
		)

		diags.Append(recordsDiags...)
		if diags.HasError() {
			return datasource_managed_domains.DataValue{}, diags
		}

		configurationStatusDetail, configurationDiags := basetypes.NewObjectValue(
			datasource_managed_domains.ConfigurationStatusDetailsValue{}.AttributeTypes(ctx),
			map[string]attr.Value{
				"configuration_status": types.StringValue(domain.ConfigurationStatusDetails.ConfigurationStatus),
				"imperva_ns_records":   impervaNsRecords,
				"last_status_date":     types.Int64Value(domain.ConfigurationStatusDetails.LastStatusDate),
				"status_checked_at":    types.Int64Value(domain.ConfigurationStatusDetails.StatusCheckedAt),
				"validation_record":    types.StringValue(domain.ConfigurationStatusDetails.ValidationRecord),
			},
		)

		diags.Append(configurationDiags...)
		if diags.HasError() {
			return datasource_managed_domains.DataValue{}, diags
		}

		attributes["configuration_status_details"] = configurationStatusDetail
	}

	// no idea if there is a real benefit of using the autogenerated NewDataValue over NewObjectValue
	// I guess some field validation based on the code
	domainObjectValue, dataValueDiags := datasource_managed_domains.NewDataValue(attributeTypes, attributes)

	diags.Append(dataValueDiags...)
	if diags.HasError() {
		return datasource_managed_domains.DataValue{}, diags
	}

	return domainObjectValue, diags
}
