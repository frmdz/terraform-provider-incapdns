package provider

import (
	"context"
	"fmt"
	"maps"
	"math"
	"slices"
	"strconv"
	"strings"
	"terraform-provider-incapdns/internal/client"
	"terraform-provider-incapdns/internal/generated/resource_protected_domain"
	"terraform-provider-incapdns/internal/models"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

var (
	_ resource.ResourceWithConfigure      = (*protectedDomainResource)(nil)
	_ resource.ResourceWithImportState    = (*protectedDomainResource)(nil)
	_ resource.ResourceWithValidateConfig = (*protectedDomainResource)(nil)
	_ resource.ResourceWithModifyPlan     = (*protectedDomainResource)(nil)
)

const allTypes = "ALL_TYPES"

const protectedMaybeCreated = "The domain may exist in Imperva. Look for it in the console, then import it."

// not the generated model: "data" is one object here, and the generator ignores
// the sets (refer to codegen/generator_config.yml)
type protectedDomainResourceModel struct {
	Data                       types.Object `tfsdk:"data"`
	Domainid                   types.Int64  `tfsdk:"domainid"`
	Name                       types.String `tfsdk:"name"`
	DdosThreshold              types.Int64  `tfsdk:"ddos_threshold"`
	OutgoingRequestRateLow     types.Int64  `tfsdk:"outgoing_request_rate_low"`
	OutgoingRequestRateHigh    types.Int64  `tfsdk:"outgoing_request_rate_high"`
	OriginalNsrecords          types.Set    `tfsdk:"original_nsrecords"`
	SafeSubDomains             types.Set    `tfsdk:"safe_sub_domains"`
	ProtectedSafeSubDomainList types.Set    `tfsdk:"protected_safe_sub_domain_list"`
	BlockRecordTypes           types.Set    `tfsdk:"block_record_types"`
}

func NewProtectedDomainResource() resource.Resource {
	return &protectedDomainResource{}
}

type protectedDomainResource struct {
	client *client.IncapdnsClient
}

func (r *protectedDomainResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_protected_domain"
}

func (r *protectedDomainResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	s := resource_protected_domain.ProtectedDomainResourceSchema(ctx)

	// adjustments the generator doesn't make, done here so regenerating keeps them
	s.MarkdownDescription = "Protected domain. API operations: " +
		"[Add new protected domain](https://docs-cybersec.thalesgroup.com/bundle/api-docs/page/dns-api-definition.htm?operationId=operations-Protected_Domain_V3-addProtectedDomain), " +
		"[Retrieve protected domain details](https://docs-cybersec.thalesgroup.com/bundle/api-docs/page/dns-api-definition.htm?operationId=operations-Protected_Domain_V3-getProtectedDomain), " +
		"[Fully update protected domain](https://docs-cybersec.thalesgroup.com/bundle/api-docs/page/dns-api-definition.htm?operationId=operations-Protected_Domain_V3-fullEditProtectedDomain), " +
		"[Delete protected domain](https://docs-cybersec.thalesgroup.com/bundle/api-docs/page/dns-api-definition.htm?operationId=operations-Protected_Domain_V3-deleteProtectedDomain)." +
		"\n\nRules:\n\n" +
		"- Write all names in lowercase and all record types in uppercase.\n" +
		"- Set `safe_sub_domains` or `protected_safe_sub_domain_list`, not the two.\n" +
		"- Each name in `safe_sub_domains` allows all record types. Imperva can have a record with other types. Then `safe_sub_domains` shows it as `\"name (types)\"`, and the next apply removes it.\n" +
		"- Write each record name one time. Put two types in one item, for example `\"A,AAAA\"`.\n" +
		"- Write the types of an item in alphabetical order. Then an import shows no change.\n" +
		"- `original_nsrecords` needs two or more items. Imperva needs it if the domain has no public NS records.\n" +
		"- If you remove an optional argument, the domain keeps the old value. The plan shows that value.\n" +
		"- `ddos_threshold` must be greater than 0.\n" +
		"- The plan of an update keeps the stable values of `data` and shows only the changes. The API changes only `last_saved_at`, the NS check status and the lists that you change."

	// the API wraps the one domain in a list, here it is one object
	fields := s.Attributes["data"].(schema.ListNestedAttribute).NestedObject.Attributes

	// the generator drops the enum values of the API specification
	domainType := fields["type"].(schema.StringAttribute)
	domainType.MarkdownDescription += ". Possible values: Protected, Primary, Secondary."
	fields["type"] = domainType
	status := fields["configuration_status_details"].(schema.SingleNestedAttribute).Attributes
	configurationStatus := status["configuration_status"].(schema.StringAttribute)
	configurationStatus.MarkdownDescription += ". Possible values: DS_VALIDATION_REQUIRED, DNSSEC_VALIDATION_REQUIRED, VALIDATION_REQUIRED, NS_VALIDATION_REQUIRED, DONE."
	status["configuration_status"] = configurationStatus
	s.Attributes["data"] = schema.SingleNestedAttribute{
		Attributes:  fields,
		Computed:    true,
		Description: "The domain as the API returns it. The provider sorts the lists.",
	}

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

	// keep the current values of the attributes the user didn't set. PUT sets
	// the safe records and the block types back to the defaults if they are not sent
	for _, key := range []string{"outgoing_request_rate_low", "outgoing_request_rate_high"} {
		attribute := s.Attributes[key].(schema.Int64Attribute)
		attribute.PlanModifiers = []planmodifier.Int64{int64planmodifier.UseStateForUnknown()}
		s.Attributes[key] = attribute
	}

	ddos := s.Attributes["ddos_threshold"].(schema.Int64Attribute)
	ddos.MarkdownDescription = ddos.GetDescription() + " Use a number greater than 0."
	ddos.Description = ""
	s.Attributes["ddos_threshold"] = ddos

	// the inputs that are also in "data", with the descriptions from there. They
	// are sets, because the API returns the items in a different order each time
	set := func(description string) schema.SetAttribute {
		return schema.SetAttribute{
			ElementType:   types.StringType,
			Optional:      true,
			Computed:      true,
			Description:   description,
			PlanModifiers: []planmodifier.Set{setplanmodifier.UseStateForUnknown()},
		}
	}
	s.Attributes["original_nsrecords"] = set(fields["original_nsrecords"].GetDescription())
	s.Attributes["safe_sub_domains"] = set("Safe record names with all record types. " +
		"To set the types, use protected_safe_sub_domain_list.")

	// the fields of an item must be set (ValidateConfig). They cannot be Required,
	// because terraform then plans null for a set that is not in the configuration
	nestedSet := func(key string) schema.SetNestedAttribute {
		generated := fields[key].(schema.ListNestedAttribute)
		attributes := map[string]schema.Attribute{}
		for name, attribute := range generated.NestedObject.Attributes {
			description := strings.TrimSuffix(attribute.GetDescription(), ".") + ". Set it in each item."
			switch attribute.(type) {
			case schema.BoolAttribute:
				attributes[name] = schema.BoolAttribute{Optional: true, Computed: true, Description: description}
			default:
				attributes[name] = schema.StringAttribute{Optional: true, Computed: true, Description: description}
			}
		}
		return schema.SetNestedAttribute{
			NestedObject:  schema.NestedAttributeObject{Attributes: attributes},
			Optional:      true,
			Computed:      true,
			Description:   generated.GetDescription(),
			PlanModifiers: []planmodifier.Set{setplanmodifier.UseStateForUnknown()},
		}
	}
	s.Attributes["block_record_types"] = nestedSet("block_record_types")
	s.Attributes["protected_safe_sub_domain_list"] = nestedSet("protected_safe_sub_domain_list")

	resp.Schema = s
}

// ValidateConfig rejects values that the API would change, ignore or not receive
func (r *protectedDomainResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var data protectedDomainResourceModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	invalid := func(at path.Path, detail string) {
		resp.Diagnostics.AddAttributeError(at, "Invalid value", detail)
	}

	// unknown and null strings are "" here, so they pass this check
	if name := data.Name.ValueString(); name != strings.ToLower(name) || strings.HasSuffix(name, ".") {
		invalid(path.Root("name"), "Write the name in lowercase, without the final dot.")
	}

	// the API uses int32, a larger value would wrap around
	for key, number := range map[string]types.Int64{
		"ddos_threshold":             data.DdosThreshold,
		"outgoing_request_rate_low":  data.OutgoingRequestRateLow,
		"outgoing_request_rate_high": data.OutgoingRequestRateHigh,
	} {
		if value := number.ValueInt64(); value < math.MinInt32 || value > math.MaxInt32 {
			invalid(path.Root(key), fmt.Sprintf("Use a number from %d to %d.", math.MinInt32, math.MaxInt32))
		}
	}

	// the API rejects a threshold that is not positive
	if !data.DdosThreshold.IsNull() && !data.DdosThreshold.IsUnknown() && data.DdosThreshold.ValueInt64() < 1 {
		invalid(path.Root("ddos_threshold"), "Use a number greater than 0.")
	}

	// an unknown set can become null, so it does not count
	isSet := func(set types.Set) bool { return !set.IsNull() && !set.IsUnknown() }

	if isSet(data.SafeSubDomains) && isSet(data.ProtectedSafeSubDomainList) {
		invalid(path.Root("safe_sub_domains"),
			"Set safe_sub_domains or protected_safe_sub_domain_list, not the two. The API ignores safe_sub_domains if it gets both.")
	}

	// an empty safe list gives the default records, and NS records stay as they are
	for key, set := range map[string]struct {
		value   types.Set
		minimum int
	}{
		"safe_sub_domains":               {data.SafeSubDomains, 1},
		"protected_safe_sub_domain_list": {data.ProtectedSafeSubDomainList, 1},
		"original_nsrecords":             {data.OriginalNsrecords, 2},
	} {
		if isSet(set.value) && len(set.value.Elements()) < set.minimum {
			invalid(path.Root(key), fmt.Sprintf("The minimum number of items is %d. Remove the attribute to keep the current value.", set.minimum))
		}
	}

	// the API merges the items with one name, and the plan would never be empty
	unique := func(at path.Path, seen map[string]bool, value types.String) {
		if value.IsUnknown() {
			return
		}
		text := strings.TrimSuffix(value.ValueString(), ".")
		if text == "" {
			invalid(at, "The value cannot be empty.")
		} else if seen[text] {
			invalid(at, fmt.Sprintf("Write %q one time only.", text))
		}
		seen[text] = true
	}

	for key, set := range map[string]types.Set{"safe_sub_domains": data.SafeSubDomains, "original_nsrecords": data.OriginalNsrecords} {
		seen := map[string]bool{}
		for _, element := range set.Elements() {
			at := path.Root(key).AtSetValue(element)
			value := element.(types.String)
			unique(at, seen, value)
			if value.ValueString() != strings.ToLower(value.ValueString()) {
				invalid(at, "Write the name in lowercase.")
			}
			// the state shows a record with other types as "name (types)"
			if strings.ContainsAny(value.ValueString(), " ()") {
				invalid(at, "Do not write spaces or parentheses. To set the types, use protected_safe_sub_domain_list.")
			}
		}
	}

	seenNames := map[string]bool{}
	for _, element := range data.ProtectedSafeSubDomainList.Elements() {
		object := element.(types.Object)
		if object.IsUnknown() {
			continue
		}
		at := path.Root("protected_safe_sub_domain_list").AtSetValue(element)
		name, _ := object.Attributes()["record_name"].(types.String)
		recordTypes, _ := object.Attributes()["record_types"].(types.String)

		unique(at.AtName("record_name"), seenNames, name)
		if name.ValueString() != strings.ToLower(name.ValueString()) {
			invalid(at.AtName("record_name"), "Write the name in lowercase.")
		}

		if recordTypes.IsUnknown() {
			continue
		}
		// the API rejects lowercase types
		for recordType := range strings.SplitSeq(recordTypes.ValueString(), ",") {
			if recordType == "" || recordType != strings.ToUpper(strings.TrimSpace(recordType)) {
				invalid(at.AtName("record_types"), `Write the types in uppercase with commas and no spaces, for example "A,AAAA".`)
				break
			}
		}
	}

	seenTypes := map[string]bool{}
	for _, element := range data.BlockRecordTypes.Elements() {
		object := element.(types.Object)
		if object.IsUnknown() {
			continue
		}
		at := path.Root("block_record_types").AtSetValue(element).AtName("type")
		recordType, _ := object.Attributes()["type"].(types.String)

		unique(at, seenTypes, recordType)
		if recordType.ValueString() != strings.ToUpper(recordType.ValueString()) {
			invalid(at, "Write the type in uppercase.")
		}

		// the API answers 400 without it
		if enabled, _ := object.Attributes()["enabled"].(types.Bool); enabled.IsNull() {
			invalid(path.Root("block_record_types").AtSetValue(element).AtName("enabled"), "Set the value to true or false.")
		}
	}
}

// ModifyPlan handles the two safe lists. They show the same records, so a change
// to one of them changes the other
func (r *protectedDomainResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	// nothing to keep for a create or a destroy
	if req.State.Raw.IsNull() || req.Plan.Raw.IsNull() {
		return
	}

	for key, other := range map[string]string{
		"safe_sub_domains":               "protected_safe_sub_domain_list",
		"protected_safe_sub_domain_list": "safe_sub_domains",
	} {
		var configured, planned, prior, otherPrior types.Set

		resp.Diagnostics.Append(req.Config.GetAttribute(ctx, path.Root(key), &configured)...)
		resp.Diagnostics.Append(req.Plan.GetAttribute(ctx, path.Root(key), &planned)...)
		resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root(key), &prior)...)
		resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root(other), &otherPrior)...)
		if resp.Diagnostics.HasError() {
			return
		}

		if !configured.IsNull() && !planned.Equal(prior) {
			resp.Diagnostics.Append(resp.Plan.SetAttribute(ctx, path.Root(other),
				types.SetUnknown(otherPrior.ElementType(ctx)))...)
		}
	}

	// a replacement creates a new domain, so nothing stays
	if resp.Diagnostics.HasError() || len(resp.RequiresReplace) > 0 {
		return
	}

	var plan, state protectedDomainResourceModel
	resp.Diagnostics.Append(resp.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() || !plan.Data.IsUnknown() || state.Data.IsNull() || state.Data.IsUnknown() {
		return
	}

	data, diags := protectedDataPlan(ctx, state, plan)
	resp.Diagnostics.Append(diags...)
	if !diags.HasError() {
		resp.Diagnostics.Append(resp.Plan.SetAttribute(ctx, path.Root("data"), data)...)
	}
}

