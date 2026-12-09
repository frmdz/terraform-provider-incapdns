package provider

import (
	"slices"
	"strings"
	"terraform-provider-incapdns/internal/models"
)

// the API returns the items in a different order from one call to the next. Sort
// them, so that "data" does not change without a real change
func sortProtectedDomain(domain *models.ProtectedDomainResponse) {
	slices.Sort(domain.SafeSubDomains)
	slices.Sort(domain.OriginalNSRecords)
	if domain.ConfigurationStatusDetails != nil {
		slices.Sort(domain.ConfigurationStatusDetails.ImpervaNsRecords)
	}
	slices.SortFunc(domain.BlockRecordTypes, func(a, b models.BlockRecordType) int {
		return strings.Compare(a.Type_, b.Type_)
	})
	for i, record := range domain.ProtectedSafeSubDomainList {
		domain.ProtectedSafeSubDomainList[i].RecordTypes = sortTypes(record.RecordTypes)
	}
	slices.SortFunc(domain.ProtectedSafeSubDomainList, func(a, b models.ProtectedSafeRecord) int {
		return strings.Compare(a.RecordName, b.RecordName)
	})
}

// "TXT,A" and "A,TXT" are the same types
func sortTypes(recordTypes string) string {
	parts := strings.Split(recordTypes, ",")
	slices.Sort(parts)
	return strings.Join(parts, ",")
}
