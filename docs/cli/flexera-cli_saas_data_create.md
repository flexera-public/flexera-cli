## flexera-cli saas data create

Create SaaS data entry

### Synopsis

Create SaaS data entry

Resource to create a SaaS data entry in order to load data files.

```
flexera-cli saas data create [flags]
```

### Examples

```
Illustrative only: replace uppercase tokens; provide your own request.json for body input.
  flexera-cli saas data create --org-id ORG_ID --body @request.json
  flexera-cli saas data create --org-id ORG_ID --body @request.json --dry-run
Using body field flags:
  flexera-cli saas data create --org-id ORG_ID --file-name FILE_NAME --dry-run
Validated illustrative body, when available (review before use):
  flexera-cli cli schema saas data create --example > request.json
```

### Options

```
      --body string                raw JSON body (inline | @file | @-); overrides body field flags
      --dry-run[=true|false]       print the planned operation as JSON and exit without calling the API
      --file-name string           fileName (body); required by API; The name of the file tobe uploaded. The file name must be unique.One way to create an unique file name is to include the timestamp in the name.; illustrative example: "user-roster-1610923829.json"
  -h, --help[=true|false]          help for create
  -i, --interactive[=true|false]   edit inputs in a terminal form, review a plan and approve with typed yes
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

* [flexera-cli saas data](flexera-cli_saas_data.md)	 - SaaS Data operations (generated from the unified OpenAPI spec)

