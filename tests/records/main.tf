# This configuration is for manual tests of the provider.
# It is not a recommended DNS configuration.
#
# Warning: an apply creates real DNS records. Use a test domain.
# All names start with "tf-example", and all values are for documentation only.

# Two IP addresses for one name need two records.
resource "incapdns_managed_domain_record" "a" {
  for_each = toset(["192.0.2.1", "192.0.2.2"])

  domain_id = var.domain_id
  name      = "tf-example.${var.domain_name}"
  type      = "A"
  data      = [each.value]
  ttl       = 3600
  comment   = "Terraform example"
}

resource "incapdns_managed_domain_record" "aaaa" {
  domain_id = var.domain_id
  name      = "tf-example.${var.domain_name}"
  type      = "AAAA"
  data      = ["2001:db8::1"]
}

resource "incapdns_managed_domain_record" "cname" {
  domain_id = var.domain_id
  name      = "tf-example-alias.${var.domain_name}"
  type      = "CNAME"
  data      = ["example.net"]
}

resource "incapdns_managed_domain_record" "txt" {
  domain_id = var.domain_id
  name      = "tf-example.${var.domain_name}"
  type      = "TXT"
  data      = ["v=spf1 -all"]
}

# priority, mail server
resource "incapdns_managed_domain_record" "mx" {
  domain_id = var.domain_id
  name      = "tf-example.${var.domain_name}"
  type      = "MX"
  data      = ["10", "mail.example.net"]
}

# priority, weight, port, target
resource "incapdns_managed_domain_record" "srv" {
  domain_id = var.domain_id
  name      = "_sip._tcp.tf-example.${var.domain_name}"
  type      = "SRV"
  data      = ["10", "5", "5060", "sip.example.net."]
}
