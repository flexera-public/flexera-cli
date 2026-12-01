## flexera-cli unified-onboarding onboarding databricks replace

Onboarding Databricks: Update

### Synopsis

Onboarding Databricks: Update

Update an existing Databricks connector. Supply `ClientId` and `ClientSecret` together to rotate the stored credential. `AccountId` cannot be changed.

```
flexera-cli unified-onboarding onboarding databricks replace [flags]
```

### Examples

```
Illustrative only: replace uppercase tokens; provide your own request.json for body input.
  flexera-cli unified-onboarding onboarding databricks replace --org-id ORG_ID --connector-id CONNECTOR_ID --body @request.json
  flexera-cli unified-onboarding onboarding databricks replace --org-id ORG_ID --connector-id CONNECTOR_ID --body @request.json --dry-run
Validated illustrative body, when available (review before use):
  flexera-cli cli schema unified-onboarding onboarding databricks replace --example > request.json
```

### Options

```
      --body string                     raw JSON body (inline | @file | @-); overrides body field flags
      --body-client-id string           ClientId (body); New service principal client ID. Supply with ClientSecret.; minLength: 1
      --body-client-secret string       ClientSecret (body); New service principal secret. Supply with ClientId.
      --connector-id string             connector_id (path, required); Connector ID; required by API
      --connector-name string           ConnectorName (body); Connector name.; minLength: 3; pattern: "^[a-zA-Z0-9._-]+$"
      --dry-run[=true|false]            print the planned operation as JSON and exit without calling the API
  -h, --help[=true|false]               help for replace
      --include-cost-and-usage string   IncludeCostAndUsage (body); Enable or disable Cost and Usage for this connector.; enum: ["true","false"]
  -i, --interactive[=true|false]        edit inputs in a terminal form, review a plan and approve with typed yes
      --sql-warehouse-id string         SqlWarehouseId (body); SQL warehouse ID.; pattern: "^[A-Za-z0-9_-]{1,128}$"
      --workspace-url string            WorkspaceUrl (body); Workspace URL.; pattern: "^https://[a-zA-Z0-9-]+(\\.[a-zA-Z0-9-]+)?\\.(cloud\\.databricks\\.com|azuredatabricks\\.net|gcp\\.databricks\\.com)/?$"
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

