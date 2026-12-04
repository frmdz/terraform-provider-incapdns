# terraform-provider-incapdns

This is an unofficial Terraform provider for Imperva DNS. Imperva, Thales and HashiCorp have no connection with it.

**Warning:** The provider can create, change and delete real domains. You use it at your own risk.

The license is [0BSD](LICENSE). It gives no warranty and accepts no liability. It applies only to the work of this project. The API specification, dependencies and trademarks keep the terms of their owners.

# Supported functions

- `data "incapdns_managed_domains"` lists the primary domains.
- `data "incapdns_managed_domain_records"` lists the records of one domain.
- `resource "incapdns_managed_domain"` can create, read, update, delete and import a domain.
- `resource "incapdns_managed_domain_record"` can create, read, update, delete and import one DNS record.

The provider does not support protected domains (yet).

# Installation (macOS)

1. Install the tools and the provider:

~~~bash
brew install git go
brew tap hashicorp/tap
brew install hashicorp/tap/terraform

git clone https://github.com/frmdz/terraform-provider-incapdns.git
cd terraform-provider-incapdns
go install .
~~~

Use the Go version in `go.mod` or a newer version. Go puts the binary in `$(go env GOPATH)/bin`.

2. Add this block to `~/.terraformrc`. Replace the path with your path. Write the full path, because Terraform does not expand `~` or variables here.

~~~hcl
provider_installation {
  dev_overrides {
    "hashicorp.com/frmdz/incapdns" = "/Users/YOUR_USER/go/bin"
  }
  direct {}
}
~~~

# Credentials

The `examples` folder contains these files:

| File | Function |
|---|---|
| `variables.tf` | Declares `api_id` and `api_key` |
| `provider.tf` | Gives the two variables to the provider |
| `terraform.tfvars.example` | Template for your credentials |
| `terraform.tfvars` | Contains your values. Terraform loads it automatically. Git ignores it. |
| `main.tf` | Reads the primary domains and shows them |

1. Copy the template:

~~~bash
cp examples/terraform.tfvars.example examples/terraform.tfvars
~~~

2. Write your Imperva API ID and API key in `examples/terraform.tfvars`.

Git also ignores the Terraform state files.

The optional `base_url` attribute changes the URL of the API. Use it only for tests. The provider sends your credentials to this URL.

The provider stops an API call after 60 seconds.

# Operation

Do not run `terraform init` when you use development overrides. Terraform shows a warning about the overrides. This is correct.

~~~bash
cd examples
terraform plan
~~~

The example only reads data. If you change the Go code, run `go install .` again.

# Domain management

~~~hcl
resource "incapdns_managed_domain" "example" {
  name           = "example.com"
  ddos_threshold = 500

  # optional
  default_ttl = 3600
  min_ttl     = 3600
  owner_email = "me@example.com"
}
~~~

To manage a domain that exists, import it. Get the ID from the data source output.

~~~bash
terraform import incapdns_managed_domain.example 1234567
~~~

To prevent deletion of an important domain, add `lifecycle { prevent_destroy = true }`.

Obey these precautions:

- Write `name` in lowercase. The provider rejects other names.
- If you change `name`, Terraform deletes the domain and creates a new one.
- Imperva rejects a deleted name until the deletion is complete. This can be more than 10 minutes.
- `-replace` deletes the domain, then fails to create the same name. Apply again later.
- If you do not set the TTL values or the email, the resource shows `null`.
- Do not write `0` for a TTL value or `""` for `owner_email`. The provider rejects them. Remove the line instead.

# Record management

Each resource is one record. The provider does not change the other records of the domain.

~~~hcl
resource "incapdns_managed_domain_record" "www" {
  domain_id = incapdns_managed_domain.example.domainid
  name      = "www.example.com"
  type      = "A"
  data      = ["192.0.2.1"]

  # optional
  ttl     = 3600
  comment = "web server"
}
~~~

To manage a record that exists, import it with the domain ID and the record ID. Get the record ID from the `incapdns_managed_domain_records` data source.

