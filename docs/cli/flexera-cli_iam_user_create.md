## flexera-cli iam user create

Create and affiliate a user to an org

### Synopsis

Create and affiliate a user to an org

Creates and affiliates a user to an org. The user's email domain must match a verified domain in the organization's Identity Providers.
If the user already exists, they are affiliated with the organization. Only user's email is required.
If the user does not exist, a new user is created and affiliated to the organization. In this case, User's email, first name and last name are required.

```
flexera-cli iam user create [flags]
```

### Examples

```
Illustrative only: replace uppercase tokens; provide your own request.json for body input.
  flexera-cli iam user create --org-id ORG_ID --body @request.json
  flexera-cli iam user create --org-id ORG_ID --body @request.json --dry-run
Using body field flags:
  flexera-cli iam user create --org-id ORG_ID --email EMAIL --dry-run
Validated illustrative body, when available (review before use):
  flexera-cli cli schema iam user create --example > request.json
```

### Options

```
      --body string                raw JSON body (inline | @file | @-); overrides body field flags
      --dry-run[=true|false]       print the planned operation as JSON and exit without calling the API
      --email string               email (body); required by API; Email address of the user; pattern: "^[a-zA-Z0-9!#$%\u0026'*+/=?^_.`{|}~-]+@(?:[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?\\.)+[a-zA-Z0-9][a-zA-Z0-9-]{0,61}[a-zA-Z0-9]$"; illustrative example: "someone@SomeWhere.com"
      --first-name string          first_name (body); First name of the user; illustrative example: "Jane"
  -h, --help[=true|false]          help for create
  -i, --interactive[=true|false]   edit inputs in a terminal form, review a plan and approve with typed yes
      --last-name string           last_name (body); Last name of the user; illustrative example: "Smith"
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

* [flexera-cli iam user](flexera-cli_iam_user.md)	 - User operations (generated from the unified OpenAPI spec)

