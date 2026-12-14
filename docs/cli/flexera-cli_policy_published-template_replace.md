## flexera-cli policy published-template replace

Update a published template

### Synopsis

Update a published template

Update modifies a published template by replacing it in place for an organization. Updating a published template will not change the
behavior of existing applied policies or policy aggregates. They will continue to run using the version of the template that existed when they were applied.
To update existing applied policies to use the newer version, terminate and reapply.

```
flexera-cli policy published-template replace [flags]
```

### Examples

```
Illustrative only: replace uppercase tokens; provide your own request.json for body input.
  flexera-cli policy published-template replace --org-id ORG_ID --published-template-id PUBLISHED_TEMPLATE_ID --body @request.json
  flexera-cli policy published-template replace --org-id ORG_ID --published-template-id PUBLISHED_TEMPLATE_ID --body @request.json --dry-run
Using body field flags:
  flexera-cli policy published-template replace --org-id ORG_ID --published-template-id PUBLISHED_TEMPLATE_ID --template-ref TEMPLATE_REF --dry-run
Validated illustrative body, when available (review before use):
  flexera-cli cli schema policy published-template replace --example > request.json
```

### Options

```
      --body string                    raw JSON body (inline | @file | @-); overrides body field flags
      --dry-run[=true|false]           print the planned operation as JSON and exit without calling the API
  -h, --help[=true|false]              help for replace
  -i, --interactive[=true|false]       edit inputs in a terminal form, review a plan and approve with typed yes
      --published-template-id string   publishedTemplateId (path, required); The unique identifier for the published template.; required by API; illustrative example: "5b06ead5e0dacc007058c784"
      --template-ref templateRef       templateRef (body); required by API; The templateRef used to specify the policy template to publish to the organization.; illustrative example: "ref:::project/2345:policy:policy-template:5b06ead5e0dacc007058c784"
      --yes[=true|false]               confirm the operation (required for destructive ops)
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

* [flexera-cli policy published-template](flexera-cli_policy_published-template.md)	 - Published Template operations (generated from the unified OpenAPI spec)