~~~bash
terraform import incapdns_managed_domain_record.www 1234567/89012
~~~

Obey these rules:

- Write the full name in lowercase, without the final dot.
- Write `type` in uppercase.
- Make one resource for each value. For example, two IP addresses need two resources.
- For MX and SRV, write each part as one item: `data = ["10", "mail.example.com"]`.
- The provider examines the number of items for A, AAAA, CNAME, TXT, NS, PTR, MX and SRV.
- Do not write `id`. The API sets it.
- If you remove `ttl` or `comment`, the provider removes the value from the record.

The provider sends record changes one at a time. Do not run two applies on one domain at the same time.

## Record test configuration

The files in `tests` are for manual tests. They are not recommended configurations.

The folder `tests/records` has records of the types A, AAAA, CNAME, TXT, MX and SRV.

**Warning:** An apply creates real DNS records. Use a test domain.

~~~bash
cd tests/records
terraform apply -var-file=../../examples/terraform.tfvars -var domain_id=1234567 -var domain_name=example.com
~~~

To delete the example records, run `terraform destroy` with the same options.

# Examples and reference documentation

These folders have one example for each part of the provider:

- `examples/provider`
- `examples/resources`
- `examples/data-sources`

`tfplugindocs` makes the reference pages in `docs` from the schema and these examples. Run it from the root folder:

~~~bash
go run github.com/hashicorp/terraform-plugin-docs/cmd/tfplugindocs@latest generate --provider-name incapdns
~~~

After the command, examine `git status`. Make sure that `docs/converting-models.md` stays.

# Code generation

Do this procedure only if the API specification changes.

**Caution:** This procedure overwrites the `*_gen.go` files. Examine `git diff` after the procedure.

~~~bash
go install github.com/hashicorp/terraform-plugin-codegen-openapi/cmd/tfplugingen-openapi@latest
go install github.com/hashicorp/terraform-plugin-codegen-framework/cmd/tfplugingen-framework@latest
export PATH="$PATH:$(go env GOPATH)/bin"

cd "code generation"
tfplugingen-openapi generate --config generator_config.yml --output provider_code_spec.json dns-protection-api.yaml
tfplugingen-framework generate all --input provider_code_spec.json --output ../internal/provider
~~~

Swagger Editor generates the models in `internal/models` ([Swagger Editor](https://editor.swagger.io/)). If you generate them again, add the `tfsdk` tags again. Refer to the [models README](internal/models/README.md).

# Known problems

- `go build ./...` fails in the generated `protected_domain` package. `go install .` operates correctly.
- The Go tests do not include the full Terraform lifecycle.

# Background

When I debugged the official Incapsula provider, it was hard to find which API it called. Thus, each call in this client is a method on a service. An example is `client.PrimaryDomainV3.GetDomains()`.

My first data source needed a long `domainToDataValue` function. It only supplied data to the types from the HashiCorp generator. I did not think that Go code must look so much like Java. I found no documentation for a better method, so I asked an AI. The answer was to add `tfsdk` tags to the client models.

# AI usage

AI helped to write these parts of the project:

- The `tfsdk` tags on the client models and the shorter data source
- The `managed_domain` resource and the `UpdateDomain` client method
- The tests of those changes
- The record resource and the record data source
- The examples, the Go tests and the schema descriptions
- The documentation, which includes this README and [AGENTS.md](AGENTS.md)

I wrote the client and the base of the provider, and I made the design decisions. AI wrote much of the other work, and I reviewed it. Commits with AI assistance have the line `AI-Assisted: true`.

All mistakes in this project are my responsibility, which includes mistakes in AI code. This does not change the [license](LICENSE). There is no warranty and no liability.

# Links

- [Terraform Plugin Framework](https://developer.hashicorp.com/terraform/plugin/framework)
- [Code generation example](https://developer.hashicorp.com/terraform/plugin/code-generation/workflow-example)
- [Model conversion in this project](docs/converting-models.md)
