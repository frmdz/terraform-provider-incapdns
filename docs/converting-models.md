# API models, Terraform types and the provider

This guide tells you how the provider converts data. Read the parts in sequence.

All paths start at the root folder of the repository.

## Part 0: Overview

Three types of data go through the provider:

1. **API models.** These are Go structs with `json` tags. Swagger generated them. An example is `models.PrimaryDomainResponse`.
2. **Terraform values.** Terraform keeps and compares these values. A value can be known, null or unknown.
3. **Framework types.** These Go types hold Terraform values. Examples are `types.String`, `types.Int64` and `types.List`.

## Part 1: Go concepts

### 1.1 Struct tags

A struct tag is a string after a field. A library reads it when the program runs.

```go
type RegistrarDetails struct {
    Registrar string `json:"registrar,omitempty" tfsdk:"registrar"`
}
```

`encoding/json` reads the `json` tag. The Terraform framework reads the `tfsdk` tag. One field can have the two tags.

### 1.2 Reflection

Reflection lets code examine types and values when the program runs. `json.Marshal` and `State.Set` use it. You do not call it directly.

### 1.3 Nil pointers

The API model of a nested object is `nil` if the response does not include it. The framework changes a nil pointer to a null object. Thus, the output can show `registrar_details = null`.

## Part 2: Terraform concepts

### 2.1 Configuration, state and plan

- **Configuration:** the `.tf` files that you write.
- **State:** the last record of the real objects.
- **Plan:** the difference between the configuration and the state.

### 2.2 Known, null and unknown

| Value | Meaning | Example |
|---|---|---|
| Known | The value is set. | `name = "example.com"` |
| Null | There is no value. | `registrar_details = null` |
| Unknown | The apply operation sets the value. | The ID of a new domain |

A plain Go type can hold only known values. A framework type can hold all three.

### 2.3 Schema flags

| Flags | Meaning | Attributes in this resource |
|---|---|---|
| Required | The user must set the value. | `name`, `ddos_threshold` |
| Computed | The provider sets the value. | `data`, `domainid` |
| Optional and Computed | The user can set the value. If not, the provider sets it. | `default_ttl`, `min_ttl`, `owner_email` |

The `Schema` method changes the generated schema:

- `domainid` is only Computed.
- A change to `name` replaces the resource.
- An update keeps the values that the user did not set.

### 2.4 Resource methods

| Method | Terraform calls it | The method must |
|---|---|---|
| `Create` | For a new resource | Call the API and set all computed values |
| `Read` | At a refresh and after an import | Get the object, or remove it from state if it does not exist |
| `Update` | When the configuration changes | Send the new values and set the state |
| `Delete` | At removal or `destroy` | Call the API |
| `ImportState` | At `terraform import` | Set the ID |

After `Create`, the state must not contain unknown values.

## Part 3: Framework types

| Type | Make a value | Read a value |
|---|---|---|
| `types.String` | `types.StringValue("x")` | `.ValueString()` |
| `types.Int64` | `types.Int64Value(5)` | `.ValueInt64()` |
| `types.List` | `types.ListValueFrom(ctx, elemType, slice)` | `.ElementsAs(ctx, &target, false)` |

`ValueString()` returns `""` for a null or unknown value. If this is important, use `IsNull()` or `IsUnknown()` first.

## Part 4: Struct conversion

`State.Set` reads each `tfsdk` tag and finds the attribute with the same name. Then it converts the value.

| Schema attribute | Go field type | Status |
|---|---|---|
| String | `string` | Tested |
| Int64 | `int64` or `int32` | Tested |
| List of strings | `[]string` | Tested |
| Nested list | `[]T` | Tested |
| Nested object | `T` or `*T` | Tested |
| Float64, Bool, Map, Set | Related Go type | Not tested |

If a field and an attribute do not agree, the framework returns an error. Do not hide this error.

## Part 5: Data source

Open [managed_domains_data_source.go](../internal/provider/managed_domains_data_source.go).

These models have `tfsdk` tags:

- `PrimaryDomainResponse`
- `DomainConfigurationInfo`
- `RegistrarDetails`

