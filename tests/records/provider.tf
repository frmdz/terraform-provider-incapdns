terraform {
  required_providers {
    incapdns = {
      source = "hashicorp.com/frmdz/incapdns"
    }
  }
}

provider "incapdns" {
  api_key = var.api_key
  api_id  = var.api_id
}
