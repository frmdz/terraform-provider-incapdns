package provider

import (
	"context"
	"errors"
	"fmt"
	"math"
	"net/http"
	"strconv"
	"strings"
	"terraform-provider-incapdns/internal/client"
	"terraform-provider-incapdns/internal/generated/resource_managed_domain"
	"terraform-provider-incapdns/internal/models"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// changed interface so it can import the resource and force to implemente configure
var (
	_ resource.ResourceWithConfigure      = (*managedDomainsResource)(nil)
	_ resource.ResourceWithImportState    = (*managedDomainsResource)(nil)
	_ resource.ResourceWithValidateConfig = (*managedDomainsResource)(nil)
	_ resource.ResourceWithUpgradeState   = (*managedDomainsResource)(nil)
)

// the generated model, but "data" is one object instead of a list
type managedDomainsResourceModel struct {
	Data          types.Object `tfsdk:"data"`
	DdosThreshold types.Int64  `tfsdk:"ddos_threshold"`
	DefaultTtl    types.Int64  `tfsdk:"default_ttl"`
	Domainid      types.Int64  `tfsdk:"domainid"`
	MinTtl        types.Int64  `tfsdk:"min_ttl"`
	Name          types.String `tfsdk:"name"`
	OwnerEmail    types.String `tfsdk:"owner_email"`
}

const maybeCreated = "The domain may exist in Imperva. Look for it with the incapdns_managed_domains data source, then import it."

func NewManagedDomainsResource() resource.Resource {
	return &managedDomainsResource{}
}

type managedDomainsResource struct {
	client *client.IncapdnsClient
}

func (r *managedDomainsResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_managed_domain"
}

func (r *managedDomainsResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	s := resource_managed_domain.ManagedDomainResourceSchema(ctx)

	// adjustments the generator doesn't make, done here so regenerating keeps them
	s.MarkdownDescription = "Primary (managed) domain. API operations: " +
		"[Add new primary domain](https://docs-cybersec.thalesgroup.com/bundle/api-docs/page/dns-api-definition.htm?operationId=operations-Primary_%28managed%29_Domain_V3-addPrimaryDomain), " +
		"[Retrieve primary domain details](https://docs-cybersec.thalesgroup.com/bundle/api-docs/page/dns-api-definition.htm?operationId=operations-Primary_%28managed%29_Domain_V3-getPrimaryDomain), " +
		"[Fully update primary domain](https://docs-cybersec.thalesgroup.com/bundle/api-docs/page/dns-api-definition.htm?operationId=operations-Primary_%28managed%29_Domain_V3-fullEditPrimaryDomain), " +
		"[Delete primary domain](https://docs-cybersec.thalesgroup.com/bundle/api-docs/page/dns-api-definition.htm?operationId=operations-Primary_%28managed%29_Domain_V3-deletePrimaryDomain)."

	domainData := s.Attributes["data"].(schema.ListNestedAttribute)

	// the generator drops the enum values of the API specification
	fields := domainData.NestedObject.Attributes
	domainType := fields["type"].(schema.StringAttribute)
	domainType.MarkdownDescription += ". Possible values: Protected, Primary, Secondary."
	fields["type"] = domainType
	status := fields["configuration_status_details"].(schema.SingleNestedAttribute).Attributes
	configurationStatus := status["configuration_status"].(schema.StringAttribute)
	configurationStatus.MarkdownDescription += ". Possible values: DS_VALIDATION_REQUIRED, DNSSEC_VALIDATION_REQUIRED, VALIDATION_REQUIRED, NS_VALIDATION_REQUIRED, DONE."
	status["configuration_status"] = configurationStatus
	// the API wraps one domain in a list. Users read it as one object
	s.Attributes["data"] = schema.SingleNestedAttribute{
		Computed:    true,
		Description: "The domain as the API returns it.",
		Attributes:  fields,
	}
	// version 0 had "data" as a list
	s.Version = 1

	// the ID is assigned by the API and never changes
	s.Attributes["domainid"] = schema.Int64Attribute{
		Computed:      true,
		Description:   s.Attributes["domainid"].GetDescription(),
		PlanModifiers: []planmodifier.Int64{int64planmodifier.UseStateForUnknown()},
	}

	// a different name is a different domain
	name := s.Attributes["name"].(schema.StringAttribute)
	name.PlanModifiers = []planmodifier.String{stringplanmodifier.RequiresReplace()}
	s.Attributes["name"] = name

	// keep the current values of the attributes the user didn't set, and send
	// them again on update
	for _, key := range []string{"default_ttl", "min_ttl"} {
		attribute := s.Attributes[key].(schema.Int64Attribute)
		attribute.PlanModifiers = []planmodifier.Int64{int64planmodifier.UseStateForUnknown()}
		s.Attributes[key] = attribute
	}

	email := s.Attributes["owner_email"].(schema.StringAttribute)
	email.PlanModifiers = []planmodifier.String{stringplanmodifier.UseStateForUnknown()}
	s.Attributes["owner_email"] = email

	resp.Schema = s
}

// UpgradeState converts a version 0 state. The next refresh fills "data" again
func (r *managedDomainsResource) UpgradeState(ctx context.Context) map[int64]resource.StateUpgrader {
	prior := resource_managed_domain.ManagedDomainResourceSchema(ctx)

	return map[int64]resource.StateUpgrader{0: {
		PriorSchema: &prior,
		StateUpgrader: func(ctx context.Context, req resource.UpgradeStateRequest, resp *resource.UpgradeStateResponse) {
			var old resource_managed_domain.ManagedDomainModel

			resp.Diagnostics.Append(req.State.Get(ctx, &old)...)
			if resp.Diagnostics.HasError() {
				return
			}

			data := resp.State.Schema.(schema.Schema).Attributes["data"].GetType().(types.ObjectType)

			resp.Diagnostics.Append(resp.State.Set(ctx, &managedDomainsResourceModel{
				Data:          types.ObjectNull(data.AttrTypes),
				DdosThreshold: old.DdosThreshold,
				DefaultTtl:    old.DefaultTtl,
				Domainid:      old.Domainid,
				MinTtl:        old.MinTtl,
				Name:          old.Name,
				OwnerEmail:    old.OwnerEmail,
			})...)
		},
	}}
}

// ValidateConfig rejects values that would not reach the API as written
func (r *managedDomainsResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	for _, key := range []string{"ddos_threshold", "default_ttl", "min_ttl"} {
		var number types.Int64

		resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root(key), &number)...)

		if number.IsNull() || number.IsUnknown() {
			continue
		}

		// the API uses int32, a larger value would wrap around
		if value := number.ValueInt64(); value < math.MinInt32 || value > math.MaxInt32 {
			resp.Diagnostics.AddAttributeError(path.Root(key), "Number out of range",
				fmt.Sprintf("Use a number from %d to %d.", math.MinInt32, math.MaxInt32))
		} else if value == 0 && key != "ddos_threshold" {
			// the request model has omitempty, so a 0 TTL would never reach the API
			resp.Diagnostics.AddAttributeError(path.Root(key), "Invalid TTL",
				"The provider cannot send 0. Remove the attribute instead.")
		}
	}

	// same for an empty email, and the API keeps the old one
	var email types.String

	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("owner_email"), &email)...)

	if !email.IsNull() && !email.IsUnknown() && email.ValueString() == "" {
		resp.Diagnostics.AddAttributeError(path.Root("owner_email"), "Invalid email",
			"The provider cannot send an empty email. Remove the attribute instead.")
	}

	// domain names are always lowercase. Reject other names instead of changing them,
	// because terraform does not accept a value that differs from the configuration
	var name types.String

	resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root("name"), &name)...)

	// an unknown value is validated again when it is known
	if name.IsUnknown() {
		return
	}

	if name.ValueString() != strings.ToLower(name.ValueString()) {
		resp.Diagnostics.AddAttributeError(path.Root("name"), "Invalid domain name",
			fmt.Sprintf("Write the name in lowercase: %q", strings.ToLower(name.ValueString())))
	}

	// the record resource rejects the final dot too
	if strings.HasSuffix(name.ValueString(), ".") {
		resp.Diagnostics.AddAttributeError(path.Root("name"), "Invalid domain name",
			"Write the name without the final dot.")
	}
}