// protectedDataPlan keeps the values of "data" that an update cannot change. The
// others stay unknown, as the API changes them.
func protectedDataPlan(ctx context.Context, state, plan protectedDomainResourceModel) (types.Object, diag.Diagnostics) {
	attributes := maps.Clone(state.Data.Attributes())
	attributeTypes := state.Data.AttributeTypes(ctx)

	var diags diag.Diagnostics
	unknownOf := func(t attr.Type) attr.Value {
		value, err := t.ValueFromTerraform(ctx, tftypes.NewValue(t.TerraformType(ctx), tftypes.UnknownValue))
		if err != nil {
			diags.AddError("Unknown value", err.Error())
		}
		return value
	}
	unknown := func(keys ...string) {
		for _, key := range keys {
			attributes[key] = unknownOf(attributeTypes[key])
		}
	}

	// the API sets this on each save
	unknown("last_saved_at")

	// the adaptive threshold is not in the update request. The API changes only
	// the status of the NS check, Imperva fixes the other values of the status
	// the nested types are custom types, so go through the object
	statusValue, _ := attributes["configuration_status_details"].(basetypes.ObjectValuable)
	statusType, _ := attributeTypes["configuration_status_details"].(basetypes.ObjectTypable)
	var status types.Object
	if statusValue != nil && statusType != nil {
		var statusDiags diag.Diagnostics
		status, statusDiags = statusValue.ToObjectValue(ctx)
		diags.Append(statusDiags...)
	}
	if status.IsNull() || status.IsUnknown() || statusType == nil {
		unknown("configuration_status_details")
	} else {
		fields := maps.Clone(status.Attributes())
		for _, key := range []string{"configuration_status", "status_checked_at", "last_status_date"} {
			if t, ok := status.AttributeTypes(ctx)[key]; ok {
				fields[key] = unknownOf(t)
			}
		}
		object, objectDiags := types.ObjectValue(status.AttributeTypes(ctx), fields)
		diags.Append(objectDiags...)
		if value, valueDiags := statusType.ValueFromObject(ctx, object); !valueDiags.HasError() {
			attributes["configuration_status_details"] = value
		} else {
			diags.Append(valueDiags...)
		}
	}

	attributes["name"] = plan.Name
	attributes["ddos_threshold"] = plan.DdosThreshold
	attributes["outgoing_request_rate_low"] = plan.OutgoingRequestRateLow
	attributes["outgoing_request_rate_high"] = plan.OutgoingRequestRateHigh

	if !plan.OriginalNsrecords.Equal(state.OriginalNsrecords) {
		unknown("original_nsrecords")
	}
	if !plan.BlockRecordTypes.Equal(state.BlockRecordTypes) {
		unknown("block_record_types")
	}
	if !plan.SafeSubDomains.Equal(state.SafeSubDomains) || !plan.ProtectedSafeSubDomainList.Equal(state.ProtectedSafeSubDomainList) {
		unknown("safe_sub_domains", "protected_safe_sub_domain_list")
	}
	if diags.HasError() {
		return types.ObjectUnknown(attributeTypes), diags
	}

	return types.ObjectValue(attributeTypes, attributes)
}

