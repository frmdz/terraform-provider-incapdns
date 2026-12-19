package provider

import (
	"context"
	"fmt"
	"math"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"
	"terraform-provider-incapdns/internal/client"
	"terraform-provider-incapdns/internal/generated/resource_managed_domain_records"
	"terraform-provider-incapdns/internal/models"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

var (
	_ resource.ResourceWithConfigure      = (*managedDomainRecordResource)(nil)
	_ resource.ResourceWithImportState    = (*managedDomainRecordResource)(nil)
	_ resource.ResourceWithValidateConfig = (*managedDomainRecordResource)(nil)
)

// the API answers 500 to concurrent writes, and terraform runs them in parallel
var recordWrites sync.Mutex

// lockRecordWrites logs how long a parallel write waits. The returned function unlocks
func lockRecordWrites(ctx context.Context, domainID int64, name string) func() {
	start := time.Now()
	// a number field becomes a float64 in the log, and a large ID loses digits
	domain := fmt.Sprint(domainID)
	tflog.Debug(ctx, "Waiting for the record write lock", map[string]any{
		"domain_id": domain,
		"name":      name,
	})
	recordWrites.Lock()
	tflog.Debug(ctx, "Record write lock acquired", map[string]any{
		"domain_id": domain,
		"name":      name,
		"waited":    time.Since(start).String(),
	})
	return recordWrites.Unlock
}

// data holds the parts of one value. Other types are left to the API
var dataItems = map[string]int{"A": 1, "AAAA": 1, "CNAME": 1, "TXT": 1, "NS": 1, "PTR": 1, "MX": 2, "SRV": 4}

// the generated model holds the whole zone, this resource is a single record
type managedDomainRecordModel struct {
	DomainID  types.Int64  `tfsdk:"domain_id"`
	ID        types.Int64  `tfsdk:"id"`
	Name      types.String `tfsdk:"name"`
	Type      types.String `tfsdk:"type"`
	ClassType types.String `tfsdk:"class_type"`
	Data      types.List   `tfsdk:"data"`
	TTL       types.Int64  `tfsdk:"ttl"`
	Comment   types.String `tfsdk:"comment"`
}

func NewManagedDomainRecordResource() resource.Resource {
	return &managedDomainRecordResource{}
}

type managedDomainRecordResource struct {
	client *client.IncapdnsClient
}

func (r *managedDomainRecordResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_managed_domain_record"
}

func (r *managedDomainRecordResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	// the generated attributes of one record are all computed, only reuse the descriptions
	generated := resource_managed_domain_records.ManagedDomainRecordsResourceSchema(ctx).
		Attributes["dns_records"].(schema.ListNestedAttribute).NestedObject.Attributes
	description := func(key string) string { return generated[key].GetDescription() }

	resp.Schema = schema.Schema{
		MarkdownDescription: "One DNS record of a primary (managed) domain. API operations: " +
			"[Add domain records](https://docs-cybersec.thalesgroup.com/bundle/api-docs/page/dns-api-definition.htm?operationId=operations-Primary_%28managed%29_Domain_DNS_Records-addRecords), " +
			"[Get domain records](https://docs-cybersec.thalesgroup.com/bundle/api-docs/page/dns-api-definition.htm?operationId=operations-Primary_%28managed%29_Domain_DNS_Records-getRecords), " +
			"[Edit domain records](https://docs-cybersec.thalesgroup.com/bundle/api-docs/page/dns-api-definition.htm?operationId=operations-Primary_%28managed%29_Domain_DNS_Records-editRecords), " +
			"[Delete domain records](https://docs-cybersec.thalesgroup.com/bundle/api-docs/page/dns-api-definition.htm?operationId=operations-Primary_%28managed%29_Domain_DNS_Records-deleteRecords)." +
			"\n\nRules:\n\n" +
			"- Write the full name in lowercase, without the final dot.\n" +
			"- Write `type` and `class_type` in uppercase.\n" +
			"- Make one resource for each value. For example, two IP addresses need two resources.\n" +
			"- For MX, `data` has two items: priority and server.\n" +
			"- For SRV, `data` has four items: priority, weight, port and target.\n" +
			"- For A, AAAA, CNAME, TXT, NS and PTR, `data` has one item.",
		Attributes: map[string]schema.Attribute{
			// a record can't move to another domain
			"domain_id": schema.Int64Attribute{
				Required:      true,
				Description:   "The domain’s Imperva ID. The domain ID is provided as part of the response when a domain is first added. You can also retrieve it using the GET HTTP method.",
				PlanModifiers: []planmodifier.Int64{int64planmodifier.RequiresReplace()},
			},
			// the ID survives edits, even of the name and the type
			"id": schema.Int64Attribute{
				Computed:      true,
				Description:   description("id"),
				PlanModifiers: []planmodifier.Int64{int64planmodifier.UseStateForUnknown()},
			},
			"name": schema.StringAttribute{Required: true, Description: description("name")},
			"type": schema.StringAttribute{Required: true, Description: description("type") + ". Possible values: A, AAAA, NS, MX, TXT, CNAME, SRV, PTR."},
			// the API answers 500 without a class
			"class_type": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Default:     stringdefault.StaticString("IN"),
				Description: description("class_type") + ". Possible values: IN, CH, HS.",
			},
			"data":    schema.ListAttribute{ElementType: types.StringType, Required: true, Description: description("data")},
			"ttl":     schema.Int64Attribute{Optional: true, Description: description("ttl")},
			"comment": schema.StringAttribute{Optional: true, Description: description("comment")},
		},
	}
}

