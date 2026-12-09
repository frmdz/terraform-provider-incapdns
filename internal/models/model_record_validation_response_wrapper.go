package models

type RecordValidationResponseWrapper struct {
	Value   RecordValidationResponse `json:"value"`
	IsError bool                     `json:"isError"`
}
