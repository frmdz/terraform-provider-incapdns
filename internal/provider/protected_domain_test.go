package provider

import (
	"context"
	"maps"
	"slices"
	"strings"
	"terraform-provider-incapdns/internal/models"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// a state with the schema of the resource, and every attribute null
func protectedState(t *testing.T) tfsdk.State {
	ctx := context.Background()

	var resp resource.SchemaResponse
	NewProtectedDomainResource().Schema(ctx, resource.SchemaRequest{}, &resp)
	objectType := resp.Schema.Type().TerraformType(ctx).(tftypes.Object)

	values := map[string]tftypes.Value{}
	for key, attributeType := range objectType.AttributeTypes {
		values[key] = tftypes.NewValue(attributeType, nil)
	}

	return tfsdk.State{Schema: resp.Schema, Raw: tftypes.NewValue(objectType, values)}
}

func protectedModel(t *testing.T, state tfsdk.State) protectedDomainResourceModel {
	var data protectedDomainResourceModel
	if diags := state.Get(context.Background(), &data); diags.HasError() {
		t.Fatal(diags)
	}
	return data
}

func saveForTest(t *testing.T, state *tfsdk.State, domain models.ProtectedDomainResponse) protectedDomainResourceModel {
	diags := saveProtectedDomain(context.Background(), state, protectedModel(t, *state), []models.ProtectedDomainResponse{domain})
	if diags.HasError() {
		t.Fatal(diags)
	}
	return protectedModel(t, *state)
}

func TestProtectedDomainConversion(t *testing.T) {
	full := models.ProtectedDomainResponse{
		Id: 7, Name: "example.com", DdosThreshold: 500, OutgoingRequestRateHigh: 750,
		SafeSubDomains: []string{"@", "www"},
		ProtectedSafeSubDomainList: []models.ProtectedSafeRecord{
			{RecordName: "@", RecordTypes: "A,AAAA"}, {RecordName: "www", RecordTypes: "ALL_TYPES"},
		},
		OriginalNSRecords:          []string{"ns1.example.net.", "ns2.example.net."},
		BlockRecordTypes:           []models.BlockRecordType{{Type_: "ANY", Enabled: true}},
		ConfigurationStatusDetails: &models.DomainConfigurationInfo{ConfigurationStatus: "DONE"},
		AdaptiveThreshold:          &models.AdaptiveThresholdRequestDto{},
	}

	// empty lists and absent objects
	bare := models.ProtectedDomainResponse{Id: 7, Name: "example.com"}

	for _, response := range []models.ProtectedDomainResponse{full, bare} {
		state := protectedState(t)
		data := saveForTest(t, &state, response)

		if !state.Raw.IsFullyKnown() {
			t.Error("unknown values in state")
		}
		// "data" is one object, not a list
		var id types.Int64
		if diags := state.GetAttribute(context.Background(), path.Root("data").AtName("id"), &id); diags.HasError() || id.ValueInt64() != 7 {
			t.Error(id, diags)
		}
		// an empty list is not null, or "block_record_types = []" would never apply
		if data.BlockRecordTypes.IsNull() || data.Data.IsNull() {
			t.Errorf("got %+v", data)
		}
	}
}

// the API can return another order, another order of the types or a final dot
func TestProtectedDomainKeepsWrittenForm(t *testing.T) {
	ctx := context.Background()

	written := models.ProtectedDomainResponse{
		Id: 7, Name: "example.com",
		ProtectedSafeSubDomainList: []models.ProtectedSafeRecord{
			{RecordName: "www", RecordTypes: "TXT,A"}, {RecordName: "@", RecordTypes: "A"},
		},
		OriginalNSRecords: []string{"ns2.example.net", "ns1.example.net"},
		BlockRecordTypes:  []models.BlockRecordType{{Type_: "ANY", Enabled: false}},
	}
	returned := written
	returned.ProtectedSafeSubDomainList = []models.ProtectedSafeRecord{
		{RecordName: "@", RecordTypes: "A"}, {RecordName: "www", RecordTypes: "A,TXT"},
	}
	returned.OriginalNSRecords = []string{"ns1.example.net.", "ns2.example.net."}

	// the state as a plan leaves it, with the form of the configuration
	state := protectedState(t)
	for key, value := range map[string]any{
		"protected_safe_sub_domain_list": written.ProtectedSafeSubDomainList,
		"original_nsrecords":             written.OriginalNSRecords,
		"block_record_types":             written.BlockRecordTypes,
	} {
		if diags := state.SetAttribute(ctx, path.Root(key), value); diags.HasError() {
			t.Fatal(diags)
		}
	}
	before := protectedModel(t, state)
	after := saveForTest(t, &state, returned)

	if !after.ProtectedSafeSubDomainList.Equal(before.ProtectedSafeSubDomainList) || !after.OriginalNsrecords.Equal(before.OriginalNsrecords) {
		t.Errorf("got %v %v", after.ProtectedSafeSubDomainList, after.OriginalNsrecords)
	}

	// "data" does not depend on the order of the response
	reordered := returned
	reordered.ProtectedSafeSubDomainList = slices.Clone(returned.ProtectedSafeSubDomainList)
	reordered.OriginalNSRecords = slices.Clone(returned.OriginalNSRecords)
	slices.Reverse(reordered.ProtectedSafeSubDomainList)
	slices.Reverse(reordered.OriginalNSRecords)
	if again := saveForTest(t, &state, reordered); !again.Data.Equal(after.Data) {
		t.Errorf("got %v, want %v", again.Data, after.Data)
	}

	// a real change is not hidden
	returned.BlockRecordTypes = []models.BlockRecordType{{Type_: "ANY", Enabled: true}}
	if saveForTest(t, &state, returned).BlockRecordTypes.Equal(before.BlockRecordTypes) {
		t.Error("the change of enabled is not in state")
	}
}

func TestProtectedDomainRequest(t *testing.T) {
	ctx := context.Background()

	state := protectedState(t)

	// nothing set: nothing optional is sent
	request, diags := toProtectedDomainRequest(ctx, protectedModel(t, state))
	if diags.HasError() || request.BlockRecordTypes != nil || request.OutgoingRequestRateLow != nil ||
		request.SafeSubDomains != nil || request.ProtectedSafeSubDomainList != nil {
		t.Errorf("got %+v, %v", request, diags)
	}

	domain := models.ProtectedDomainResponse{
		Id: 7, Name: "example.com",
		ProtectedSafeSubDomainList: []models.ProtectedSafeRecord{{RecordName: "www", RecordTypes: "A"}},
	}
	data := saveForTest(t, &state, domain)

	// the current values are sent again, with the types of each safe record
	request, diags = toProtectedDomainRequest(ctx, data)
	if diags.HasError() || request.BlockRecordTypes == nil || request.OutgoingRequestRateLow == nil ||
		request.SafeSubDomains != nil || !slices.Equal(request.ProtectedSafeSubDomainList, domain.ProtectedSafeSubDomainList) {
		t.Errorf("got %+v, %v", request, diags)
	}

	// the user changed the names, so ModifyPlan made the typed list unknown. The
	// API adds "@" to safeSubDomains, so the names go in the typed list, with all
	// types, also the name "www" that has the type A in the state
	data.ProtectedSafeSubDomainList = types.SetUnknown(data.ProtectedSafeSubDomainList.ElementType(ctx))
	data.SafeSubDomains = types.SetValueMust(types.StringType, []attr.Value{types.StringValue("mail"), types.StringValue("www")})

	request, diags = toProtectedDomainRequest(ctx, data)
	slices.SortFunc(request.ProtectedSafeSubDomainList, func(a, b models.ProtectedSafeRecord) int {
		return strings.Compare(a.RecordName, b.RecordName)
	})
	want := []models.ProtectedSafeRecord{{RecordName: "mail", RecordTypes: "ALL_TYPES"}, {RecordName: "www", RecordTypes: "ALL_TYPES"}}
	if diags.HasError() || request.SafeSubDomains != nil || !slices.Equal(request.ProtectedSafeSubDomainList, want) {
		t.Errorf("got %+v, %v", request, diags)
	}
}

// every safe record is in safe_sub_domains. A record with other types is
// "name (types)", so a change in the console is a change in the plan
func TestProtectedDomainSafeNamesView(t *testing.T) {
	ctx := context.Background()

	names := func(data protectedDomainResourceModel) []string {
		var result []string
		if diags := data.SafeSubDomains.ElementsAs(ctx, &result, false); diags.HasError() {
			t.Fatal(diags)
		}
		slices.Sort(result)
		return result
	}

	domain := models.ProtectedDomainResponse{
		Id: 7, Name: "example.com",
		ProtectedSafeSubDomainList: []models.ProtectedSafeRecord{
			{RecordName: "www", RecordTypes: "ALL_TYPES"}, {RecordName: "api", RecordTypes: "A"},
			{RecordName: "mail", RecordTypes: "TXT,A"}, {RecordName: "@", RecordTypes: "ALL_TYPES"},
		},
	}

	state := protectedState(t)
	data := saveForTest(t, &state, domain)
	want := []string{"@", "api (A)", "mail (A,TXT)", "www"}
	if got := names(data); !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}

	// "data" shows the response as it is
	var records []models.ProtectedSafeRecord
	if diags := state.GetAttribute(ctx, path.Root("data").AtName("protected_safe_sub_domain_list"), &records); diags.HasError() || len(records) != 4 {
		t.Errorf("got %v, %v", records, diags)
	}

	// a narrowed name that is in the configuration: the state has "www (A)", not
	// "www", so the plan differs from the configuration
	domain.ProtectedSafeSubDomainList = []models.ProtectedSafeRecord{{RecordName: "www", RecordTypes: "A"}}
	if got := names(saveForTest(t, &state, domain)); !slices.Equal(got, []string{"www (A)"}) {
		t.Errorf("got %v", got)
	}

	// the configuration written in the state is kept if the API agrees
	domain.ProtectedSafeSubDomainList = []models.ProtectedSafeRecord{{RecordName: "www", RecordTypes: "ALL_TYPES"}}
	written := protectedModel(t, state)
	written.SafeSubDomains = types.SetValueMust(types.StringType, []attr.Value{types.StringValue("www")})
	if diags := state.Set(ctx, &written); diags.HasError() {
		t.Fatal(diags)
	}
	if got := names(saveForTest(t, &state, domain)); !slices.Equal(got, []string{"www"}) {
		t.Errorf("got %v", got)
	}

	// no safe records: an empty set, not null
	domain.ProtectedSafeSubDomainList = nil
	data = saveForTest(t, &state, domain)
	if data.SafeSubDomains.IsNull() || len(data.SafeSubDomains.Elements()) != 0 {
		t.Errorf("got %v", data.SafeSubDomains)
	}
}

