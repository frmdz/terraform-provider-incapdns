package client

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"terraform-provider-incapdns/internal/models"

	"github.com/hashicorp/terraform-plugin-log/tflog"
)

// embebed structs because there is no abstract classes
type Service struct {
	Client   *IncapdnsClient
	BasePath string
}

type DomainsV3 struct {
	Service
}

type PrimaryDomainV3 struct {
	Service
}
type PrimaryDomainRecords struct {
	Service
}

type ProtectedDomainV3 struct {
	Service
}

type Domains struct {
	Service
}

// a generic function to make request, needed bc I need a generic for the unmarshall type
func DoGeneric[T any](ctx context.Context, client *IncapdnsClient, config Config) (T, error) {

	var result T

	//this is the actual method that does the request
	responseBody, err := client.DoRequest(ctx, config)
	if err != nil {
		return result, err
	}

	if err := json.Unmarshal(responseBody, &result); err != nil {
		tflog.Error(ctx, "Cannot decode the API response", map[string]any{
			"error": err.Error(),
			"body":  string(responseBody),
		})
		return result, fmt.Errorf("cannot decode the API response: %w", err)
	}

	return result, nil
}

// https://docs-cybersec.thalesgroup.com/bundle/api-docs/page/dns-api-definition.htm?operationId=operations-Primary_%28managed%29_Domain_DNS_Records-deleteRecords
func (service *PrimaryDomainRecords) DeleteRecords(ctx context.Context, domainID int64, recordIDs []int64) (models.ManagedDomainRecordResponse, error) {

	querystr := url.Values{}
	for _, record := range recordIDs {
		querystr.Add("record-ids", fmt.Sprint(record))
	}

	resp, err := DoGeneric[models.ManagedDomainRecordResponseWrapper](ctx, service.Client, Config{
		BasePath:   service.BasePath,
		Path:       fmt.Sprintf("%d/records", domainID),
		HTTPMethod: http.MethodDelete,
		Query:      querystr,
	})

	if err != nil {
		return models.ManagedDomainRecordResponse{}, err
	}

	return resp.Value, nil

}

// https://docs-cybersec.thalesgroup.com/bundle/api-docs/page/dns-api-definition.htm?operationId=operations-Primary_%28managed%29_Domain_DNS_Records-editRecords
func (service *PrimaryDomainRecords) EditRecords(ctx context.Context, domainID int64, records []models.ManagedDomainRecordRequest) (models.ManagedDomainRecordResponse, error) {

	resp, err := DoGeneric[models.ManagedDomainRecordResponseWrapper](ctx, service.Client, Config{
		BasePath:   service.BasePath,
		Path:       fmt.Sprintf("%d/records", domainID),
		HTTPMethod: http.MethodPut,
		ReqBody:    records,
	})

	if err != nil {
		return models.ManagedDomainRecordResponse{}, err
	}

	return resp.Value, nil
}

// https://docs-cybersec.thalesgroup.com/bundle/api-docs/page/dns-api-definition.htm?operationId=operations-Primary_%28managed%29_Domain_DNS_Records-addRecords
func (service *PrimaryDomainRecords) AddRecords(ctx context.Context, domainID int64, records []models.ManagedDomainRecordRequest) (models.ManagedDomainRecordResponse, error) {

	resp, err := DoGeneric[models.ManagedDomainRecordResponseWrapper](ctx, service.Client, Config{
		BasePath:   service.BasePath,
		Path:       fmt.Sprintf("%d/records", domainID),
		HTTPMethod: http.MethodPost,
		ReqBody:    records,
	})

	if err != nil {
		return models.ManagedDomainRecordResponse{}, err
	}

	return resp.Value, nil
}

// https://docs-cybersec.thalesgroup.com/bundle/api-docs/page/dns-api-definition.htm?operationId=operations-Primary_%28managed%29_Domain_DNS_Records-getRecords
func (service *PrimaryDomainRecords) GetRecords(ctx context.Context, domainID int64) (models.ManagedDomainRecordResponse, error) {

	resp, err := DoGeneric[models.ManagedDomainRecordResponseWrapper](ctx, service.Client, Config{
		BasePath:   service.BasePath,
		Path:       fmt.Sprintf("%d/records", domainID),
		HTTPMethod: http.MethodGet,
	})

	if err != nil {
		return models.ManagedDomainRecordResponse{}, err
	}

	return resp.Value, nil
}

