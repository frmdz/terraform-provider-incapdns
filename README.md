# terraform-provider-incapdns

This is an unofficial Terraform provider for Imperva DNS. Imperva, Thales and HashiCorp have no connection with it.

**Warning:** The provider can create, change and delete real domains. You use it at your own risk.

The license is [0BSD](LICENSE). It gives no warranty and accepts no liability. It applies only to the work of this project. The API specification, dependencies and trademarks keep the terms of their owners.

# Supported functions

The [docs](docs) folder describes the provider, its resources and its data sources.

# Installation

Add the provider to your Terraform configuration. Then run `terraform init`.

~~~hcl
terraform {
  required_providers {
    incapdns = {
      source = "frmdz/incapdns"
    }
  }
}
~~~

# Development installation (macOS)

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
    "frmdz/incapdns" = "/Users/YOUR_USER/go/bin"
  }
  direct {}
}
~~~

# Credentials

1. Copy the template:

~~~bash
cp examples/terraform.tfvars.example examples/terraform.tfvars
~~~

2. Write your Imperva API ID and API key in `examples/terraform.tfvars`.

Git ignores this file and the Terraform state files.

# Operation

Do not run `terraform init` when you use development overrides. Terraform shows a warning about the overrides. This is correct.

~~~bash
cd examples
terraform plan
~~~

The example only reads data. If you change the Go code, run `go install .` again.

# Precautions

For arguments, examples and import commands, refer to the [resource pages](docs/resources). Get the IDs for an import from the data sources.

Managed domains:

- To prevent deletion of an important domain, add `lifecycle { prevent_destroy = true }`.
- Write `name` in lowercase. The provider rejects other names.
- If you change `name`, Terraform deletes the domain and creates a new one.
- Imperva rejects a deleted name until the deletion is complete. This can be more than 10 minutes.
- `-replace` deletes the domain, then fails to create the same name. Apply again later.
- If you do not set the TTL values or the email, the resource shows `null`.
- Do not write `0` for a TTL value or `""` for `owner_email`. The provider rejects them. Remove the line instead.

Protected domains:

- To prevent deletion of an important domain, add `lifecycle { prevent_destroy = true }`.
- If you change `name`, Terraform deletes the domain and creates a new one.
- If the domain has no public NS records, set `original_nsrecords` with two or more records. Write a dot at the end of each record, for example `ns1.example.net.`.
- `ddos_threshold` must be greater than 0.
- If you remove an optional argument, the domain keeps its current value.
- To block no record types, write `block_record_types = []`.

Safe records of a protected domain:

- Use `safe_sub_domains` or `protected_safe_sub_domain_list`. Do not use both.
- `safe_sub_domains = ["www"]` allows all record types for `www`.
- `protected_safe_sub_domain_list` sets the record types for each name, for example `A,TXT`.
- If someone adds or changes a safe record outside Terraform, the plan shows it. Example: `"api (A)"` in `safe_sub_domains`. The next apply removes it or allows all types again.

Records:

- Each resource is one record. The provider does not change the other records of the domain.
- If you remove `ttl` or `comment`, the provider removes the value from the record.
- The provider sends record changes one at a time. Do not run two applies on one domain at the same time.

## Record test configuration

The files in `tests` are for manual tests. They are not recommended configurations.

**Warning:** An apply creates real DNS records. Use a test domain.

~~~bash
cd tests/records
terraform apply -var-file=../../examples/terraform.tfvars -var domain_id=1234567 -var domain_name=example.com
~~~

To delete the example records, run `terraform destroy` with the same options.

# Reference documentation

`tfplugindocs` makes the reference pages in `docs` from the schema and the files in `examples`. Run it from the root folder:

~~~bash
go run github.com/hashicorp/terraform-plugin-docs/cmd/tfplugindocs@latest generate --provider-name incapdns
~~~

After the command, examine `git status`.

# Release

A tag that starts with `v` starts the release workflow. The workflow builds and signs the provider, then makes a public GitHub release. The Terraform Registry reads each new release.

**Caution:** Do not change or replace a released version. Make a new version.

The repository needs these GitHub Actions secrets:

- `GPG_PRIVATE_KEY`: the private key with ASCII armor. Use an RSA key, because the registry rejects ECC keys.
- `PASSPHRASE`: the passphrase of the key.

To make a release, push a tag from `main`:

~~~bash
git tag v0.1.0
git push origin v0.1.0
~~~

# Code generation

Do this procedure only if the API specification changes.

**Caution:** This procedure overwrites the `*_gen.go` files. Examine `git diff` after the procedure.

~~~bash
go install github.com/hashicorp/terraform-plugin-codegen-openapi/cmd/tfplugingen-openapi@latest
go install github.com/hashicorp/terraform-plugin-codegen-framework/cmd/tfplugingen-framework@latest
export PATH="$PATH:$(go env GOPATH)/bin"

cd codegen
tfplugingen-openapi generate --config generator_config.yml --output provider_code_spec.json dns-protection-api.yaml
tfplugingen-framework generate all --input provider_code_spec.json --output ../internal/generated
~~~

Swagger Editor generates the models in `internal/models` ([Swagger Editor](https://editor.swagger.io/)). If you generate them again, add the `tfsdk` tags again. Refer to the [models README](internal/models/README.md).

# Known problems

- The Go tests do not include the full Terraform lifecycle.

# Background

When I debugged the official Incapsula provider, it was hard to find which API it called. Thus, each call in this client is a method on a service. An example is `client.PrimaryDomainV3.GetDomains()`.

My first data source needed a long `domainToDataValue` function. It only supplied data to the types from the HashiCorp generator. I did not think that Go code must look so much like Java. I found no documentation for a better method, so I asked an AI. The answer was to add `tfsdk` tags to the client models.

# AI usage

AI helped to write parts of the code, the tests and the documentation.

I wrote the client and the base of the provider, and I made the design decisions. AI wrote much of the other work, and I reviewed it. Commits with AI assistance have the line `AI-Assisted: true`.

All mistakes in this project are my responsibility, which includes mistakes in AI code. This does not change the [license](LICENSE). There is no warranty and no liability.

# Links

- [Terraform Plugin Framework](https://developer.hashicorp.com/terraform/plugin/framework)
- [Code generation example](https://developer.hashicorp.com/terraform/plugin/code-generation/workflow-example)
- [Model conversion in this project](internal/converting-models.md)
