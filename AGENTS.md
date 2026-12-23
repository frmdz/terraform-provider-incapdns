# Guide for AI assistants

This is an unofficial Terraform provider for Imperva DNS. It uses Go and the Terraform Plugin Framework. Read this file before you change the project. For the setup, refer to [README.md](README.md).

## Rules

1. Read `internal/client/` and `internal/provider/managed_domains_data_source.go` before you write code.
2. Use the code that exists. If a client model is sufficient, do not declare a new struct.
3. Show the files and changes before you commit. Do not commit or push without approval.
4. The API controls real DNS. Do not create, change or delete real data without a request.
5. Do not print or commit credentials or Terraform state.
6. Tell the user what you tested and what you did not test.
7. Change only what the user asks for. A question is not a request to edit.
8. Keep the design and the comments of the author. Ask before you replace or remove them.
9. For new names and conventions, examine the [official provider](https://github.com/imperva/terraform-provider-incapsula) first. Imperva users know it.
10. Keep `api_id` and `api_key` required and sensitive. Do not add environment variables for them.
11. Before a slow test, tell the user the goal and the duration.

## Layout

| Path | Contents | Edit by hand? |
|---|---|---|
| `main.go` | Provider entry point | yes |
| `internal/client/client.go` | `IncapdnsClient`, `DoRequest` | yes |
| `internal/client/services.go` | `DoGeneric` and one method per API call | yes |
| `internal/models/` | API models from Swagger Editor | only when needed |
| `internal/provider/provider.go` | credentials, base URL, registration | yes |
| `internal/provider/managed_domains_data_source.go` | data source | yes |
| `internal/provider/managed_domains_resource.go` | domain resource | yes |
| `internal/provider/managed_domain_record_resource.go` | record resource | yes |
| `internal/provider/managed_domain_records_data_source.go` | record data source | yes |
| `internal/provider/protected_domains_data_source.go` | protected domain data source | yes |
| `internal/provider/protected_domain_resource.go` | protected domain resource | yes |
| `internal/provider/check_domain_records_data_source.go` | record check data source | yes |
| `internal/generated/*/*_gen.go` | HashiCorp generator output | no |
| `codegen/` | API spec and generator config | spec and config |
| `.goreleaser.yml`, `.github/workflows/release.yml`, `terraform-registry-manifest.json` | release to the Terraform Registry | yes |
| `examples/` | Terraform config for manual testing | yes |
| `tests/records/` | Record test config. It creates real records | yes |
| `internal/converting-models.md` | how models become Terraform state | yes |
| `docs/index.md`, `docs/resources/`, `docs/data-sources/` | `tfplugindocs` output (command in README) | no |
| `examples/provider/`, `examples/resources/`, `examples/data-sources/` | examples for the reference pages | yes |

## Client style

Provider code calls `client.Service.Method(params)`:

```go
domains, err := d.client.PrimaryDomainV3.GetDomains(ctx)
```

If an API call is not available, add it to `services.go` in the same style. Do not build requests in the provider.

```go
// https://docs-cybersec.thalesgroup.com/bundle/api-docs/page/dns-api-definition.htm?operationId=operations-<Tag>-<operationId>
func (service *PrimaryDomainV3) GetDomain(ctx context.Context, domainID int64) ([]models.PrimaryDomainResponse, error) {

	resp, err := DoGeneric[models.PrimaryDomainSuccessResponse](ctx, service.Client, Config{
		BasePath:   service.BasePath,
		Path:       fmt.Sprintf("%d", domainID),
		HTTPMethod: http.MethodGet,
	})

	if err != nil {
		return []models.PrimaryDomainResponse{}, err
	}

	return resp.Data, nil
}
```

- Use `ReqBody` for a request body and `Query` for a query string.
- Return the data without the wrapper (`resp.Data` or `resp.Value`).
- For a new service, make a type that embeds `Service`. Add a field to `IncapdnsClient`. Set the field in `NewIncapdnsClient`.

## Models

Client models in Terraform state have the two tags:

```go
Type_ string `json:"type,omitempty" tfsdk:"type"`
```

- The `tfsdk` value is the name of the schema attribute.
- Each exported field must have a `tfsdk` tag. Use `tfsdk:"-"` to exclude a field.
- Model generation removes the tags. Add them again.

## Provider style

- Get the schema from the generated `*Schema` function. Change it in the `Schema` method, not in the generated file.
- Read the plan and the state into the generated model (`types.*`). Plain Go values cannot hold unknown values.
- Write API data with the tagged client models. Refer to `saveDomain`.
- Add all diagnostics to `resp.Diagnostics`. Do not ignore errors. Do not use `panic`.
- If the API returns 404 in `Read`, remove the resource from state (`isNotFound`).
- Register new resources and data sources in `provider.go`.

## Code style

- Format the code with `gofmt`. Do not change the format or order of other code.
- Keep the code short. Use the standard library and the framework before new helpers or dependencies.
- Write short comments that give the reason. Keep the comments of the author.

## Writing style

Use ASD-STE100 (Simplified Technical English) for all documentation.

- Write a maximum of 20 words in an instruction and 25 words in a description.
- Give one instruction in each sentence. Use the imperative.
- Use the active voice and simple tenses. Do not use contractions.
- Use one word for one meaning.
- Use a list for complex information.
- Do not use marketing words or a casual style.
- Do not change the text of `LICENSE`.
- Personal notes of the author are exceptions to STE. Examples are "Background" and "AI usage" in the README. Keep the words of the author.

## Build

```bash
go install .
go vet . ./internal/client ./internal/provider ./internal/models
```

## Tests

Run `go test ./internal/client ./internal/provider`. These tests do not run Terraform. Do the tests in this sequence.

### 1. Client tests

Put the tests in `internal/client/*_test.go`. Use `httptest.NewServer` and give its URL to `NewIncapdnsClient`. Examine the method, path, body and result. Run `go test ./internal/client`.

### 2. Full lifecycle with a false API

1. Write a small server for `/dns/v3/domains/primary` and `/dns/v3/domains/primary/{id}`.
2. Make the server return `{"data":[...]}`, and 404 for unknown IDs.
3. Build the provider into a temporary `bin` folder.
4. Make a temporary CLI configuration with `dev_overrides` for that folder.
5. Set `TF_CLI_CONFIG_FILE` to that configuration.
6. In a temporary Terraform folder, set `base_url`, for example to `http://127.0.0.1:18765/dns/`.
7. Run Terraform with false credentials.

### Test cases

Do these cases after a change to the resource:

1. Create a domain with the required attributes only.
2. Plan again. Expect no changes.
3. Update all optional values.
4. Remove the optional values. Expect that the old values stay.
5. Import the domain. Expect no changes.
6. Delete the domain outside this state. Expect a plan that creates it.
7. Change `name`. Expect a replacement.
8. Replace the domain with the same name (`-replace`). Expect the "deletion process" error.
9. Destroy the domain.
10. Validate bad values: uppercase name, TTL `0`, empty email, number larger than `int32`. Expect errors.
11. With the false API, return no domain after a create. Expect "The domain may exist".

### 3. Real API

Do these tests only if the user asks.

- For a read test, run `terraform plan` in `examples/` with the data source.
- For a change test, use a separate temporary folder. Its state must contain only the test objects.
- For a domain that must stay, import it and set `prevent_destroy`. Read the plan before you apply it.
- For a create and delete test, use a new random name. Destroy the domain and confirm the result with the data source.

## API behavior

- Send all values with `PUT`. The API kept an email that a request did not contain.
- Names are always lowercase. Do not send uppercase letters. The record type is the only exception.
- The API rejects a deleted name until the deletion is complete (400). This can be more than 10 minutes.
- The API returns `0` and `""` for TTL values and email that are not set. The resource keeps `null`.
- The client does not send a TTL of `0` or an empty email. The resource rejects them.
- `DoRequest` accepts only 200 and 201. Other codes give a `*client.APIError`.

### Records

- Send `classType`. Without it, the API returns 500.
- Send the full record name. The API changes it to lowercase and adds a final dot.
- Send writes one at a time. The API returned 500 for most concurrent adds.
- `data` holds the parts of one value. Two IP addresses need two records.
- For NS, the API joins two items with `;` into one item. The provider rejects two items.
- `POST`, `PUT` and `DELETE` return all records of the domain.
- `PUT` replaces the records that you send, by `id`. It removes an omitted TTL or comment.
- A missing domain or record gives 400 with `does not exists`, not 404.
- The security service of Imperva can reject a request (403).

### Protected domains

- `safeSubDomains` makes the API add `@`. Send typed entries with `ALL_TYPES` instead.
- A typed list wins over `safeSubDomains`.
- The API returns lists in random order. Sort them.
- Record types are uppercase.
- `A` and `AAAA` for one name merge into `A,AAAA`.
- A `PUT` that omits values keeps NS records and rates. It resets safe records and block types to defaults.
- A create needs public NS records, or `originalNSRecords` with two or more items.
- You can delete and create the same name at once.
- An unknown or deleted domain gives 404.
- The DDoS threshold must be positive.

## Code generation

The commands are in the README. Generation overwrites `*_gen.go`. Examine the diff.

## Pull requests

- Put only the requested changes in a pull request.
- Start each branch from `origin/main`. Do not stack pull requests.
- List each changed file in the description.
- Compare the list with the output of `git diff --name-only origin/main...HEAD`.
- Show the description to the user before you open the pull request.

## Commits

Use these prefixes: `feat:`, `fix:`, `refactor:`, `docs:`, `chore:`. Put one topic in each commit. End commits that had AI assistance with these lines:

```
AI-Assisted: true
Co-Authored-By: <assistant name and email>
```

Do not commit `*.tfvars`, `*.tfstate*` or `examples/state.json`. The file `examples/terraform.tfvars.example` is the template. It contains no real values.
