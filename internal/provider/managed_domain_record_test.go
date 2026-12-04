package provider

import (
	"context"
	"errors"
	"terraform-provider-incapdns/internal/client"
	"terraform-provider-incapdns/internal/models"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

func TestSchemas(t *testing.T) {
	ctx := context.Background()

	for _, newResource := range New()().Resources(ctx) {
		var resp resource.SchemaResponse
		newResource().Schema(ctx, resource.SchemaRequest{}, &resp)
		if diags := resp.Schema.ValidateImplementation(ctx); diags.HasError() {
			t.Error(diags)
		}
	}

	for _, newDataSource := range New()().DataSources(ctx) {
		var resp datasource.SchemaResponse
		newDataSource().Schema(ctx, datasource.SchemaRequest{}, &resp)
		if diags := resp.Schema.ValidateImplementation(ctx); diags.HasError() {
			t.Error(diags)
		}
	}
}

func TestIsMissing(t *testing.T) {
	tests := []struct {
		status int
		body   string
		want   bool
	}{
		{400, `{"value":"Domain 1 does not exists under account 2"}`, true},
		{400, `{"value":"Record id 1 does not exists under domain a"}`, true},
		{404, "not found", true},
		{400, `{"value":"Duplicated record"}`, false},
		{500, "does not exists", false},
	}

	for _, test := range tests {
		err := &client.APIError{StatusCode: test.status, Body: test.body}
		if got := isMissing(err); got != test.want {
			t.Errorf("%s: got %v", err, got)
		}
	}

	if isMissing(nil) || isMissing(errors.New("connection refused")) {
		t.Error("only an API answer can say that something is missing")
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
