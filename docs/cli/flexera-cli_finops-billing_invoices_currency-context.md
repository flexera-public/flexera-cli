## flexera-cli finops-billing invoices currency-context

Resolve invoice currency context

### Synopsis

Resolve invoice currency context

Returns the L2 and L1 configured base currencies and the distinct source currencies detected from invoice cost data for each selected customer. Detection uses the same date range, period type, cost metric and filter as invoice generation. This endpoint does not resolve exchange rates, convert costs or change customer configuration.

```
flexera-cli finops-billing invoices currency-context [flags]
```

### Examples

```
Illustrative only: replace uppercase tokens; provide your own request.json for body input.
  flexera-cli finops-billing invoices currency-context --org-id ORG_ID --body @request.json
  flexera-cli finops-billing invoices currency-context --org-id ORG_ID --body @request.json --dry-run
Validated illustrative body, when available (review before use):
  flexera-cli cli schema finops-billing invoices currency-context --example > request.json
```

### Options

```
      --body string                raw JSON body (inline | @file | @-); overrides body field flags
      --cost-metric string         costMetric (body); required by API; Invoice cost metric.; enum: ["billedCost","effectiveCost","modifiedBilledCost","modifiedEffectiveCost"]; illustrative example: "effectiveCost"
      --dry-run[=true|false]       print the planned operation as JSON and exit without calling the API
      --end-date string            endDate (body); required by API; Invoice range end date.; format: date; illustrative example: "2008-05-18"
  -h, --help[=true|false]          help for currency-context
  -i, --interactive[=true|false]   edit inputs in a terminal form, review a plan and approve with typed yes
      --period-type string         periodType (body); required by API; Invoice period type.; enum: ["chargePeriod","billPeriod","billingPeriod"]; illustrative example: "chargePeriod"
      --start-date string          startDate (body); required by API; Invoice range start date.; format: date; illustrative example: "2002-10-08"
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

* [flexera-cli finops-billing invoices](flexera-cli_finops-billing_invoices.md)	 - Invoices operations (generated from the unified OpenAPI spec)

