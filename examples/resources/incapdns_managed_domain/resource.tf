resource "incapdns_managed_domain" "example" {
  name           = "example.com"
  ddos_threshold = 500

  # optional
  default_ttl = 3600
  min_ttl     = 3600
  owner_email = "admin@example.com"
}
