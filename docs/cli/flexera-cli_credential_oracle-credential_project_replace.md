## flexera-cli credential oracle-credential project replace

Create a Credential

### Synopsis

Create a Credential

Create a Credential that uses the 'Oracle' scheme.

```
flexera-cli credential oracle-credential project replace [flags]
```

### Examples

```
Illustrative only: replace uppercase tokens; provide your own request.json for body input.
  flexera-cli credential oracle-credential project replace --project-id PROJECT_ID --id ID --body @request.json
  flexera-cli credential oracle-credential project replace --project-id PROJECT_ID --id ID --body @request.json --dry-run
Using body field flags:
  flexera-cli credential oracle-credential project replace --project-id PROJECT_ID --id ID --fingerprint FINGERPRINT --name NAME --private-key PRIVATE_KEY --tenancy-ocid TENANCY_OCID --user-ocid USER_OCID --dry-run
Validated illustrative body, when available (review before use):
  flexera-cli cli schema credential oracle-credential project replace --example > request.json
```

### Options

```
      --body string                raw JSON body (inline | @file | @-); overrides body field flags
      --description string         description (body); Credentials description; illustrative example: "The AWS Oregon region (us-west-2) development credentials."
      --dry-run[=true|false]       print the planned operation as JSON and exit without calling the API
      --fingerprint string         fingerprint (body); required by API; Fingerprint for the public key that is associated with the user OCID; pattern: "^[0-9a-f]{2}(:[0-9a-f]{2}){15}$"; illustrative example: "00:11:22:33:44:55:66:77:88:99:aa:bb:cc:dd:ee:ff"
  -h, --help[=true|false]          help for replace
      --id string                  id (path, required); Credentials id; required by API; pattern: "^[_a-zA-Z0-9][-_a-zA-Z0-9]{0,127}$"; illustrative example: "abcdefghij-123456790"
  -i, --interactive[=true|false]   edit inputs in a terminal form, review a plan and approve with typed yes
      --name string                name (body); required by API; Credentials name used in UI; illustrative example: "Development Credentials"
      --password string            password (body); Password used to decrypt the private key only if it is encrypted
      --private-key string         privateKey (body); required by API; Private Key in PEM format
      --project-id int             projectId (path, required); Identifies the Project that owns the Credential.; required by API; format: int64; minimum: 1; illustrative example: 2345
      --tenancy-ocid string        tenancyOcid (body); required by API; OCID of your tenancy; pattern: "^ocid1\\.tenancy\\."; illustrative example: "ocid1.tenancy.oc1..tttttttttttt9999999999999999mmmmmmmmmmmmmmmm4444444444444444"
      --user-ocid string           userOcid (body); required by API; OCID of the user calling the API; pattern: "^ocid1\\.user\\."; illustrative example: "ocid1.user.oc1..uuuuuuuuuuuuuuuuu7777777777777wwwwwwwwwwwww33333333333333333"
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

* [flexera-cli credential oracle-credential project](flexera-cli_credential_oracle-credential_project.md)	 - project operations

