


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
~~~