// the API wraps the domain in a list, and "data" can hold only one
func TestProtectedDomainNeedsOneDomain(t *testing.T) {
	for _, domains := range [][]models.ProtectedDomainResponse{nil, {{Id: 1}, {Id: 2}}} {
		state := protectedState(t)
		if diags := saveProtectedDomain(context.Background(), &state, protectedModel(t, state), domains); !diags.HasError() {
			t.Errorf("%d domains: no error", len(domains))
		}
	}
}

func validateProtected(state tfsdk.State) resource.ValidateConfigResponse {
	var resp resource.ValidateConfigResponse
	(&protectedDomainResource{}).ValidateConfig(context.Background(), resource.ValidateConfigRequest{
		Config: tfsdk.Config{Schema: state.Schema, Raw: state.Raw},
	}, &resp)
	return resp
}

func TestProtectedDomainValidation(t *testing.T) {
	ctx := context.Background()

	type safe = []models.ProtectedSafeRecord
	type block = []models.BlockRecordType

	for _, test := range []struct {
		name   string
		values map[string]any
		valid  bool
	}{
		{"required only", nil, true},
		{"all", map[string]any{
			"original_nsrecords":             []string{"ns1.example.net", "ns2.example.net"},
			"protected_safe_sub_domain_list": safe{{RecordName: "@", RecordTypes: "A,AAAA"}, {RecordName: "www", RecordTypes: "ALL_TYPES"}},
			"block_record_types":             block{{Type_: "ANY", Enabled: false}},
			"outgoing_request_rate_low":      0,
		}, true},
		{"no block types", map[string]any{"block_record_types": block{}}, true},
		{"uppercase name", map[string]any{"name": "Example.com"}, false},
		{"final dot", map[string]any{"name": "example.com."}, false},
		{"large threshold", map[string]any{"ddos_threshold": int64(1) << 32}, false},
		{"zero threshold", map[string]any{"ddos_threshold": 0}, false},
		{"negative threshold", map[string]any{"ddos_threshold": -1}, false},
		{"large rate", map[string]any{"outgoing_request_rate_high": int64(1) << 32}, false},
		{"both safe lists", map[string]any{
			"safe_sub_domains":               []string{"www"},
			"protected_safe_sub_domain_list": safe{{RecordName: "www", RecordTypes: "A"}},
		}, false},
		{"empty safe names", map[string]any{"safe_sub_domains": []string{}}, false},
		{"empty safe list", map[string]any{"protected_safe_sub_domain_list": safe{}}, false},
		{"one NS record", map[string]any{"original_nsrecords": []string{"ns1.example.net"}}, false},
		{"same NS record", map[string]any{"original_nsrecords": []string{"ns1.example.net", "ns1.example.net."}}, false},
		{"uppercase safe name", map[string]any{"safe_sub_domains": []string{"WWW"}}, false},
		{"state form of a safe name", map[string]any{"safe_sub_domains": []string{"api (A)"}}, false},
		{"same record name", map[string]any{"protected_safe_sub_domain_list": safe{{RecordName: "www", RecordTypes: "A"}, {RecordName: "www", RecordTypes: "AAAA"}}}, false},
		{"lowercase record type", map[string]any{"protected_safe_sub_domain_list": safe{{RecordName: "www", RecordTypes: "a"}}}, false},
		{"space in record types", map[string]any{"protected_safe_sub_domain_list": safe{{RecordName: "www", RecordTypes: "A, AAAA"}}}, false},
		{"empty record types", map[string]any{"protected_safe_sub_domain_list": safe{{RecordName: "www"}}}, false},
		{"lowercase block type", map[string]any{"block_record_types": block{{Type_: "any"}}}, false},
		{"same block type", map[string]any{"block_record_types": block{{Type_: "ANY"}, {Type_: "ANY", Enabled: true}}}, false},
	} {
		state := protectedState(t)
		values := map[string]any{"name": "example.com", "ddos_threshold": 500}
		maps.Copy(values, test.values)
		for key, value := range values {
			if diags := state.SetAttribute(ctx, path.Root(key), value); diags.HasError() {
				t.Fatal(test.name, diags)
			}
		}

		if resp := validateProtected(state); resp.Diagnostics.HasError() == test.valid {
			t.Errorf("%s: %v", test.name, resp.Diagnostics)
		}
	}

	// unknown values pass, they are validated again when they are known
	state := protectedState(t)
	data := protectedModel(t, state)
	data.SafeSubDomains = types.SetUnknown(types.StringType)
	data.ProtectedSafeSubDomainList = types.SetUnknown(data.ProtectedSafeSubDomainList.ElementType(ctx))
	data.OriginalNsrecords = types.SetValueMust(types.StringType, []attr.Value{types.StringUnknown(), types.StringUnknown()})
	if diags := state.Set(ctx, &data); diags.HasError() {
		t.Fatal(diags)
	}
	if resp := validateProtected(state); resp.Diagnostics.HasError() {
		t.Error(resp.Diagnostics)
	}
}