// https://docs-cybersec.thalesgroup.com/bundle/api-docs/page/dns-api-definition.htm?operationId=operations-Domains_V3-getAllAccountDomains
func (service *DomainsV3) GetDomains(ctx context.Context) ([]models.DomainResponseV3, error) {

	resp, err := DoGeneric[models.AccountDomainsSuccessResponse](ctx, service.Client, Config{
		BasePath:   service.BasePath,
		HTTPMethod: http.MethodGet,
	})

	if err != nil {
		return []models.DomainResponseV3{}, err
	}

	return resp.Data, nil
}

// https://docs-cybersec.thalesgroup.com/bundle/api-docs/page/dns-api-definition.htm?operationId=operations-Primary_%28managed%29_Domain_V3-addPrimaryDomain
func (service *PrimaryDomainV3) AddDomain(ctx context.Context, domain models.PrimaryDomainRequest) ([]models.PrimaryDomainResponse, error) {

	resp, err := DoGeneric[models.PrimaryDomainSuccessResponse](ctx, service.Client, Config{
		BasePath:   service.BasePath,
		HTTPMethod: http.MethodPost,
		ReqBody:    domain,
	})

	if err != nil {
		return []models.PrimaryDomainResponse{}, err
	}

	return resp.Data, nil
}

// https://docs-cybersec.thalesgroup.com/bundle/api-docs/page/dns-api-definition.htm?operationId=operations-Primary_%28managed%29_Domain_V3-deletePrimaryDomain
func (service *PrimaryDomainV3) DeleteDomain(ctx context.Context, domainID int64) ([]models.PrimaryDomainResponse, error) {

	resp, err := DoGeneric[models.PrimaryDomainSuccessResponse](ctx, service.Client, Config{
		BasePath:   service.BasePath,
		Path:       fmt.Sprintf("%d", domainID),
		HTTPMethod: http.MethodDelete,
	})

	if err != nil {
		return []models.PrimaryDomainResponse{}, err
	}

	return resp.Data, nil
}

// https://docs-cybersec.thalesgroup.com/bundle/api-docs/page/dns-api-definition.htm?operationId=operations-Primary_%28managed%29_Domain_V3-getAllPrimaryDomains
func (service *PrimaryDomainV3) GetDomains(ctx context.Context) ([]models.PrimaryDomainResponse, error) {

	resp, err := DoGeneric[models.PrimaryDomainSuccessResponse](ctx, service.Client, Config{
		BasePath:   service.BasePath,
		HTTPMethod: http.MethodGet,
	})

	if err != nil {
		return []models.PrimaryDomainResponse{}, err
	}

	return resp.Data, nil
}

// https://docs-cybersec.thalesgroup.com/bundle/api-docs/page/dns-api-definition.htm?operationId=operations-Primary_%28managed%29_Domain_V3-getPrimaryDomainclea
func (service *PrimaryDomainV3) GetDomain(ctx context.Context, domainID int64) ([]models.PrimaryDomainResponse, error) {

	resp, err := DoGeneric[models.PrimaryDomainSuccessResponse](ctx, service.Client, Config{
		BasePath:   service.BasePath,
		Path:       fmt.Sprintf("%d", domainID),
		HTTPMethod: http.MethodGet,
	})

	if err != nil {
		return []models.PrimaryDomainResponse{}, err
	}

	return resp.Data, nil
}

// https://docs-cybersec.thalesgroup.com/bundle/api-docs/page/dns-api-definition.htm?operationId=operations-Primary_%28managed%29_Domain_V3-fullEditPrimaryDomain
func (service *PrimaryDomainV3) UpdateDomain(ctx context.Context, domainID int64, domain models.PrimaryDomainRequest) ([]models.PrimaryDomainResponse, error) {

	resp, err := DoGeneric[models.PrimaryDomainSuccessResponse](ctx, service.Client, Config{
		BasePath:   service.BasePath,
		Path:       fmt.Sprintf("%d", domainID),
		HTTPMethod: http.MethodPut,
		ReqBody:    domain,
	})

	if err != nil {
		return []models.PrimaryDomainResponse{}, err
	}

	return resp.Data, nil
}

