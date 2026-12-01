## flexera-cli fnms application retrieve

Retrieve async application execution results

### Synopsis

Retrieve async application execution results

Retrieves pre-computed results from a completed async application execution without re-executing the query. The pagination settings are fixed when the job is initiated.

**Pagination:**
Omit page or set page=1 for the first page. For JSON responses, follow nextPage or the Link header to retrieve subsequent pages. For CSV responses, use the Link header. The Link header is absent on the last page.

**Response format:**
Use the Accept header to request application/json (default) or text/csv. JSON responses include values, limit, total and nextPage. CSV responses contain no JSON envelope. Read the response body until the stream completes.

**Job availability:**
Returns 409 Conflict with temporary=true while the job is Created or In progress; poll the status endpoint until Completed. For an Errored job, returns 409 Conflict with temporary=false; check errorMessage on the status endpoint before starting a new extraction.

**Examples:**
* Retrieve page 1: GET /fnms/v1/orgs/12345/installed-applications-async/faddf4d5-e28c-4f96-940d-205c52ed18de/retrieve?page=1
* Retrieve page 2: GET /fnms/v1/orgs/12345/installed-applications-async/faddf4d5-e28c-4f96-940d-205c52ed18de/retrieve?page=2

```
flexera-cli fnms application retrieve [flags]
```

### Examples

```
Illustrative only: replace uppercase tokens; provide your own request.json for body input.
  flexera-cli fnms application retrieve --org-id ORG_ID --job-id JOB_ID
```

### Options

```
  -h, --help[=true|false]   help for retrieve
      --job-id string       jobId (path, required); The job ID returned from the applications async call.; required by API; illustrative example: "faddf4d5-e28c-4f96-940d-205c52ed18de"
      --page int            page (query); Page number to retrieve (1-based). Omit or set to 1 for the first page or when pagination is disabled.; format: int64; minimum: 1; API default: 1; illustrative example: 11983113080045150000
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

* [flexera-cli fnms application](flexera-cli_fnms_application.md)	 - Application operations (generated from the unified OpenAPI spec)

