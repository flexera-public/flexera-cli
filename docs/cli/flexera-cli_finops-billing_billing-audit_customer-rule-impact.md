## flexera-cli finops-billing billing-audit customer-rule-impact

Show customers affected by rules

### Synopsis

Show customers affected by rules

Returns a mapping of rules to the child organizations they have actually impacted.

```
flexera-cli finops-billing billing-audit customer-rule-impact [flags]
```

### Examples

```
Illustrative only: replace uppercase tokens; provide your own request.json for body input.
  flexera-cli finops-billing billing-audit customer-rule-impact --org-id ORG_ID
```

### Options

```
      --filter string       filter (query); Filter on ruleId or billMonth using eq, in, co, nc, lt, le, ge, gt, and logical and/or.; illustrative example: "billMonth ge '202601'"
  -h, --help[=true|false]   help for customer-rule-impact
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

* [flexera-cli finops-billing billing-audit](flexera-cli_finops-billing_billing-audit.md)	 - Billing Audit operations (generated from the unified OpenAPI spec)