// an update keeps the stable values of "data", the API sets the others
func TestProtectedDomainDataPlan(t *testing.T) {
	ctx := context.Background()

	state := protectedState(t)
	prior := saveForTest(t, &state, models.ProtectedDomainResponse{
		Id: 7, Name: "example.com", AccountId: 3, CreationDate: 100, Type_: "Protected", DdosThreshold: 500,
		ProtectedSafeSubDomainList: []models.ProtectedSafeRecord{{RecordName: "www", RecordTypes: "ALL_TYPES"}},
		OriginalNSRecords:          []string{"ns1.example.net.", "ns2.example.net."},
		BlockRecordTypes:           []models.BlockRecordType{{Type_: "ANY", Enabled: true}},
		AdaptiveThreshold:          &models.AdaptiveThresholdRequestDto{},
		ConfigurationStatusDetails: &models.DomainConfigurationInfo{
			ConfigurationStatus: "NS_VALIDATION_REQUIRED", StatusCheckedAt: 5, LastStatusDate: 4,
			ImpervaNsRecords: []string{"a.example.net"}, ValidationRecord: "txt",
		},
	})

	field := func(data types.Object, key string) attr.Value { return data.Attributes()[key] }

	// only the threshold changes
	plan := prior
	plan.DdosThreshold = types.Int64Value(900)
	data, diags := protectedDataPlan(ctx, prior, plan)
	if diags.HasError() {
		t.Fatal(diags)
	}
	for _, key := range []string{"id", "account_id", "creation_date", "type", "adaptive_threshold", "is_adaptive_threshold_enabled", "original_nsrecords", "block_record_types", "safe_sub_domains", "protected_safe_sub_domain_list"} {
		if !field(data, key).Equal(field(prior.Data, key)) {
			t.Errorf("%s changed: %v", key, field(data, key))
		}
	}
	for _, key := range []string{"last_saved_at"} {
		if !field(data, key).IsUnknown() {
			t.Errorf("%s is known: %v", key, field(data, key))
		}
	}
	if got := field(data, "ddos_threshold"); !got.Equal(types.Int64Value(900)) {
		t.Errorf("ddos_threshold is %v", got)
	}

	// of the status, only the NS check values are unknown
	status, _ := field(data, "configuration_status_details").(basetypes.ObjectValuable).ToObjectValue(ctx)
	if status.IsUnknown() || status.IsNull() {
		t.Fatalf("status is %v", status)
	}
	priorStatus, _ := field(prior.Data, "configuration_status_details").(basetypes.ObjectValuable).ToObjectValue(ctx)
	for key, value := range status.Attributes() {
		changes := key == "configuration_status" || key == "status_checked_at" || key == "last_status_date"
		if value.IsUnknown() != changes || (!changes && !value.Equal(priorStatus.Attributes()[key])) {
			t.Errorf("status %s is %v", key, value)
		}
	}

	// objects that are null in the state: the status becomes unknown, the
	// adaptive threshold stays null
	bare := protectedState(t)
	empty := saveForTest(t, &bare, models.ProtectedDomainResponse{Id: 8, Name: "example.org", DdosThreshold: 500})
	data, diags = protectedDataPlan(ctx, empty, empty)
	if diags.HasError() {
		t.Fatal(diags)
	}
	if !field(data, "configuration_status_details").IsUnknown() || !field(data, "adaptive_threshold").IsNull() {
		t.Errorf("got %v, %v", field(data, "configuration_status_details"), field(data, "adaptive_threshold"))
	}

	// a list that the request changes is unknown, also the other safe list
	plan = prior
	plan.BlockRecordTypes = types.SetValueMust(prior.BlockRecordTypes.ElementType(ctx), nil)
	plan.SafeSubDomains = types.SetValueMust(types.StringType, []attr.Value{types.StringValue("mail")})
	data, diags = protectedDataPlan(ctx, prior, plan)
	if diags.HasError() {
		t.Fatal(diags)
	}
	for _, key := range []string{"block_record_types", "safe_sub_domains", "protected_safe_sub_domain_list"} {
		if !field(data, key).IsUnknown() {
			t.Errorf("%s is known: %v", key, field(data, key))
		}
	}
	if field(data, "original_nsrecords").IsUnknown() {
		t.Error("original_nsrecords is unknown")
	}
}
