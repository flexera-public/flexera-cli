## flexera-cli bill-analysis custom-dimensions replace

replace custom_dimensions

### Synopsis

replace custom_dimensions

Replaces a non-Default Dimension in a given Org.

```
flexera-cli bill-analysis custom-dimensions replace [flags]
```

### Examples

```
Illustrative only: replace uppercase tokens; provide your own request.json for body input.
  flexera-cli bill-analysis custom-dimensions replace --org-id ORG_ID --id ID --body @request.json
  flexera-cli bill-analysis custom-dimensions replace --org-id ORG_ID --id ID --body @request.json --dry-run
Using body field flags:
  flexera-cli bill-analysis custom-dimensions replace --org-id ORG_ID --id ID --name NAME --tag-key TAG_KEY --dry-run
Validated illustrative body, when available (review before use):
  flexera-cli cli schema bill-analysis custom-dimensions replace --example > request.json
```

### Options

```
      --body string                raw JSON body (inline | @file | @-); overrides body field flags
      --dry-run[=true|false]       print the planned operation as JSON and exit without calling the API
  -h, --help[=true|false]          help for replace
      --id string                  id (path, required); The id of the dimension.; required by API; illustrative example: "environment"
  -i, --interactive[=true|false]   edit inputs in a terminal form, review a plan and approve with typed yes
      --name string                name (body); required by API; Name to be displayed in the UI.; maxLength: 64; illustrative example: "Environment"
      --tag-key string             tag_key (body); required by API; Tag key (the part of the tag before the "=" character).; illustrative example: "environment"
      --yes[=true|false]           confirm the operation (required for destructive ops)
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

* [flexera-cli bill-analysis custom-dimensions](flexera-cli_bill-analysis_custom-dimensions.md)	 - custom_dimensions operations (generated from the unified OpenAPI spec)