func (r *protectedDomainResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	client, ok := req.ProviderData.(*client.IncapdnsClient)
	if !ok || client == nil {
		resp.Diagnostics.AddError(
			"Error on protectedDomainResource.Configure",
			fmt.Sprintf("Expected *client.IncapdnsClient, got %T", req.ProviderData),
		)
		return
	}

	r.client = client
}

func (r *protectedDomainResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data protectedDomainResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	request, diags := toProtectedDomainRequest(ctx, data)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	domains, err := r.client.ProtectedDomainV3.AddDomain(ctx, request)
	if err != nil {
		detail := err.Error()
		// only a 4xx answer proves that nothing was created
		if status := statusCode(err); status < 400 || status > 499 {
			detail += "\n\n" + protectedMaybeCreated
		}
		resp.Diagnostics.AddError("Error creating domain", detail)
		return
	}

	if len(domains) != 1 {
		resp.Diagnostics.AddError("The domain may exist",
			fmt.Sprintf("Expected 1 domain, got %d.\n\n%s", len(domains), protectedMaybeCreated))
		return
	}

	resp.Diagnostics.Append(saveProtectedDomain(ctx, &resp.State, data, domains)...)
}

func (r *protectedDomainResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data protectedDomainResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	domains, err := r.client.ProtectedDomainV3.GetDomain(ctx, data.Domainid.ValueInt64())
	if isNotFound(err) {
		// removed outside terraform, the next plan will create it again
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Error reading domain", err.Error())
		return
	}

	resp.Diagnostics.Append(saveProtectedDomain(ctx, &resp.State, data, domains)...)
}

