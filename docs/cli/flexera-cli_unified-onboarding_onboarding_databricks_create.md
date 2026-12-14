## flexera-cli unified-onboarding onboarding databricks create

Onboarding Databricks: Create

### Synopsis

Onboarding Databricks: Create

Onboard a new Databricks connector. The service principal client secret is stored by the subscriber and never echoed back.

```
flexera-cli unified-onboarding onboarding databricks create [flags]
```

### Examples

```
Illustrative only: replace uppercase tokens; provide your own request.json for body input.
  flexera-cli unified-onboarding onboarding databricks create --org-id ORG_ID --body @request.json
  flexera-cli unified-onboarding onboarding databricks create --org-id ORG_ID --body @request.json --dry-run
Using body field flags:
  flexera-cli unified-onboarding onboarding databricks create --org-id ORG_ID --account-id ACCOUNT_ID --body-client-id BODY_CLIENT_ID --body-client-secret BODY_CLIENT_SECRET --connector-name CONNECTOR_NAME --include-cost-and-usage INCLUDE_COST_AND_USAGE --sql-warehouse-id SQL_WAREHOUSE_ID --workspace-url WORKSPACE_URL --dry-run
Validated illustrative body, when available (review before use):
  flexera-cli cli schema unified-onboarding onboarding databricks create --example > request.json
```

### Options

```
      --account-id string               AccountId (body); required by API; Databricks account ID (UUID).; pattern: "^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$"
      --body string                     raw JSON body (inline | @file | @-); overrides body field flags
      --body-client-id string           ClientId (body); required by API; Service principal client (application) ID.; minLength: 1
      --body-client-secret string       ClientSecret (body); required by API; Service principal OAuth secret generated in Databricks.
      --connector-name string           ConnectorName (body); required by API; Connector name.; minLength: 3; pattern: "^[a-zA-Z0-9._-]+$"
      --dry-run[=true|false]            print the planned operation as JSON and exit without calling the API
  -h, --help[=true|false]               help for create
      --include-cost-and-usage string   IncludeCostAndUsage (body); required by API; Must be 'true': Cost and Usage is the only Databricks product.
  -i, --interactive[=true|false]        edit inputs in a terminal form, review a plan and approve with typed yes
      --sql-warehouse-id string         SqlWarehouseId (body); required by API; ID of the SQL warehouse Flexera runs its queries on.; pattern: "^[A-Za-z0-9_-]{1,128}$"
      --workspace-url string            WorkspaceUrl (body); required by API; URL of a Databricks workspace in the account, e.g. https://adb-123.4.azuredatabricks.net.; pattern: "^https://[a-zA-Z0-9-]+(\\.[a-zA-Z0-9-]+)?\\.(cloud\\.databricks\\.com|azuredatabricks\\.net|gcp\\.databricks\\.com)/?$"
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

* [flexera-cli unified-onboarding onboarding databricks](flexera-cli_unified-onboarding_onboarding_databricks.md)	 - databricks operations

