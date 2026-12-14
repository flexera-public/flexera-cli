## flexera-cli bill-upload operations

POST /optima/orgs/{orgId}/billUploads/{billUploadId}/operations

### Synopsis

POST /optima/orgs/{orgId}/billUploads/{billUploadId}/operations

Performs an operation (i.e. commit or abort) on a bill upload. Committing triggers processing of all uploaded files and replaces that month of data for the bill connect/org; aborting closes the upload and any uploaded files will not be processed.

**Required security scopes for JWTAuth**:
  * `optima:bill_upload:create+optima:bill_connect:create+common:org:own`

```
flexera-cli bill-upload operations [flags]
```

### Examples

```
Illustrative only: replace uppercase tokens; provide your own request.json for body input.
  flexera-cli bill-upload operations --org-id ORG_ID --bill-upload-id BILL_UPLOAD_ID --body @request.json
  flexera-cli bill-upload operations --org-id ORG_ID --bill-upload-id BILL_UPLOAD_ID --body @request.json --dry-run
Using body field flags:
  flexera-cli bill-upload operations --org-id ORG_ID --bill-upload-id BILL_UPLOAD_ID --operation OPERATION --dry-run
Validated illustrative body, when available (review before use):
  flexera-cli cli schema bill-upload operations --example > request.json
```

### Options

```
      --bill-upload-id string      billUploadId (path, required); The identifier of the bill upload; required by API; format: uuid
      --body string                raw JSON body (inline | @file | @-); overrides body field flags
      --dry-run[=true|false]       print the planned operation as JSON and exit without calling the API
  -h, --help[=true|false]          help for operations
  -i, --interactive[=true|false]   edit inputs in a terminal form, review a plan and approve with typed yes
      --operation string           operation (body); required by API; The type of operation to perform on this bill upload, ie commit or abort; enum: ["abort","commit"]; illustrative example: "commit"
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

* [flexera-cli bill-upload](flexera-cli_bill-upload.md)	 - Bill Upload API

