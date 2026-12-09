package provider

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"terraform-provider-incapdns/internal/client"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func TestCheckDomainRecordsRead(t *testing.T) {
	ctx := context.Background()

	for _, test := range []struct {
		name   string
		status int
		body   string
		found  bool
		items  int
	}{
		{"found", 200, `{"value":{"hasFound":true,"message":"ok","recordValidationMap":{"a.example.com":true,"b.example.com":false}},"isError":false}`, true, 2},
		// absent values become false and an empty map
		{"empty", 200, `{"value":{"recordValidationMap":null},"isError":false}`, false, 0},
		{"no records", 400, "Domain: 1 in account: 2 does not contain relevant records", false, 0},
	} {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(test.status)
			io.WriteString(w, test.body)
		}))
		defer server.Close()

		baseURL, _ := url.Parse(server.URL + "/dns/")
		source := &checkDomainRecordsDataSource{client: client.NewIncapdnsClient(client.IncapdnsCredentials{}, *baseURL)}

		var s datasource.SchemaResponse
		source.Schema(ctx, datasource.SchemaRequest{}, &s)
		objectType := s.Schema.Type().TerraformType(ctx).(tftypes.Object)

		values := map[string]tftypes.Value{}
		for key, attributeType := range objectType.AttributeTypes {
			values[key] = tftypes.NewValue(attributeType, nil)
		}
		values["domain_id"] = tftypes.NewValue(tftypes.Number, 1)
		values["type"] = tftypes.NewValue(tftypes.String, "NS")

		resp := datasource.ReadResponse{State: tfsdk.State{Schema: s.Schema, Raw: tftypes.NewValue(objectType, nil)}}
		source.Read(ctx, datasource.ReadRequest{
			Config: tfsdk.Config{Schema: s.Schema, Raw: tftypes.NewValue(objectType, values)},
		}, &resp)

		if test.status != http.StatusOK {
			if !resp.Diagnostics.HasError() || !strings.Contains(resp.Diagnostics[0].Detail(), test.body) {
				t.Errorf("%s: %v", test.name, resp.Diagnostics)
			}
			continue
		}
		if resp.Diagnostics.HasError() {
			t.Fatal(resp.Diagnostics)
		}

		var state checkDomainRecordsState
		if diags := resp.State.Get(ctx, &state); diags.HasError() {
			t.Fatal(diags)
		}
		if state.DomainID.ValueInt64() != 1 || state.Type.ValueString() != "NS" || state.HasFound != test.found ||
			state.RecordValidationMap == nil || len(state.RecordValidationMap) != test.items {
			t.Errorf("%s: %+v", test.name, state)
		}
	}
}

func TestCheckDomainRecordsType(t *testing.T) {
	ctx := context.Background()

	var s datasource.SchemaResponse
	NewCheckDomainRecordsDataSource().Schema(ctx, datasource.SchemaRequest{}, &s)
	validators := s.Schema.Attributes["type"].(schema.StringAttribute).Validators

	for value, valid := range map[string]bool{"TXT": true, "DNSSEC": true, "NS": true, "txt": false, "A": false, "": false} {
		var resp validator.StringResponse
		for _, v := range validators {
			v.ValidateString(ctx, validator.StringRequest{ConfigValue: types.StringValue(value)}, &resp)
		}
		if resp.Diagnostics.HasError() == valid {
			t.Errorf("%q: %v", value, resp.Diagnostics)
		}
	}
}