The data source needs only one more struct:

```go
type managedDomainsState struct {
    Data []models.PrimaryDomainResponse `tfsdk:"data"`
}
```

It reads the API and writes the state:

```go
domains, err := d.client.PrimaryDomainV3.GetDomains()
// examine err

state := managedDomainsState{Data: domains}
resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
```

If you generate the models again, add the tags again. Use `tfsdk:"-"` to exclude a field.

## Part 6: Resource

Open [managed_domains_resource.go](../internal/provider/managed_domains_resource.go).

### 6.1 Plan model

A plan can contain unknown values. Thus, the resource reads the plan into a model that uses framework types.

The model is a copy of the generated model, with these properties:

- `data` is one object. In the generated model it is a list.
- The ID attribute has the name `domainid`.

### 6.2 Request and state

`toDomainRequest` makes the API request from the model. Unknown and null values become zero values. The JSON request omits optional zero values.

`saveDomain` writes the API response to the state:

1. It makes sure that the response contains one domain.
2. It copies the values to the model. A TTL of `0` and an empty email become null.
3. It writes the model with `State.Set`.
4. It writes `data` with `State.SetAttribute` and the tagged model of the one domain.

### 6.3 Methods

| Method | Client call |
|---|---|
| `Create` | `PrimaryDomainV3.AddDomain` |
| `Read` | `PrimaryDomainV3.GetDomain` |
| `Update` | `PrimaryDomainV3.UpdateDomain` (`PUT`) |
| `Delete` | `PrimaryDomainV3.DeleteDomain` |
| `ImportState` | None. It sets `domainid`, then Terraform calls `Read`. |

If `Read` gets status 404, it removes the resource from state. `Delete` accepts status 404.

**Warning:** `terraform destroy` deletes the real domain. Use a test domain.

## Part 7: Test sequence

1. Run `go install .`. This finds type errors, but not tag errors.
2. Test with a false API. Refer to [AGENTS.md](../AGENTS.md).
3. Run `terraform plan` in `examples/`. This reads the real API.
4. Run `apply` only on a domain that you can lose.

## Part 8: Code generator

1. `tfplugingen-openapi` reads the API specification and `generator_config.yml`. It writes `provider_code_spec.json`.
2. `tfplugingen-framework` reads that file. It writes the `*_gen.go` files.
3. You write the other code.

### Possible change: a flat model

You can possibly make the model flat:

- In `generator_config.yml`, give `domain-id` the alias `id`.
- Remove the `data` wrapper in the configuration or in `provider_code_spec.json`.

These two steps are not tested. Try them in a copy of the project first. Then update the resource code.

## Part 9: Exercises

Use a copy of the project.

1. Change `tfsdk:"name"` to `tfsdk:"nam"`. Run `terraform plan` and read the error.
2. Remove the `tfsdk` tag from `RegistrarDetails.RegistrarUrl`. Run `terraform plan` and read the error.
3. Print `plan.Name.IsUnknown()` in `Create`. Examine the output.
4. Import an ID that does not exist. Examine the result.

## Part 10: Glossary

| Term | Meaning |
|---|---|
| Client model | A Swagger Go struct with `json` tags |
| Schema | The list of attributes and flags |
| State | The last record of the real objects |
| Plan | The changes that Terraform will make |
| Reflection | Examination of types and values when the program runs |
| `tfsdk` tag | The connection between a field and a schema attribute |

## Part 11: Problems and solutions

| Symptom | Possible cause | Solution |
|---|---|---|
| `Status 401` | The credentials are incorrect. | Correct `examples/terraform.tfvars`. |
| "provider produced invalid object" | The state contains an unknown value. | Set all computed attributes. |
| "Value Conversion Error" | A plain struct reads the plan. | Use the generated model. |
| An error names an attribute | A tag is missing or incorrect. | Compare the tag with the schema. |
| The plan destroys an old resource | The state contains an old entry. | Run `terraform state rm <address>`. |
| Warning about development overrides | `~/.terraformrc` sets overrides. | No action is necessary. |
