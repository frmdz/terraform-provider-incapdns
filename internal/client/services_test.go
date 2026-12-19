package client

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"terraform-provider-incapdns/internal/models"
	"testing"
)

const zoneResponse = `{"value":{"dnsRecords":[{"id":7,"name":"www.example.com.","type":"A","classType":"IN","data":["192.0.2.1"]}]},"isError":false}`

func testClient(t *testing.T, handler http.HandlerFunc) *IncapdnsClient {
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)

	baseURL, err := url.Parse(server.URL + "/dns/")
	if err != nil {
		t.Fatal(err)
	}

	return NewIncapdnsClient(IncapdnsCredentials{APIID: "id", APIKey: "key"}, *baseURL)
}

func TestRecordCalls(t *testing.T) {
	record := []models.ManagedDomainRecordRequest{{Name: "www.example.com", Type_: "A", ClassType: "IN", Data: []string{"192.0.2.1"}}}
	body := `[{"id":0,"name":"www.example.com","type":"A","classType":"IN","data":["192.0.2.1"]}]`

	tests := []struct {
		method, query, body string
		call                func(*PrimaryDomainRecords) (models.ManagedDomainRecordResponse, error)
	}{
		{http.MethodGet, "", "", func(s *PrimaryDomainRecords) (models.ManagedDomainRecordResponse, error) {
			return s.GetRecords(t.Context(), 1)
		}},
		{http.MethodPost, "", body, func(s *PrimaryDomainRecords) (models.ManagedDomainRecordResponse, error) {
			return s.AddRecords(t.Context(), 1, record)
		}},
		{http.MethodPut, "", body, func(s *PrimaryDomainRecords) (models.ManagedDomainRecordResponse, error) {
			return s.EditRecords(t.Context(), 1, record)
		}},
		{http.MethodDelete, "record-ids=7&record-ids=8", "", func(s *PrimaryDomainRecords) (models.ManagedDomainRecordResponse, error) {
			return s.DeleteRecords(t.Context(), 1, []int64{7, 8})
		}},
	}

	for _, test := range tests {
		client := testClient(t, func(w http.ResponseWriter, r *http.Request) {
			sent, _ := io.ReadAll(r.Body)
			if r.Method != test.method || r.URL.Path != "/dns/domain/1/records" || r.URL.RawQuery != test.query {
				t.Errorf("got %s %s?%s", r.Method, r.URL.Path, r.URL.RawQuery)
			}
			if string(sent) != test.body {
				t.Errorf("%s body: %s", test.method, sent)
			}
			if r.Header.Get("x-API-Id") != "id" || r.Header.Get("x-API-Key") != "key" {
				t.Errorf("%s: missing credentials", test.method)
			}
			io.WriteString(w, zoneResponse)
		})

		zone, err := test.call(client.PrimaryDomainRecords)
		if err != nil || len(zone.DnsRecords) != 1 || zone.DnsRecords[0].Id != 7 {
			t.Errorf("%s: %+v, %v", test.method, zone, err)
		}
	}
}

func TestStatusError(t *testing.T) {
	client := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		io.WriteString(w, "Domain 1 does not exists")
	})

	_, err := client.PrimaryDomainRecords.GetRecords(t.Context(), 1)
	var apiError *APIError
	if !errors.As(err, &apiError) || apiError.StatusCode != http.StatusBadRequest {
		t.Fatalf("got %v", err)
	}
	if apiError.Method != http.MethodGet || !strings.HasSuffix(apiError.URL, "/dns/domain/1/records") {
		t.Errorf("got %v", apiError)
	}
}

// the message must show the request and the body of the error
func TestAPIErrorMessage(t *testing.T) {
	err := &APIError{
		StatusCode: http.StatusBadRequest,
		Method:     http.MethodGet,
		URL:        "https://api.imperva.com/dns/domain/1/records",
		Body:       `{"value":"Domain 1 does not exists"}`,
	}

	want := `GET https://api.imperva.com/dns/domain/1/records: status 400: {"value":"Domain 1 does not exists"}`
	if got := err.Error(); got != want {
		t.Errorf("got %q", got)
	}
}

func TestGetProtectedDomains(t *testing.T) {
	client := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		sent, _ := io.ReadAll(r.Body)
		if r.Method != http.MethodGet || r.URL.Path != "/dns/v3/domains/protected" || r.URL.RawQuery != "" || len(sent) != 0 {
			t.Errorf("got %s %s?%s %s", r.Method, r.URL.Path, r.URL.RawQuery, sent)
		}
		io.WriteString(w, `{"data":[{"id":7,"name":"example.com","adaptiveThresholdDto":{"sensitivityLevel":null}}]}`)
	})

	domains, err := client.ProtectedDomainV3.GetDomains(t.Context())
	if err != nil || len(domains) != 1 || domains[0].Id != 7 || domains[0].AdaptiveThreshold == nil {
		t.Fatalf("got %+v, %v", domains, err)
	}
}

func TestValidateRecords(t *testing.T) {
	client := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		sent, _ := io.ReadAll(r.Body)
		if r.Method != http.MethodPost || r.URL.Path != "/dns/domain/1/validate" || r.URL.RawQuery != "type=TXT" {
			t.Errorf("got %s %s?%s", r.Method, r.URL.Path, r.URL.RawQuery)
		}
		if len(sent) != 0 {
			t.Errorf("body: %s", sent)
		}
		io.WriteString(w, `{"value":{"hasFound":true,"message":"TXT record was found!","recordValidationMap":{"example.com":true}},"isError":false}`)
	})

	result, err := client.Domains.ValidateRecords(t.Context(), 1, "TXT")
	if err != nil || !result.HasFound || result.Message != "TXT record was found!" || !result.RecordValidationMap["example.com"] {
		t.Errorf("%+v, %v", result, err)
	}
}
