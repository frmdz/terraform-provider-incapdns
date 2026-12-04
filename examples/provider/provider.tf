terraform {
  required_providers {
    incapdns = {
      source = "hashicorp.com/frmdz/incapdns"
    }
  }
}

variable "api_id" {
  type      = string
  sensitive = true
}

variable "api_key" {
  type      = string
  sensitive = true
}

provider "incapdns" {
  api_id  = var.api_id
  api_key = var.api_key
}
