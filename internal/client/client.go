package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/url"
	"time"
)

type Config struct {
	BasePath   string
	Path       string
	HTTPMethod string
	ReqBody    any
	Query      url.Values
}

// APIError is a response with a status other than 200 or 201
type APIError struct {
	StatusCode int
	Body       string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("Status %d: %s", e.StatusCode, e.Body)
}

type IncapdnsCredentials struct {
	APIID  string
	APIKey string
}

// without a limit, a call that gets no answer would block terraform
const requestTimeout = 60 * time.Second

type IncapdnsClient struct {
	httpClient  *http.Client
	credentials *IncapdnsCredentials
	baseURL     url.URL
	headers     map[string]string

	PrimaryDomainRecords *PrimaryDomainRecords
	DomainsV3            *DomainsV3
	PrimaryDomainV3      *PrimaryDomainV3
	ProtectedDomainV3    *ProtectedDomainV3
	Domains              *Domains
}

// the idea of having somethign like
//
// credentials := client.IncapdnsCredentials{
// 		APIID:  apiId,
// 		APIKey: apiKey,
// 	}
//
// 	baseUrl, err := url.Parse("https://api.imperva.com/dns/")
//
// 	client := client.NewIncapdnsClient(credentials, *baseUrl)
//  client.SERVICE.APICALL(param...)
//
//  in particular I need to be able to map each API call from the docs to
//  a SERVICE, as while debugging the official incapsula provider it was hard
//  for me to find which API was being called
//

func NewIncapdnsClient(credentials IncapdnsCredentials, baseURL url.URL) *IncapdnsClient {

	client := &IncapdnsClient{
		httpClient:  &http.Client{Timeout: requestTimeout},
		credentials: &credentials,
		baseURL:     baseURL,
		headers: map[string]string{
			"accept":       "application/json",
			"content-type": "application/json",
			"x-API-Key":    credentials.APIKey,
			"x-API-Id":     credentials.APIID,
		},
	}

	client.DomainsV3 = &DomainsV3{
		Service: Service{
			Client:   client,
			BasePath: "v3/domains",
		},
	}

	client.PrimaryDomainRecords = &PrimaryDomainRecords{
		Service: Service{
			Client:   client,
			BasePath: "domain",
		},
	}

	client.PrimaryDomainV3 = &PrimaryDomainV3{
		Service: Service{
			Client:   client,
			BasePath: "v3/domains/primary",
		},
	}

	client.ProtectedDomainV3 = &ProtectedDomainV3{
		Service: Service{
			Client:   client,
			BasePath: "v3/domains/protected",
		},
	}

	client.Domains = &Domains{
		Service: Service{
			Client:   client,
			BasePath: "domain",
		},
	}

	return client
}

func (client *IncapdnsClient) DoRequest(ctx context.Context, config Config) ([]byte, error) {

	//turn the request body from bytes to json, no body if there is nothing to send
	var reqBody io.Reader
	if config.ReqBody != nil {
		encoded, err := json.Marshal(config.ReqBody)
		if err != nil {
			return []byte{}, err
		}
		reqBody = bytes.NewReader(encoded)
	}

	//prepare the url and query string
	url := client.baseURL.JoinPath(config.BasePath, config.Path)

	if len(config.Query) > 0 {
		url.RawQuery = config.Query.Encode()
	}

	//creates the request object
	req, err := http.NewRequestWithContext(ctx, config.HTTPMethod, url.String(), reqBody)
	if err != nil {
		return []byte{}, err
	}

	//adds headers to the request
	for key, value := range maps.All(client.headers) {
		req.Header.Add(key, value)
	}

	//does the request built previously
	response, err := client.httpClient.Do(req)
	if err != nil {
		return []byte{}, err
	}
	defer response.Body.Close()

	//reads body
	body, err := io.ReadAll(response.Body)
	if err != nil {
		return []byte{}, err
	}

	//checks status
	if response.StatusCode != http.StatusOK && response.StatusCode != http.StatusCreated {
		return []byte{}, &APIError{StatusCode: response.StatusCode, Body: string(body)}
	}

	return body, nil
}
