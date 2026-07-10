
data "incapdns_managed_domains" "domains" {}

output "test" {
  value = data.incapdns_managed_domains.domains
}
