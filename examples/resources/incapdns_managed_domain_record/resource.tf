resource "incapdns_managed_domain_record" "www" {
  domain_id = incapdns_managed_domain.example.domainid
  name      = "www.example.com"
  type      = "A"
  data      = ["192.0.2.1"]

  # optional
  ttl     = 3600
  comment = "web server"
}

# For MX, write the priority and the server as two items.
resource "incapdns_managed_domain_record" "mail" {
  domain_id = incapdns_managed_domain.example.domainid
  name      = "example.com"
  type      = "MX"
  data      = ["10", "mail.example.com"]
}

resource "incapdns_managed_domain_record" "ipv6" {
  domain_id = incapdns_managed_domain.example.domainid
  name      = "www.example.com"
  type      = "AAAA"
  data      = ["2001:db8::1"]
}

resource "incapdns_managed_domain_record" "alias" {
  domain_id = incapdns_managed_domain.example.domainid
  name      = "shop.example.com"
  type      = "CNAME"
  data      = ["www.example.com"]
}

resource "incapdns_managed_domain_record" "spf" {
  domain_id = incapdns_managed_domain.example.domainid
  name      = "example.com"
  type      = "TXT"
  data      = ["v=spf1 -all"]
}

# priority, weight, port, target
resource "incapdns_managed_domain_record" "sip" {
  domain_id = incapdns_managed_domain.example.domainid
  name      = "_sip._tcp.example.com"
  type      = "SRV"
  data      = ["10", "5", "5060", "sip.example.com."]
}

resource "incapdns_managed_domain_record" "delegation" {
  domain_id = incapdns_managed_domain.example.domainid
  name      = "dev.example.com"
  type      = "NS"
  data      = ["ns1.example.net"]
}

resource "incapdns_managed_domain_record" "reverse" {
  domain_id = incapdns_managed_domain.example.domainid
  name      = "host.example.com"
  type      = "PTR"
  data      = ["www.example.com"]
}
