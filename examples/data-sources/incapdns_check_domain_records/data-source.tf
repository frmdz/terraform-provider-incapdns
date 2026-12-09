data "incapdns_check_domain_records" "example" {
  domain_id = 1234567
  type      = "TXT"
}

# true if the DNS Protection service found the record
output "txt_record_found" {
  value = data.incapdns_check_domain_records.example.has_found
}
