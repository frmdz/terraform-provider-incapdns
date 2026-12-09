package client

import (
	"io"
	"net/http"
	"terraform-provider-incapdns/internal/models"
	"testing"
)

const protectedResponse = `{"data":[{"id":7,"name":"example.com","ddosThreshold":500,"adaptiveThresholdDto":{"sensitivityLevel":null,"isSendNotificationEnabled":null,"notificationPercent":null}}]}`

func TestProtectedDomainCalls(t *testing.T) {
	zero := int32(0)
	// false and 0 must reach the API, and so must an empty list of block types
	domain := models.ProtectedDomainRequest{
		Name: "example.com", DdosThreshold: 500, OutgoingRequestRateLow: &zero,
		BlockRecordTypes: []models.BlockRecordType{{Type_: "ANY", Enabled: false}},
	}
	body := `{"name":"example.com","ddosThreshold":500,"outgoingRequestRateLow":0,"blockRecordTypes":[{"type":"ANY","enabled":false}]}`
	empty := models.ProtectedDomainRequest{Name: "example.com", BlockRecordTypes: []models.BlockRecordType{}}
	minimal := models.ProtectedDomainRequest{Name: "example.com"}

	tests := []struct {
		method, path, body string
		call               func(*ProtectedDomainV3) ([]models.ProtectedDomainResponse, error)
	}{
		{http.MethodPost, "/dns/v3/domains/protected", body, func(s *ProtectedDomainV3) ([]models.ProtectedDomainResponse, error) {
			return s.AddDomain(t.Context(), domain)
		}},
		{http.MethodPost, "/dns/v3/domains/protected", `{"name":"example.com","ddosThreshold":0}`, func(s *ProtectedDomainV3) ([]models.ProtectedDomainResponse, error) {
			return s.AddDomain(t.Context(), minimal)
		}},
		{http.MethodGet, "/dns/v3/domains/protected/7", "", func(s *ProtectedDomainV3) ([]models.ProtectedDomainResponse, error) {
			return s.GetDomain(t.Context(), 7)
		}},
		{http.MethodPut, "/dns/v3/domains/protected/7", `{"name":"example.com","ddosThreshold":0,"blockRecordTypes":[]}`, func(s *ProtectedDomainV3) ([]models.ProtectedDomainResponse, error) {
			return s.UpdateDomain(t.Context(), 7, empty)
		}},
		{http.MethodDelete, "/dns/v3/domains/protected/7", "", func(s *ProtectedDomainV3) ([]models.ProtectedDomainResponse, error) {
			return s.DeleteDomain(t.Context(), 7)
		}},
	}

	for _, test := range tests {
		client := testClient(t, func(w http.ResponseWriter, r *http.Request) {
			sent, _ := io.ReadAll(r.Body)
			if r.Method != test.method || r.URL.Path != test.path || r.URL.RawQuery != "" {
				t.Errorf("got %s %s?%s", r.Method, r.URL.Path, r.URL.RawQuery)
			}
			if string(sent) != test.body {
				t.Errorf("%s body: %s", test.method, sent)
			}
			io.WriteString(w, protectedResponse)
		})

		domains, err := test.call(client.ProtectedDomainV3)
		if err != nil || len(domains) != 1 || domains[0].Id != 7 || domains[0].AdaptiveThreshold == nil {
			t.Errorf("%s: %+v, %v", test.method, domains, err)
		}
	}
}
