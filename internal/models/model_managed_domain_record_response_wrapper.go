package models

type ManagedDomainRecordResponseWrapper struct {
	Value   ManagedDomainRecordResponse `json:"value"`
	IsError bool                        `json:"isError"`
}
