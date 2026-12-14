## flexera-cli unified-onboarding onboarding databricks-validate

Databricks Onboarding: Validate connection

### Synopsis

Databricks Onboarding: Validate connection

Synchronously test **submitted** Databricks credentials and configuration. Returns HTTP 200 for every outcome: `success:true` when Databricks accepts them, otherwise `success:false` with the vendor HTTP `code` (or 502 unreachable / 504 timeout), a normalized `reason` and a specific `detail`. A malformed body is a 422.

```
flexera-cli unified-onboarding onboarding databricks-validate [flags]
```

### Examples

```
Illustrative only: replace uppercase tokens; provide your own request.json for body input.
  flexera-cli unified-onboarding onboarding databricks-validate --org-id ORG_ID --body @request.json
  flexera-cli unified-onboarding onboarding databricks-validate --org-id ORG_ID --body @request.json --dry-run
Using body field flags:
  flexera-cli unified-onboarding onboarding databricks-validate --org-id ORG_ID --account-id ACCOUNT_ID --body-client-id BODY_CLIENT_ID --body-client-secret BODY_CLIENT_SECRET --sql-warehouse-id SQL_WAREHOUSE_ID --workspace-url WORKSPACE_URL --dry-run
Validated illustrative body, when available (review before use):
  flexera-cli cli schema unified-onboarding onboarding databricks-validate --example > request.json
```

### Options

```
      --account-id string           AccountId (body); required by API; Databricks account ID (UUID).; pattern: "^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$"
      --body string                 raw JSON body (inline | @file | @-); overrides body field flags
      --body-client-id string       ClientId (body); required by API; Service principal client (application) ID.; minLength: 1
      --body-client-secret string   ClientSecret (body); required by API; Service principal OAuth secret generated in Databricks.
      --dry-run[=true|false]        print the planned operation as JSON and exit without calling the API
  -h, --help[=true|false]           help for databricks-validate
  -i, --interactive[=true|false]    edit inputs in a terminal form, review a plan and approve with typed yes
      --sql-warehouse-id string     SqlWarehouseId (body); required by API; ID of the SQL warehouse Flexera runs its queries on.; pattern: "^[A-Za-z0-9_-]{1,128}$"
      --workspace-url string        WorkspaceUrl (body); required by API; URL of a Databricks workspace in the account, e.g. https://adb-123.4.azuredatabricks.net.; pattern: "^https://[a-zA-Z0-9-]+(\\.[a-zA-Z0-9-]+)?\\.(cloud\\.databricks\\.com|azuredatabricks\\.net|gcp\\.databricks\\.com)/?$"
      --yes[=true|false]            confirm the operation (required for destructive ops)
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

* [flexera-cli unified-onboarding onboarding](flexera-cli_unified-onboarding_onboarding.md)	 - Onboarding operations (generated from the unified OpenAPI spec)

