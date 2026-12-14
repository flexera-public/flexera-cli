## flexera-cli finops-onboarding bill-connect databricks update

Update a Databricks bill connect

### Synopsis

Update a Databricks bill connect

Updates an existing Databricks bill connect.
Bill Connects provisioned through Unified Onboarding are read-only in this API. Update and delete operations will be rejected with a 403 Forbidden. Use Unified Onboarding to manage these resources.
You can identify these Bill Connects by the onboardingOrigin field:
- "platform": created via Unified Onboarding
- "finops": created and managed through this API (default)

```
flexera-cli finops-onboarding bill-connect databricks update [flags]
```

### Examples

```
Illustrative only: replace uppercase tokens; provide your own request.json for body input.
  flexera-cli finops-onboarding bill-connect databricks update --org-id ORG_ID --id ID --body @request.json
  flexera-cli finops-onboarding bill-connect databricks update --org-id ORG_ID --id ID --body @request.json --dry-run
Using body field flags:
  flexera-cli finops-onboarding bill-connect databricks update --org-id ORG_ID --id ID --body-client-id BODY_CLIENT_ID --body-client-secret BODY_CLIENT_SECRET --dry-run
Validated illustrative body, when available (review before use):
  flexera-cli cli schema finops-onboarding bill-connect databricks update --example > request.json
```

### Options

```
      --body string                 raw JSON body (inline | @file | @-); overrides body field flags
      --body-client-id string       clientId (body); required by API; The Databricks service principal Application ID; minLength: 1; illustrative example: "061a44ab-a1bb-4b73-9548-330acadd7cd8"
      --body-client-secret string   clientSecret (body); required by API; The Databricks service principal secret
      --dry-run[=true|false]        print the planned operation as JSON and exit without calling the API
  -h, --help[=true|false]           help for update
      --id string                   id (path, required); Identifies a bill connect; required by API; illustrative example: "databricks-dbc-6d0b35df-baa3"
  -i, --interactive[=true|false]    edit inputs in a terminal form, review a plan and approve with typed yes
      --sql-warehouse-id string     sqlWarehouseId (body); Databricks SQL warehouse ID for cost and usage queries; minLength: 1; illustrative example: "5d31479ca2dfbd90"
      --workspace-url string        workspaceUrl (body); Databricks workspace URL; minLength: 1; illustrative example: "https://dbc-6d0b35df-baa3.cloud.databricks.com"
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

* [flexera-cli finops-onboarding bill-connect databricks](flexera-cli_finops-onboarding_bill-connect_databricks.md)	 - Bill Connect - Databricks operations (generated from the unified OpenAPI spec)

