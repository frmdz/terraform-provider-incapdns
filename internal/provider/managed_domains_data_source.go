package provider

import (
	"context"
	"terraform-provider-incapdns/internal/client"
	"terraform-provider-incapdns/internal/provider/datasource_managed_domains"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
)

var _ datasource.DataSource = (*managedDomainsDataSource)(nil)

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

func (d *managedDomainsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data managedDomainsDataSourceModel

	// Read Terraform configuration data into the model
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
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

	// FIXME: how do I even convert the terraform generated models to the client models?
	// how do I do it the most elegant way?, there is not way the the 2000 + lines  of
	// datasource_managed_domains.ManagedDomainsModel require to manually map each value
	// domains ([]models.PrimaryDomainResponse) -> data (managedDomainsDataSourceModel)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
