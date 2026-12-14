## flexera-cli risk regulatory-compliance failed-asset

Regulatory Compliance Failed Assets

### Synopsis

Regulatory Compliance Failed Assets

Returns a paginated list of failed assets for a specific rule.

```
flexera-cli risk regulatory-compliance failed-asset [flags]
```

### Examples

```
Illustrative only: replace uppercase tokens; provide your own request.json for body input.
  flexera-cli risk regulatory-compliance failed-asset --org-id ORG_ID --body @request.json
Using body field flags:
  flexera-cli risk regulatory-compliance failed-asset --org-id ORG_ID --rule-name RULE_NAME
Validated illustrative body, when available (review before use):
  flexera-cli cli schema risk regulatory-compliance failed-asset --example > request.json
```

### Options

```
      --body string               raw JSON body (inline | @file | @-); overrides body field flags
      --body-skip-token string    skipToken (body); Cursor for pagination
  -h, --help[=true|false]         help for failed-asset
      --page-size int             pageSize (body); Number of items to fetch; minimum: 1; maximum: 1000; API default: 500
      --query-skip-token string   skipToken (query); Cursor for pagination (query param overrides body)
      --rule-name string          ruleName (body); required by API; Rule name to filter failed assets
      --show-suppressed string    showSuppressed (body); 'true', 'false', or omit for all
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

* [flexera-cli risk regulatory-compliance](flexera-cli_risk_regulatory-compliance.md)	 - regulatory-compliance operations (generated from the unified OpenAPI spec)