// ValidateConfig rejects values that the API would change or not receive
func (r *managedDomainRecordResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var data managedDomainRecordModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// unknown and null strings are "" here, so they pass these checks
	if name := data.Name.ValueString(); name != strings.ToLower(name) || strings.HasSuffix(name, ".") {
		resp.Diagnostics.AddAttributeError(path.Root("name"), "Invalid record name",
			"Write the full name in lowercase, without the final dot.")
	}

	for key, value := range map[string]types.String{"type": data.Type, "class_type": data.ClassType} {
		if value.ValueString() != strings.ToUpper(value.ValueString()) {
			resp.Diagnostics.AddAttributeError(path.Root(key), "Invalid value", "Write the value in uppercase.")
		}
	}

	if !data.TTL.IsNull() && !data.TTL.IsUnknown() {
		if ttl := data.TTL.ValueInt64(); ttl < 1 || ttl > math.MaxInt32 {
			resp.Diagnostics.AddAttributeError(path.Root("ttl"), "Invalid TTL",
				fmt.Sprintf("Use a number from 1 to %d, or remove the attribute.", math.MaxInt32))
		}
	}

	// the request model omits an empty comment, and the API returns none
	if !data.Comment.IsNull() && !data.Comment.IsUnknown() && data.Comment.ValueString() == "" {
		resp.Diagnostics.AddAttributeError(path.Root("comment"), "Invalid comment",
			"Remove the attribute instead of writing an empty comment.")
	}

	if !data.Data.IsNull() && !data.Data.IsUnknown() {
		count := len(data.Data.Elements())
		want, known := dataItems[data.Type.ValueString()]

		if count == 0 {
			resp.Diagnostics.AddAttributeError(path.Root("data"), "Invalid data", "The list cannot be empty.")
		} else if known && count != want {
			resp.Diagnostics.AddAttributeError(path.Root("data"), "Invalid data",
				fmt.Sprintf("The number of items for type %s is %d, not %d. Use one resource for each value.",
					data.Type.ValueString(), want, count))
		}
	}
}

func (r *managedDomainRecordResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	client, ok := req.ProviderData.(*client.IncapdnsClient)
	if !ok || client == nil {
		resp.Diagnostics.AddError(
			"Error on managedDomainRecordResource.Configure",
			fmt.Sprintf("Expected *client.IncapdnsClient, got %T", req.ProviderData),
		)
		return
	}

	r.client = client
}

