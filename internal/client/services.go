package client

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"terraform-provider-incapdns/internal/models"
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

// a generic function to make request, needed bc I need a generic for the unmarshall type
func DoGeneric[T any](client *IncapdnsClient, config Config) (T, error) {

	var result T

	//this is the actual method that does the request
	responseBody, err := client.DoRequest(config)
	if err != nil {
		return result, err
	}

	if err := json.Unmarshal(responseBody, &result); err != nil {
		return result, err
	}

	return result, nil
}

// https://docs-cybersec.thalesgroup.com/bundle/api-docs/page/dns-api-definition.htm?operationId=operations-Primary_%28managed%29_Domain_DNS_Records-deleteRecords
func (service *PrimaryDomainRecords) DeleteRecords(domainID int64, recordIDs []int64) (models.ManagedDomainRecordResponse, error) {

	querystr := url.Values{}
	for _, record := range recordIDs {
		querystr.Add("record-ids", fmt.Sprint(record))
	}

	resp, err := DoGeneric[models.ManagedDomainRecordResponseWrapper](service.Client, Config{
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
func (service *PrimaryDomainRecords) EditRecords(domainID int64, records []models.ManagedDomainRecordRequest) (models.ManagedDomainRecordResponse, error) {

	resp, err := DoGeneric[models.ManagedDomainRecordResponseWrapper](service.Client, Config{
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
func (service *PrimaryDomainRecords) AddRecords(domainID int64, records []models.ManagedDomainRecordRequest) (models.ManagedDomainRecordResponse, error) {

	resp, err := DoGeneric[models.ManagedDomainRecordResponseWrapper](service.Client, Config{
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
func (service *PrimaryDomainRecords) GetRecords(domainID int64) (models.ManagedDomainRecordResponse, error) {

	resp, err := DoGeneric[models.ManagedDomainRecordResponseWrapper](service.Client, Config{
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
func (service *DomainsV3) GetDomains() ([]models.DomainResponseV3, error) {

	resp, err := DoGeneric[models.AccountDomainsSuccessResponse](service.Client, Config{
		BasePath:   service.BasePath,
		HTTPMethod: http.MethodGet,
	})

	if err != nil {
		return []models.DomainResponseV3{}, err
	}

	return resp.Data, nil
}

// https://docs-cybersec.thalesgroup.com/bundle/api-docs/page/dns-api-definition.htm?operationId=operations-Primary_%28managed%29_Domain_V3-addPrimaryDomain
func (service *PrimaryDomainV3) AddDomain(domain models.PrimaryDomainRequest) ([]models.PrimaryDomainResponse, error) {

	resp, err := DoGeneric[models.PrimaryDomainSuccessResponse](service.Client, Config{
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
func (service *PrimaryDomainV3) DeleteDomain(domainID int64) ([]models.PrimaryDomainResponse, error) {

	resp, err := DoGeneric[models.PrimaryDomainSuccessResponse](service.Client, Config{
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
func (service *PrimaryDomainV3) GetDomains() ([]models.PrimaryDomainResponse, error) {

	resp, err := DoGeneric[models.PrimaryDomainSuccessResponse](service.Client, Config{
		BasePath:   service.BasePath,
		HTTPMethod: http.MethodGet,
	})

	if err != nil {
		return []models.PrimaryDomainResponse{}, err
	}

	return resp.Data, nil
}

// https://docs-cybersec.thalesgroup.com/bundle/api-docs/page/dns-api-definition.htm?operationId=operations-Primary_%28managed%29_Domain_V3-getPrimaryDomainclea
func (service *PrimaryDomainV3) GetDomain(domainID int64) ([]models.PrimaryDomainResponse, error) {

	resp, err := DoGeneric[models.PrimaryDomainSuccessResponse](service.Client, Config{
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
func (service *PrimaryDomainV3) UpdateDomain(domainID int64, domain models.PrimaryDomainRequest) ([]models.PrimaryDomainResponse, error) {

	resp, err := DoGeneric[models.PrimaryDomainSuccessResponse](service.Client, Config{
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
