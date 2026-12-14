## flexera-cli iam msp-customer-v2 bulk-delete

Bulk delete MSP customers (v2)

### Synopsis

Bulk delete MSP customers (v2)

BulkDelete removes multiple managed service provider customer tenants in a single request.
This operation is limited to 100 customers in a single request.
Individual customer deletion attempts can succeed or fail independently. The response includes detailed
status information for each customer deletion attempt, along with summary statistics.

Use the optional 'status' query parameter to filter which results are included in the response:
- Without filter: returns all results (both successful and failed)
- status=success: returns only successfully deleted customers
- status=failed: returns only failed customer deletion attempts

V2 API enhancements over v1:
* Validates that each organization has no child organizations before deletion
* Returns specific error codes for constraint violations in individual results
* Allows partial success - some deletions may succeed while others fail

```
flexera-cli iam msp-customer-v2 bulk-delete [flags]
```

### Examples

```
Illustrative only: replace uppercase tokens; provide your own request.json for body input.
  flexera-cli iam msp-customer-v2 bulk-delete --org-id ORG_ID --body @request.json
  flexera-cli iam msp-customer-v2 bulk-delete --org-id ORG_ID --body @request.json --dry-run
Using body field flags:
  flexera-cli iam msp-customer-v2 bulk-delete --org-id ORG_ID --customer-ids CUSTOMER_IDS --dry-run
Validated illustrative body, when available (review before use):
  flexera-cli cli schema iam msp-customer-v2 bulk-delete --example > request.json
```

### Options

```
      --body string                raw JSON body (inline | @file | @-); overrides body field flags
      --customer-ids int64Slice    customerIds (body); required by API; List of customer IDs to delete; minItems: 1; maxItems: 100; CLI: comma-separated values or repeated flag; illustrative example: [16615217991554857000,6736724084940116000] (default [])
      --dry-run[=true|false]       print the planned operation as JSON and exit without calling the API
  -h, --help[=true|false]          help for bulk-delete
  -i, --interactive[=true|false]   edit inputs in a terminal form, review a plan and approve with typed yes
      --status string              status (query); Optional filter to include only results with this status in the response; enum: ["success","failed"]; illustrative example: "failed"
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

* [flexera-cli iam msp-customer-v2](flexera-cli_iam_msp-customer-v2.md)	 - MSP Customer V2 operations (generated from the unified OpenAPI spec)