func (r *managedDomainRecordResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data managedDomainRecordModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	record, diags := toRecordRequest(ctx, data)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	const recordMaybeCreated = "The record may exist in Imperva. Look for it in the console, then import it."

	unlock := lockRecordWrites(ctx, data.DomainID.ValueInt64(), data.Name.ValueString())
	defer unlock()

	// the IDs before the write tell the new record apart from an identical old one
	before, err := r.client.PrimaryDomainRecords.GetRecords(ctx, data.DomainID.ValueInt64())
	if err != nil {
		resp.Diagnostics.AddError("Error reading records", err.Error())
		return
	}
	existing := map[int64]bool{}
	for _, other := range slices.Concat(before.DnsRecords, before.UnsupportedDnsRecords) {
		existing[other.Id] = true
	}

	zone, err := r.client.PrimaryDomainRecords.AddRecords(ctx, data.DomainID.ValueInt64(), []models.ManagedDomainRecordRequest{record})
	if err != nil {
		detail := err.Error()
		// only a 4xx answer proves that nothing was created
		if status := statusCode(err); status < 400 || status > 499 {
			detail += "\n\n" + recordMaybeCreated
		}
		resp.Diagnostics.AddError("Error creating record", detail)
		return
	}

	// the API returns the whole zone. Do not compare data, because the API can change it
	created, found := findRecord(zone, func(other models.ManagedDomainRecordRequest) bool {
		return !existing[other.Id] &&
			strings.TrimSuffix(other.Name, ".") == record.Name &&
			other.Type_ == record.Type_
	})
	if !found {
		resp.Diagnostics.AddError("Record not found in the API response", recordMaybeCreated)
		return
	}

	resp.Diagnostics.Append(saveRecord(ctx, &data, created)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *managedDomainRecordResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data managedDomainRecordModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	zone, err := r.client.PrimaryDomainRecords.GetRecords(ctx, data.DomainID.ValueInt64())
	if isMissing(err) {
		// the domain is gone, and its records with it
		tflog.Debug(ctx, "Domain not found, removing the record from state", map[string]any{
			"domain_id": fmt.Sprint(data.DomainID.ValueInt64()),
			"record_id": fmt.Sprint(data.ID.ValueInt64()),
			"error":     err.Error(),
		})
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Error reading record", err.Error())
		return
	}

	record, found := findRecord(zone, hasID(data.ID.ValueInt64()))
	if !found {
		tflog.Debug(ctx, "Record not found in the zone, removing from state", map[string]any{
			"domain_id": fmt.Sprint(data.DomainID.ValueInt64()),
			"record_id": fmt.Sprint(data.ID.ValueInt64()),
		})
		resp.State.RemoveResource(ctx)
		return
	}

	resp.Diagnostics.Append(saveRecord(ctx, &data, record)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *managedDomainRecordResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data managedDomainRecordModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	record, diags := toRecordRequest(ctx, data)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	unlock := lockRecordWrites(ctx, data.DomainID.ValueInt64(), data.Name.ValueString())
	defer unlock()

	// PUT replaces the records in the list and leaves the others alone
	zone, err := r.client.PrimaryDomainRecords.EditRecords(ctx, data.DomainID.ValueInt64(), []models.ManagedDomainRecordRequest{record})
	if err != nil {
		resp.Diagnostics.AddError("Error updating record", err.Error())
		return
	}

	updated, found := findRecord(zone, hasID(record.Id))
	if !found {
		resp.Diagnostics.AddError("Unexpected API response", fmt.Sprintf("Record %d is not in the response", record.Id))
		return
	}

	resp.Diagnostics.Append(saveRecord(ctx, &data, updated)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *managedDomainRecordResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data managedDomainRecordModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	unlock := lockRecordWrites(ctx, data.DomainID.ValueInt64(), data.Name.ValueString())
	defer unlock()

	_, err := r.client.PrimaryDomainRecords.DeleteRecords(ctx, data.DomainID.ValueInt64(), []int64{data.ID.ValueInt64()})
	if isMissing(err) {
		tflog.Debug(ctx, "Record already absent, ignoring the delete", map[string]any{
			"domain_id": fmt.Sprint(data.DomainID.ValueInt64()),
			"record_id": fmt.Sprint(data.ID.ValueInt64()),
		})
	}
	if err != nil && !isMissing(err) {
		resp.Diagnostics.AddError("Error deleting record", err.Error())
	}
}

// the import ID is "<domain_id>/<record_id>"
func (*managedDomainRecordResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	domain, record, _ := strings.Cut(req.ID, "/")
	domainID, domainErr := strconv.ParseInt(domain, 10, 64)
	recordID, recordErr := strconv.ParseInt(record, 10, 64)
	if domainErr != nil || recordErr != nil {
		resp.Diagnostics.AddError("Invalid import ID", "Use <domain_id>/<record_id>.")
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("domain_id"), domainID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), recordID)...)
}

// unknown and null values become zero values. The id of a new record is 0
func toRecordRequest(ctx context.Context, data managedDomainRecordModel) (models.ManagedDomainRecordRequest, diag.Diagnostics) {
	record := models.ManagedDomainRecordRequest{
		Id:        data.ID.ValueInt64(),
		Name:      data.Name.ValueString(),
		Ttl:       int32(data.TTL.ValueInt64()),
		Type_:     data.Type.ValueString(),
		ClassType: data.ClassType.ValueString(),
		Comment:   data.Comment.ValueString(),
	}

	var diags diag.Diagnostics
	if !data.Data.IsUnknown() {
		diags = data.Data.ElementsAs(ctx, &record.Data, false)
	}

	return record, diags
}

func saveRecord(ctx context.Context, data *managedDomainRecordModel, record models.ManagedDomainRecordRequest) diag.Diagnostics {
	list, diags := types.ListValueFrom(ctx, types.StringType, record.Data)

	data.ID = types.Int64Value(record.Id)
	// the API adds the final dot
	data.Name = types.StringValue(strings.TrimSuffix(record.Name, "."))
	data.Type = types.StringValue(record.Type_)
	data.ClassType = types.StringValue(record.ClassType)
	data.Data = list
	data.TTL = optionalInt(record.Ttl)
	data.Comment = types.StringNull()
	if record.Comment != "" {
		data.Comment = types.StringValue(record.Comment)
	}

	return diags
}

func findRecord(zone models.ManagedDomainRecordResponse, match func(models.ManagedDomainRecordRequest) bool) (models.ManagedDomainRecordRequest, bool) {
	records := slices.Concat(zone.DnsRecords, zone.UnsupportedDnsRecords)

	i := slices.IndexFunc(records, match)
	if i < 0 {
		return models.ManagedDomainRecordRequest{}, false
	}

	return records[i], true
}

func hasID(id int64) func(models.ManagedDomainRecordRequest) bool {
	return func(record models.ManagedDomainRecordRequest) bool { return record.Id == id }
}

// the records API answers 400, not 404, for a domain or a record that is not there
func isMissing(err error) bool {
	return isNotFound(err) || statusCode(err) == http.StatusBadRequest &&
		strings.Contains(err.Error(), "does not exists")
}
