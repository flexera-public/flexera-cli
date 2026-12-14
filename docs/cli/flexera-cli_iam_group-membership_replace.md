## flexera-cli iam group-membership replace

Replace users in a group

### Synopsis

Replace users in a group

Replaces the full user membership set of a group. Any existing users not in userIds are removed.

```
flexera-cli iam group-membership replace [flags]
```

### Examples

```
Illustrative only: replace uppercase tokens; provide your own request.json for body input.
  flexera-cli iam group-membership replace --org-id ORG_ID --group-id GROUP_ID --body @request.json
  flexera-cli iam group-membership replace --org-id ORG_ID --group-id GROUP_ID --body @request.json --dry-run
Using body field flags:
  flexera-cli iam group-membership replace --org-id ORG_ID --group-id GROUP_ID --user-ids USER_IDS --dry-run
Validated illustrative body, when available (review before use):
  flexera-cli cli schema iam group-membership replace --example > request.json
```

### Options

```
      --body string                raw JSON body (inline | @file | @-); overrides body field flags
      --dry-run[=true|false]       print the planned operation as JSON and exit without calling the API
      --group-id int               groupId (path, required); The ID of the Group; required by API; illustrative example: 1234
  -h, --help[=true|false]          help for replace
  -i, --interactive[=true|false]   edit inputs in a terminal form, review a plan and approve with typed yes
      --user-ids int64Slice        userIds (body); required by API; The user IDs; CLI: comma-separated values or repeated flag; illustrative example: [12345,12346] (default [])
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

* [flexera-cli iam group-membership](flexera-cli_iam_group-membership.md)	 - Group Membership operations (generated from the unified OpenAPI spec)

