package provider

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"terraform-provider-incapdns/internal/client"
	"terraform-provider-incapdns/internal/models"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func TestSchemas(t *testing.T) {
	ctx := context.Background()

	for _, newResource := range New("test")().Resources(ctx) {
		var resp resource.SchemaResponse
		newResource().Schema(ctx, resource.SchemaRequest{}, &resp)
		if diags := resp.Schema.ValidateImplementation(ctx); diags.HasError() {
			t.Error(diags)
		}
	}

	for _, newDataSource := range New("test")().DataSources(ctx) {
		var resp datasource.SchemaResponse
		newDataSource().Schema(ctx, datasource.SchemaRequest{}, &resp)
		if diags := resp.Schema.ValidateImplementation(ctx); diags.HasError() {
			t.Error(diags)
		}
	}
}

func TestIsMissing(t *testing.T) {
	for _, test := range []struct {
		status int
		body   string
		want   bool
	}{
		{400, `{"value":"Domain 1 does not exists under account 2"}`, true},
		{400, `{"value":"Record id 1 does not exists under domain a"}`, true},
		{404, "not found", true},
		{400, `{"value":"Duplicated record"}`, false},
		{500, "does not exists", false},
	} {
		err := &client.APIError{StatusCode: test.status, Body: test.body}
		if got := isMissing(err); got != test.want {
			t.Errorf("%v: got %v", err, got)
		}
	}

	if isMissing(nil) {
		t.Error("nil is not missing")
	}
}

// the API returns a final dot, and omits the TTL and the comment that are not set
func TestRecordConversion(t *testing.T) {
	ctx := context.Background()
	var data managedDomainRecordModel

	diags := saveRecord(ctx, &data, models.ManagedDomainRecordRequest{
		Id: 7, Name: "example.com.", Type_: "MX", ClassType: "IN", Data: []string{"10", "mail.example.com"},
	})
	if diags.HasError() {
		t.Fatal(diags)
	}
	if data.Name.ValueString() != "example.com" || !data.TTL.IsNull() || !data.Comment.IsNull() {
		t.Errorf("got %+v", data)
	}

	record, diags := toRecordRequest(ctx, data)
	if diags.HasError() || record.Id != 7 || record.Name != "example.com" || len(record.Data) != 2 || record.Ttl != 0 {
		t.Errorf("got %+v, %v", record, diags)
	}
}

func TestFindRecord(t *testing.T) {
	zone := models.ManagedDomainRecordResponse{
		DnsRecords:            []models.ManagedDomainRecordRequest{{Id: 1}},
		UnsupportedDnsRecords: []models.ManagedDomainRecordRequest{{Id: 2}},
	}

	for id, want := range map[int64]bool{1: true, 2: true, 3: false} {
		if _, found := findRecord(zone, hasID(id)); found != want {
			t.Errorf("id %d: got %v", id, found)
		}
	}
}

// an identical record exists, and the API adds a final dot to the new data
func TestCreateFindsNewRecord(t *testing.T) {
	ctx := context.Background()
	old := models.ManagedDomainRecordRequest{Id: 5, Name: "www.example.com.", Type_: "CNAME", ClassType: "IN", Data: []string{"example.net"}}
	added := models.ManagedDomainRecordRequest{Id: 6, Name: "www.example.com.", Type_: "CNAME", ClassType: "IN", Data: []string{"example.net."}}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		records := []models.ManagedDomainRecordRequest{old}
		if r.Method == http.MethodPost {
			records = append(records, added)
		}
		json.NewEncoder(w).Encode(models.ManagedDomainRecordResponseWrapper{Value: models.ManagedDomainRecordResponse{DnsRecords: records}})
	}))
	defer server.Close()

	baseURL, _ := url.Parse(server.URL + "/dns/")
	res := &managedDomainRecordResource{client: client.NewIncapdnsClient(client.IncapdnsCredentials{}, *baseURL)}

	var schema resource.SchemaResponse
	res.Schema(ctx, resource.SchemaRequest{}, &schema)
	objectType := schema.Schema.Type().TerraformType(ctx)

	text := func(s string) tftypes.Value { return tftypes.NewValue(tftypes.String, s) }
	plan := tfsdk.Plan{Schema: schema.Schema, Raw: tftypes.NewValue(objectType, map[string]tftypes.Value{
		"domain_id":  tftypes.NewValue(tftypes.Number, 1),
		"id":         tftypes.NewValue(tftypes.Number, tftypes.UnknownValue),
		"name":       text("www.example.com"),
		"type":       text("CNAME"),
		"class_type": text("IN"),
		"data":       tftypes.NewValue(tftypes.List{ElementType: tftypes.String}, []tftypes.Value{text("example.net")}),
		"ttl":        tftypes.NewValue(tftypes.Number, nil),
		"comment":    tftypes.NewValue(tftypes.String, nil),
	})}

	resp := resource.CreateResponse{State: tfsdk.State{Schema: schema.Schema, Raw: tftypes.NewValue(objectType, nil)}}
	res.Create(ctx, resource.CreateRequest{Plan: plan}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatal(resp.Diagnostics)
	}

	var id int64
	resp.State.GetAttribute(ctx, path.Root("id"), &id)
	if id != added.Id {
		t.Errorf("got record %d, want %d", id, added.Id)
	}
}

func TestDomainNameValidation(t *testing.T) {
	ctx := context.Background()
	res := &managedDomainsResource{}

	var schema resource.SchemaResponse
	res.Schema(ctx, resource.SchemaRequest{}, &schema)
	objectType := schema.Schema.Type().TerraformType(ctx).(tftypes.Object)

	for name, valid := range map[string]bool{"example.com": true, "example.com.": false, "Example.com": false} {
		values := map[string]tftypes.Value{}
		for key, attributeType := range objectType.AttributeTypes {
			values[key] = tftypes.NewValue(attributeType, nil)
		}
		values["name"] = tftypes.NewValue(tftypes.String, name)

		var resp resource.ValidateConfigResponse
		res.ValidateConfig(ctx, resource.ValidateConfigRequest{
			Config: tfsdk.Config{Schema: schema.Schema, Raw: tftypes.NewValue(objectType, values)},
		}, &resp)
		if resp.Diagnostics.HasError() == valid {
			t.Errorf("%s: %v", name, resp.Diagnostics)
		}
	}
}