func (r *managedDomainsResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	// this is duplicated across all Configure, I should make this on a single function
	if req.ProviderData == nil {
		return
	}

	client, ok := req.ProviderData.(*client.IncapdnsClient)
	if !ok || client == nil {
		resp.Diagnostics.AddError(
			"Error on managedDomainsResource.Configure",
			fmt.Sprintf("Expected *client.IncapdnsClient, got %T", req.ProviderData),
		)
		return
	}

	r.client = client
}

func (r *managedDomainsResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data managedDomainsResourceModel

	// Read Terraform plan data into the model
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	domains, err := r.client.PrimaryDomainV3.AddDomain(ctx, toDomainRequest(data))
	if err != nil {
		detail := err.Error()
		// only a 4xx answer proves that nothing was created
		if status := statusCode(err); status < 400 || status > 499 {
			detail += "\n\n" + maybeCreated
		}
		resp.Diagnostics.AddError("Error creating domain", detail)
		return
	}

	if len(domains) != 1 {
		resp.Diagnostics.AddError("The domain may exist",
			fmt.Sprintf("Expected 1 domain, got %d.\n\n%s", len(domains), maybeCreated))
		return
	}

	resp.Diagnostics.Append(saveDomain(ctx, &resp.State, data, domains)...)
}

