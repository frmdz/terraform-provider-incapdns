data "incapdns_protected_domains" "all" {}

# the ID of each domain, by name
output "domain_ids" {
  value = { for domain in data.incapdns_protected_domains.all.data : domain.name => domain.id }
}
