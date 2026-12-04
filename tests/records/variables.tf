variable "api_key" {
  type = string
}

variable "api_id" {
  type = string
}

variable "domain_id" {
  description = "ID of a primary domain that exists"
  type        = number
}

variable "domain_name" {
  description = "Name of that domain, in lowercase"
  type        = string
}