func (r *protectedDomainResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data protectedDomainResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	request, diags := toProtectedDomainRequest(ctx, data)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	domains, err := r.client.ProtectedDomainV3.UpdateDomain(ctx, data.Domainid.ValueInt64(), request)
	if err != nil {
		resp.Diagnostics.AddError("Error updating domain", err.Error())
		return
	}

	resp.Diagnostics.Append(saveProtectedDomain(ctx, &resp.State, data, domains)...)
}

func (r *protectedDomainResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data protectedDomainResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	_, err := r.client.ProtectedDomainV3.DeleteDomain(ctx, data.Domainid.ValueInt64())
	if err != nil && !isNotFound(err) {
		resp.Diagnostics.AddError("Error deleting domain", err.Error())
	}
}

func (*protectedDomainResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	id, err := strconv.ParseInt(req.ID, 10, 64)
	if err != nil {
		resp.Diagnostics.AddError("Invalid import ID", err.Error())
		return
	}

	resp.Diagnostics.Append(
		resp.State.SetAttribute(ctx, path.Root("domainid"), id)...,
	)
}

// unknown and null values are left out of the request
func toProtectedDomainRequest(ctx context.Context, data protectedDomainResourceModel) (models.ProtectedDomainRequest, diag.Diagnostics) {
	var diags diag.Diagnostics

	request := models.ProtectedDomainRequest{
		Name:                    data.Name.ValueString(),
		DdosThreshold:           int32(data.DdosThreshold.ValueInt64()),
		OutgoingRequestRateLow:  int32Pointer(data.OutgoingRequestRateLow),
		OutgoingRequestRateHigh: int32Pointer(data.OutgoingRequestRateHigh),
	}

	read := func(set types.Set, target any) {
		if !set.IsNull() && !set.IsUnknown() {
			diags.Append(set.ElementsAs(ctx, target, false)...)
		}
	}
	read(data.OriginalNsrecords, &request.OriginalNSRecords)
	read(data.BlockRecordTypes, &request.BlockRecordTypes)

	// safeSubDomains is never sent, because the API then adds "@" to the names.
	// The typed list is unknown if the user changes safe_sub_domains
	read(data.ProtectedSafeSubDomainList, &request.ProtectedSafeSubDomainList)
	if len(request.ProtectedSafeSubDomainList) == 0 {
		var names []string
		read(data.SafeSubDomains, &names)

		// a name in safe_sub_domains always means all types
		for _, name := range names {
			request.ProtectedSafeSubDomainList = append(request.ProtectedSafeSubDomainList,
				models.ProtectedSafeRecord{RecordName: name, RecordTypes: allTypes})
		}
	}

	return request, diags
}

