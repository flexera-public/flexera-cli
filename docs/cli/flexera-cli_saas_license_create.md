## flexera-cli saas license create

Create license

### Synopsis

Create license

Creates a license agreement.

```
flexera-cli saas license create [flags]
```

### Examples

```
Illustrative only: replace uppercase tokens; provide your own request.json for body input.
  flexera-cli saas license create --org-id ORG_ID --body @request.json
  flexera-cli saas license create --org-id ORG_ID --body @request.json --dry-run
Using body field flags:
  flexera-cli saas license create --org-id ORG_ID --managed-app-id MANAGED_APP_ID --name NAME --dry-run
Validated illustrative body, when available (review before use):
  flexera-cli cli schema saas license create --example > request.json
```

### Options

```
      --body string                     raw JSON body (inline | @file | @-); overrides body field flags
      --dry-run[=true|false]            print the planned operation as JSON and exit without calling the API
  -h, --help[=true|false]               help for create
  -i, --interactive[=true|false]        edit inputs in a terminal form, review a plan and approve with typed yes
      --managed-app-id string           managedAppId (body); required by API; It identifies a managed application by given ID.; pattern: "^[0-9a-f]+$"; illustrative example: "38932"
      --name string                     name (body); required by API; Name of the licensed product.; illustrative example: "Office 365"
      --point-of-contact-email string   pointOfContactEmail (body); This email is point of contact of a person associated with license agreement.; illustrative example: "support@flexera.com"
      --yes[=true|false]                confirm the operation (required for destructive ops)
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

* [flexera-cli saas license](flexera-cli_saas_license.md)	 - License operations (generated from the unified OpenAPI spec)