// https://docs-cybersec.thalesgroup.com/bundle/api-docs/page/dns-api-definition.htm?operationId=operations-Protected_Domain_V3-getAllProtectedDomains
func (service *ProtectedDomainV3) GetDomains(ctx context.Context) ([]models.ProtectedDomainResponse, error) {

	resp, err := DoGeneric[models.ProtectedDomainSuccessResponse](ctx, service.Client, Config{
		BasePath:   service.BasePath,
		HTTPMethod: http.MethodGet,
	})

	if err != nil {
		return []models.ProtectedDomainResponse{}, err
	}

	return resp.Data, nil
}

// https://docs-cybersec.thalesgroup.com/bundle/api-docs/page/dns-api-definition.htm?operationId=operations-Domains-validateDomainRecords
func (service *Domains) ValidateRecords(ctx context.Context, domainID int64, recordType string) (models.RecordValidationResponse, error) {

	// the API specification shows no wrapper, but the API sends one
	resp, err := DoGeneric[models.RecordValidationResponseWrapper](ctx, service.Client, Config{
		BasePath:   service.BasePath,
		Path:       fmt.Sprintf("%d/validate", domainID),
		HTTPMethod: http.MethodPost,
		Query:      url.Values{"type": {recordType}},
	})

	if err != nil {
		return models.RecordValidationResponse{}, err
	}

	return resp.Value, nil
}

// https://docs-cybersec.thalesgroup.com/bundle/api-docs/page/dns-api-definition.htm?operationId=operations-Protected_Domain_V3-addProtectedDomain
func (service *ProtectedDomainV3) AddDomain(ctx context.Context, domain models.ProtectedDomainRequest) ([]models.ProtectedDomainResponse, error) {

	resp, err := DoGeneric[models.ProtectedDomainSuccessResponse](ctx, service.Client, Config{
		BasePath:   service.BasePath,
		HTTPMethod: http.MethodPost,
		ReqBody:    domain,
	})

	if err != nil {
		return []models.ProtectedDomainResponse{}, err
	}

	return resp.Data, nil
}

// https://docs-cybersec.thalesgroup.com/bundle/api-docs/page/dns-api-definition.htm?operationId=operations-Protected_Domain_V3-getProtectedDomain
func (service *ProtectedDomainV3) GetDomain(ctx context.Context, domainID int64) ([]models.ProtectedDomainResponse, error) {

	resp, err := DoGeneric[models.ProtectedDomainSuccessResponse](ctx, service.Client, Config{
		BasePath:   service.BasePath,
		Path:       fmt.Sprintf("%d", domainID),
		HTTPMethod: http.MethodGet,
	})

	if err != nil {
		return []models.ProtectedDomainResponse{}, err
	}

	return resp.Data, nil
}

// https://docs-cybersec.thalesgroup.com/bundle/api-docs/page/dns-api-definition.htm?operationId=operations-Protected_Domain_V3-fullEditProtectedDomain
func (service *ProtectedDomainV3) UpdateDomain(ctx context.Context, domainID int64, domain models.ProtectedDomainRequest) ([]models.ProtectedDomainResponse, error) {

	resp, err := DoGeneric[models.ProtectedDomainSuccessResponse](ctx, service.Client, Config{
		BasePath:   service.BasePath,
		Path:       fmt.Sprintf("%d", domainID),
		HTTPMethod: http.MethodPut,
		ReqBody:    domain,
	})

	if err != nil {
		return []models.ProtectedDomainResponse{}, err
	}

	return resp.Data, nil
}

// https://docs-cybersec.thalesgroup.com/bundle/api-docs/page/dns-api-definition.htm?operationId=operations-Protected_Domain_V3-deleteProtectedDomain
func (service *ProtectedDomainV3) DeleteDomain(ctx context.Context, domainID int64) ([]models.ProtectedDomainResponse, error) {

	resp, err := DoGeneric[models.ProtectedDomainSuccessResponse](ctx, service.Client, Config{
		BasePath:   service.BasePath,
		Path:       fmt.Sprintf("%d", domainID),
		HTTPMethod: http.MethodDelete,
	})

	if err != nil {
		return []models.ProtectedDomainResponse{}, err
	}

	return resp.Data, nil
}