// a 0 rate must reach the API, so only a missing value is nil
func int32Pointer(value types.Int64) *int32 {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}
	number := int32(value.ValueInt64())
	return &number
}

// saveProtectedDomain writes the API response to the state, like saveDomain.
// "data" holds the domain of the response, with the lists in a fixed order
func saveProtectedDomain(ctx context.Context, state *tfsdk.State, data protectedDomainResourceModel, domains []models.ProtectedDomainResponse) diag.Diagnostics {
	var diags diag.Diagnostics

	if len(domains) != 1 {
		diags.AddError("Unexpected API response", fmt.Sprintf("Expected 1 domain, got %d", len(domains)))
		return diags
	}
	sortProtectedDomain(&domains[0])
	domain := domains[0]

	data.Domainid = types.Int64Value(domain.Id)
	data.Name = types.StringValue(domain.Name)
	data.DdosThreshold = types.Int64Value(int64(domain.DdosThreshold))
	data.OutgoingRequestRateLow = types.Int64Value(int64(domain.OutgoingRequestRateLow))
	data.OutgoingRequestRateHigh = types.Int64Value(int64(domain.OutgoingRequestRateHigh))

	// every safe record is in safe_sub_domains. One with other types than all is
	// "name (types)", which is never in a configuration, so the plan shows it and
	// the next apply sends only the names, with all types
	var safeNames []string
	for _, record := range domain.ProtectedSafeSubDomainList {
		if record.RecordTypes == allTypes {
			safeNames = append(safeNames, record.RecordName)
		} else {
			safeNames = append(safeNames, fmt.Sprintf("%s (%s)", record.RecordName, record.RecordTypes))
		}
	}
	data.SafeSubDomains = asWritten(ctx, &diags, data.SafeSubDomains, safeNames,
		func(name string) string { return name })
	data.OriginalNsrecords = asWritten(ctx, &diags, data.OriginalNsrecords, domain.OriginalNSRecords,
		func(record string) string { return strings.TrimSuffix(record, ".") })
	data.BlockRecordTypes = asWritten(ctx, &diags, data.BlockRecordTypes, domain.BlockRecordTypes,
		func(block models.BlockRecordType) string { return fmt.Sprint(block.Type_, block.Enabled) })
	data.ProtectedSafeSubDomainList = asWritten(ctx, &diags, data.ProtectedSafeSubDomainList, domain.ProtectedSafeSubDomainList,
		func(record models.ProtectedSafeRecord) string {
			return record.RecordName + " " + sortTypes(record.RecordTypes)
		})

	diags.Append(state.Set(ctx, &data)...)
	// the tagged client models convert straight into the nested schema
	diags.Append(state.SetAttribute(ctx, path.Root("data"), domain)...)

	return diags
}

// asWritten keeps the planned or prior set if the API returns the same items in
// another form. Terraform would see that as a change
func asWritten[T any](ctx context.Context, diags *diag.Diagnostics, written types.Set, returned []T, key func(T) string) types.Set {
	keys := func(items []T) []string {
		result := make([]string, len(items))
		for i, item := range items {
			result[i] = key(item)
		}
		slices.Sort(result)
		return result
	}

	if !written.IsNull() && !written.IsUnknown() {
		var items []T
		diags.Append(written.ElementsAs(ctx, &items, false)...)
		if slices.Equal(keys(items), keys(returned)) {
			return written
		}
	}

	// an empty set is not the same as null
	if returned == nil {
		returned = []T{}
	}
	set, setDiags := types.SetValueFrom(ctx, written.ElementType(ctx), returned)
	diags.Append(setDiags...)

	return set
}
