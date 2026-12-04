data "incapdns_managed_domain_records" "example" {
  domain_id = 1234567
}

# use these IDs to import records that exist
output "record_ids" {
  value = [for record in data.incapdns_managed_domain_records.example.dns_records : "${record.id} ${record.type} ${record.name}"]
}
