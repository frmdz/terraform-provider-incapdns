


# link

https://developer.hashicorp.com/terraform/plugin/framework
https://developer.hashicorp.com/terraform/plugin/code-generation/workflow-example

# edit the your terraformrc to use the local provider

~~~ HCL
provider_installation {

  dev_overrides {
      "hashicorp.com/frmdz/incapdns" = "/Users/francisco/go/bin"
  }

  # For all other providers, install them directly from their origin provider
  # registries as normal. If you omit this, Terraform will _only_ use
  # the dev_overrides block, and so no other providers will be available.
  direct {}
}

~~~

# generate a provider skeleton
~~~ bash
tfplugingen-framework scaffold provider \
  --name incapdns \
  --output-dir ./internal/provider
~~~

# generate a resource skeleton
~~~ bash
tfplugingen-framework scaffold resource \
  --name managed_domains \
  --output-dir ./internal/provider
~~~

# generate the models and schemas
~~~ bash
tfplugingen-openapi generate \
    --config ./generator_config.yml \
    --output ./provider_code_spec.json \
    ./dns-protection-api.yaml
    
tfplugingen-framework generate all \
    --input provider_code_spec.json \
    --output internal/provider
~~~

# build
~~~ bash
go build -o ~/go/bin/terraform-provider-incapdns
~~~


# run

within the `examples` folder

~~~ bash
terraform init
terraform plan
terraform apply
~~~

```
Apply complete! Resources: 0 added, 0 changed, 0 destroyed.

Outputs:

test = {
  "data" = tolist([
    {
      "account_id" = <REDACTED>
      "configuration_status_details" = {
        "configuration_status" = "DONE"
        "imperva_ns_records" = tolist([
          "ns1.a0.impervasecuredns.net",
          "ns1.a1.impervasecuredns.net",
          "ns1.a2.impervasecuredns.net",
        ])
        "last_status_date" = 1775684435000
        "status_checked_at" = 1784004290000
        "validation_record" = "935cc05fe0a6ef23fde90babd6b51fe6b6786678"
      }
      "creation_date" = 1775683878000
      "ddos_threshold" = 50
      "default_ttl" = 60
      "id" = <REDACTED>
      "last_saved_at" = 1783978974000
      "min_ttl" = 60
      "name" = "franzone.space"
      "owner_email" = "contact@franzone.com"
      "registrar_details" = null /* object */
      "type" = "Primary"
    },
  ])
}
```