func (r *managedDomainsResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data managedDomainsResourceModel

	// Read Terraform prior state data into the model
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	domains, err := r.client.PrimaryDomainV3.GetDomain(ctx, data.Domainid.ValueInt64())
	if isNotFound(err) {
		// removed outside terraform, the next plan will create it again
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Error reading domain", err.Error())
		return
	}

	resp.Diagnostics.Append(saveDomain(ctx, &resp.State, data, domains)...)
}

func (r *managedDomainsResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data managedDomainsResourceModel

	// Read Terraform plan data into the model
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	domains, err := r.client.PrimaryDomainV3.UpdateDomain(ctx, data.Domainid.ValueInt64(), toDomainRequest(data))
	if err != nil {
		resp.Diagnostics.AddError("Error updating domain", err.Error())
		return
	}

	resp.Diagnostics.Append(saveDomain(ctx, &resp.State, data, domains)...)
}

func (r *managedDomainsResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data managedDomainsResourceModel

	// Read Terraform prior state data into the model
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	_, err := r.client.PrimaryDomainV3.DeleteDomain(ctx, data.Domainid.ValueInt64())
	if err != nil && !isNotFound(err) {
		resp.Diagnostics.AddError("Error deleting domain", err.Error())
	}
}

func (*managedDomainsResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	id, err := strconv.ParseInt(req.ID, 10, 64)
	if err != nil {
		resp.Diagnostics.AddError("Invalid import ID", err.Error())
		return
	}

	resp.Diagnostics.Append(
		resp.State.SetAttribute(ctx, path.Root("domainid"), id)...,
	)
}

// unknown and null values become zero values, which omitempty leaves out
func toDomainRequest(data managedDomainsResourceModel) models.PrimaryDomainRequest {
	return models.PrimaryDomainRequest{
		Name:          data.Name.ValueString(),
		DdosThreshold: int32(data.DdosThreshold.ValueInt64()),
		OwnerEmail:    data.OwnerEmail.ValueString(),
		DefaultTtl:    int32(data.DefaultTtl.ValueInt64()),
		MinTtl:        int32(data.MinTtl.ValueInt64()),
	}
}

// saveDomain writes the API response to the state. The API wraps a single
// domain in a list, and "data" holds that one domain.
func saveDomain(ctx context.Context, state *tfsdk.State, data managedDomainsResourceModel, domains []models.PrimaryDomainResponse) diag.Diagnostics {
	var diags diag.Diagnostics

	if len(domains) != 1 {
		diags.AddError("Unexpected API response", fmt.Sprintf("Expected 1 domain, got %d", len(domains)))
		return diags
	}
	domain := domains[0]

	data.Domainid = types.Int64Value(domain.Id)
	data.Name = types.StringValue(domain.Name)
	data.DdosThreshold = types.Int64Value(int64(domain.DdosThreshold))
	// the API returns 0 or "" for values that are not set. Keep them null, or
	// the configuration that terraform generates on import is not valid
	data.OwnerEmail = types.StringNull()
	if domain.OwnerEmail != "" {
		data.OwnerEmail = types.StringValue(domain.OwnerEmail)
	}
	data.DefaultTtl = optionalInt(domain.DefaultTtl)
	data.MinTtl = optionalInt(domain.MinTtl)

	diags.Append(state.Set(ctx, &data)...)
	// the tagged client models convert straight into the nested schema
	diags.Append(state.SetAttribute(ctx, path.Root("data"), domain)...)

	return diags
}

func optionalInt(value int32) types.Int64 {
	if value == 0 {
		return types.Int64Null()
	}
	return types.Int64Value(int64(value))
}

// 0 if the API did not answer with an error status
func statusCode(err error) int {
	var apiError *client.APIError
	if errors.As(err, &apiError) {
		return apiError.StatusCode
	}
	return 0
}

func isNotFound(err error) bool {
	return statusCode(err) == http.StatusNotFound
}
