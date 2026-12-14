## flexera-cli policy customization-value replace

Creates or updates a customization value

### Synopsis

Creates or updates a customization value

Creates or updates a customization value identified by customization type ID. The applied changes will take effect immediately. Some changes, such as those to the emails, will not affect existing assets, but will be applied to all items created after the fact.

```
flexera-cli policy customization-value replace [flags]
```

### Examples

```
Illustrative only: replace uppercase tokens; provide your own request.json for body input.
  flexera-cli policy customization-value replace --org-id ORG_ID --customization-type-id CUSTOMIZATION_TYPE_ID --body @request.json
  flexera-cli policy customization-value replace --org-id ORG_ID --customization-type-id CUSTOMIZATION_TYPE_ID --body @request.json --dry-run
Using body field flags:
  flexera-cli policy customization-value replace --org-id ORG_ID --customization-type-id CUSTOMIZATION_TYPE_ID --value VALUE --dry-run
Validated illustrative body, when available (review before use):
  flexera-cli cli schema policy customization-value replace --example > request.json
```

### Options

```
      --body string                    raw JSON body (inline | @file | @-); overrides body field flags
      --customization-type-id string   customizationTypeId (path, required); Customization Type ID; required by API; pattern: "^[_a-zA-Z0-9][-_a-zA-Z0-9]{0,127}$"; illustrative example: "policy-published-by-email"
      --dry-run[=true|false]           print the planned operation as JSON and exit without calling the API
  -h, --help[=true|false]              help for replace
  -i, --interactive[=true|false]       edit inputs in a terminal form, review a plan and approve with typed yes
      --value string                   value (body); required by API; Customization value; illustrative example: "support@myorg.com"
      --yes[=true|false]               confirm the operation (required for destructive ops)
```

### Options inherited from parent commands

```
      --access-token string        static bearer access token
      --api-base-url string        override API base URL
      --client-id string           OAuth client ID
      --client-secret string       OAuth client secret
      --config string              config file (default $HOME/.flexera/config.yaml)
  -d, --debug[=true|false]         log HTTP requests/responses to stderr (Authorization redacted)
      --json-style string          JSON whitespace style (auto|pretty|compact) (default "auto")
      --login-base-url string      override login base URL
      --no-validate[=true|false]   skip API schema constraints (never JSON syntax or request data-loss checks)
      --org-id int                 organization ID
      --out-fields string          project JSON output fields (comma-separated paths)
      --out-jq string              shape JSON output with a jq expression
  -o, --output string              output format (json|table)
  -r, --raw-output[=true|false]    write jq string results without JSON quotes (requires --out-jq)
      --refresh-token string       OAuth refresh token
      --zone string                API zone (nam|eu|apac|test)
```

### SEE ALSO

* [flexera-cli policy customization-value](flexera-cli_policy_customization-value.md)	 - Customization Value operations (generated from the unified OpenAPI spec)

