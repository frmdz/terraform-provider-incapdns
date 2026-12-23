resource "incapdns_protected_domain" "example" {
  name           = "example.com"
  ddos_threshold = 500

  # optional
  original_nsrecords         = ["ns1.example.net.", "ns2.example.net."]
  outgoing_request_rate_low  = 0
  outgoing_request_rate_high = 750

  # or safe_sub_domains = ["@", "www"], which allows all types for each name.
  # Other safe records show as "name (types)" and the next apply removes them
  protected_safe_sub_domain_list = [
    { record_name = "@", record_types = "A,AAAA" },
    { record_name = "www", record_types = "ALL_TYPES" },
  ]

  block_record_types = [
    { type = "ANY", enabled = true },
  ]
}

# "data" is a list with the domain as the API returns it
output "imperva_ns_records" {
  value = incapdns_protected_domain.example.data[0].configuration_status_details.imperva_ns_records
}
