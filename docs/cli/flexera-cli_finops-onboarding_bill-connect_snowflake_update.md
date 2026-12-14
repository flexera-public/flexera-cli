## flexera-cli finops-onboarding bill-connect snowflake update

Update a Snowflake bill connect

### Synopsis

Update a Snowflake bill connect

Updates an existing Snowflake bill connect.
Bill Connects provisioned through Unified Onboarding are read-only in this API. Update and delete operations will be rejected with a 403 Forbidden. Use Unified Onboarding to manage these resources.
You can identify these Bill Connects by the onboardingOrigin field:
- "platform": created via Unified Onboarding
- "finops": created and managed through this API (default)

```
flexera-cli finops-onboarding bill-connect snowflake update [flags]
```

### Examples

```
Illustrative only: replace uppercase tokens; provide your own request.json for body input.
  flexera-cli finops-onboarding bill-connect snowflake update --org-id ORG_ID --id ID --body @request.json
  flexera-cli finops-onboarding bill-connect snowflake update --org-id ORG_ID --id ID --body @request.json --dry-run
Using body field flags:
  flexera-cli finops-onboarding bill-connect snowflake update --org-id ORG_ID --id ID --pat-token PAT_TOKEN --dry-run
Validated illustrative body, when available (review before use):
  flexera-cli cli schema finops-onboarding bill-connect snowflake update --example > request.json
```

### Options

```
      --body string                raw JSON body (inline | @file | @-); overrides body field flags
      --dry-run[=true|false]       print the planned operation as JSON and exit without calling the API
  -h, --help[=true|false]          help for update
      --id string                  id (path, required); Identifies a bill connect; required by API; illustrative example: "paas-snowflake-TYTMXEN-RS68134"
  -i, --interactive[=true|false]   edit inputs in a terminal form, review a plan and approve with typed yes
      --pat-token string           patToken (body); required by API; Snowflake Programmatic Access Token (PAT) used for authentication
      --role string                role (body); Snowflake role granted to the service user for querying required views (case-sensitive); minLength: 1; illustrative example: "SF_BILL_CONNECT_ROLE"
      --user string                user (body); Snowflake service user used to query usage and cost data (case-sensitive); minLength: 1; illustrative example: "SF_BILL_CONNECT_USER"
      --warehouse string           warehouse (body); Snowflake warehouse name used for executing cost and usage queries (case-sensitive); minLength: 1; illustrative example: "SF_BILL_CONNECT_WH"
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

* [flexera-cli finops-onboarding bill-connect snowflake](flexera-cli_finops-onboarding_bill-connect_snowflake.md)	 - Bill Connect - Snowflake operations (generated from the unified OpenAPI spec)

