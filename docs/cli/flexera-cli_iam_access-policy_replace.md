## flexera-cli iam access-policy replace

Update an access policy

### Synopsis

Update an access policy

Update an access policy.

```
flexera-cli iam access-policy replace [flags]
```

### Examples

```
Illustrative only: replace uppercase tokens; provide your own request.json for body input.
  flexera-cli iam access-policy replace --org-id ORG_ID --access-policy-id ACCESS_POLICY_ID --body @request.json
  flexera-cli iam access-policy replace --org-id ORG_ID --access-policy-id ACCESS_POLICY_ID --body @request.json --dry-run
Using body field flags:
  flexera-cli iam access-policy replace --org-id ORG_ID --access-policy-id ACCESS_POLICY_ID --name NAME --dry-run
Validated illustrative body, when available (review before use):
  flexera-cli cli schema iam access-policy replace --example > request.json
```

### Options

```
      --access-policy-id string       accessPolicyId (path, required); Access Policy ID; required by API; illustrative example: "b3e1a2c4-5d6f-7a8b-9c0d-1e2f3a4b5c6d"
      --body string                   raw JSON body (inline | @file | @-); overrides body field flags
      --customer-org-ids int64Slice   customerOrgIds (body); Customer Organization IDs; CLI: comma-separated values or repeated flag; illustrative example: [2001,2002] (default [])
      --description string            description (body); Description of the access policy; illustrative example: "Comprehensive access policy for finance department"
      --dry-run[=true|false]          print the planned operation as JSON and exit without calling the API
      --group-ids int64Slice          groupIds (body); Group IDs; CLI: comma-separated values or repeated flag; illustrative example: [1001,1002] (default [])
  -h, --help[=true|false]             help for replace
  -i, --interactive[=true|false]      edit inputs in a terminal form, review a plan and approve with typed yes
      --name string                   name (body); required by API; Name of the access policy; illustrative example: "financePolicy"
      --yes[=true|false]              confirm the operation (required for destructive ops)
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

* [flexera-cli iam access-policy](flexera-cli_iam_access-policy.md)	 - Access Policy operations (generated from the unified OpenAPI spec)

