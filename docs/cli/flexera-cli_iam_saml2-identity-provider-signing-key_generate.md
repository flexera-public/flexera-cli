## flexera-cli iam saml2-identity-provider-signing-key generate

Generate a new signing key

### Synopsis

Generate a new signing key

Generate a new signing key for the IdP to use when signing as part of key rotation.
The IdP additionally needs to be updated to make the new signing key active.

```
flexera-cli iam saml2-identity-provider-signing-key generate [flags]
```

### Examples

```
Illustrative only: replace uppercase tokens; provide your own request.json for body input.
  flexera-cli iam saml2-identity-provider-signing-key generate --org-id ORG_ID --identity-provider-id IDENTITY_PROVIDER_ID --body @request.json
  flexera-cli iam saml2-identity-provider-signing-key generate --org-id ORG_ID --identity-provider-id IDENTITY_PROVIDER_ID --body @request.json --dry-run
Using body field flags:
  flexera-cli iam saml2-identity-provider-signing-key generate --org-id ORG_ID --identity-provider-id IDENTITY_PROVIDER_ID --validity-years VALIDITY_YEARS --dry-run
Validated illustrative body, when available (review before use):
  flexera-cli cli schema iam saml2-identity-provider-signing-key generate --example > request.json
```

### Options

```
      --body string                   raw JSON body (inline | @file | @-); overrides body field flags
      --dry-run[=true|false]          print the planned operation as JSON and exit without calling the API
  -h, --help[=true|false]             help for generate
      --identity-provider-id string   identityProviderId (path, required); ID for the identity provider; required by API; pattern: "^[0-9a-fA-F]{24}$"; illustrative example: "1111aaaa2222bbbb3333cccc"
  -i, --interactive[=true|false]      edit inputs in a terminal form, review a plan and approve with typed yes
      --validity-years int            validityYears (body); required by API; Years that key will be valid; minimum: 2; maximum: 10; API default: 2; illustrative example: 7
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

* [flexera-cli iam saml2-identity-provider-signing-key](flexera-cli_iam_saml2-identity-provider-signing-key.md)	 - SAML2 Identity Provider Signing Key operations (generated from the unified OpenAPI spec)

