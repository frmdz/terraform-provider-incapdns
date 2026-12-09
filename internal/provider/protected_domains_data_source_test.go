package provider

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"terraform-provider-incapdns/internal/client"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
)

func TestProtectedDomainsConversion(t *testing.T) {
	ctx := context.Background()

	for _, test := range []struct {
		name, body string
		domains    int
	}{
		{"no domains", `{"data":[]}`, 0},
		{"all values", `{"data":[{"id":7,"name":"example.com","ddosThreshold":40,"outgoingRequestRateLow":0,"outgoingRequestRateHigh":750,
			"safeSubDomains":["@","www"],"protectedSafeSubDomainList":[{"recordName":"www","recordTypes":"A,AAAA"}],
			"originalNSRecords":["ns1.example.net."],"blockRecordTypes":[{"type":"ANY","enabled":false}],"type":"Protected",
			"configurationStatusDetails":{"configurationStatus":"DONE","statusCheckedAt":null,"impervaNsRecords":["ns.example.net."]},
			"adaptiveThresholdDto":{"sensitivityLevel":null,"isSendNotificationEnabled":null,"notificationPercent":null}}]}`, 1},
		{"empty lists", `{"data":[{"id":7,"safeSubDomains":[],"protectedSafeSubDomainList":[],"originalNSRecords":[],"blockRecordTypes":[],
			"configurationStatusDetails":{"impervaNsRecords":[]}}]}`, 1},
		{"unsorted lists", `{"data":[{"id":7,"safeSubDomains":["www","@"],"originalNSRecords":["b.","a."],
			"protectedSafeSubDomainList":[{"recordName":"www","recordTypes":"TXT,A"},{"recordName":"api","recordTypes":"A"}],
			"blockRecordTypes":[{"type":"TXT","enabled":true},{"type":"ANY","enabled":true}]}]}`, 1},
		{"absent lists and objects", `{"data":[{"id":7,"configurationStatusDetails":null,"adaptiveThresholdDto":null}]}`, 1},
	} {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			io.WriteString(w, test.body)
		}))
		defer server.Close()

		baseURL, err := url.Parse(server.URL + "/dns/")
		if err != nil {
			t.Fatal(err)
		}

		d := &protectedDomainsDataSource{client: client.NewIncapdnsClient(client.IncapdnsCredentials{}, *baseURL)}
		var schema datasource.SchemaResponse
		d.Schema(ctx, datasource.SchemaRequest{}, &schema)

		resp := datasource.ReadResponse{State: tfsdk.State{Schema: schema.Schema}}
		d.Read(ctx, datasource.ReadRequest{}, &resp)
		if resp.Diagnostics.HasError() {
			t.Errorf("%s: %v", test.name, resp.Diagnostics)
			continue
		}

		var state protectedDomainsState
		if diags := resp.State.Get(ctx, &state); diags.HasError() || len(state.Data) != test.domains {
			t.Errorf("%s: %+v, %v", test.name, state.Data, diags)
			continue
		}

		if test.name == "unsorted lists" {
			domain := state.Data[0]
			if domain.SafeSubDomains[0] != "@" || domain.OriginalNSRecords[0] != "a." || domain.BlockRecordTypes[0].Type_ != "ANY" ||
				domain.ProtectedSafeSubDomainList[0].RecordName != "api" || domain.ProtectedSafeSubDomainList[1].RecordTypes != "A,TXT" {
				t.Errorf("%s: %+v", test.name, domain)
			}
		}

		if test.name == "all values" {
			domain := state.Data[0]
			if domain.OutgoingRequestRateHigh != 750 || len(domain.SafeSubDomains) != 2 ||
				domain.ProtectedSafeSubDomainList[0].RecordTypes != "A,AAAA" || domain.BlockRecordTypes[0].Type_ != "ANY" ||
				domain.ConfigurationStatusDetails.ConfigurationStatus != "DONE" || domain.AdaptiveThreshold == nil {
				t.Errorf("%s: %+v", test.name, domain)
			}
		}
	}
}
