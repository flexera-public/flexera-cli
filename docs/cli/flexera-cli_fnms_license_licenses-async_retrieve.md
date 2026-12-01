## flexera-cli fnms license licenses-async retrieve

Retrieve async license execution results

### Synopsis

Retrieve async license execution results

Retrieves pre-computed results from a completed async license execution without re-executing the query. The filter and pagination settings are fixed when the job is initiated. The optional view parameter selects the license properties returned and defaults to the index view.

**Response view:**
Use the optional view query parameter to select index (default) or extended. The view is selected at retrieval time, not when starting the extraction, and changes only the response representation of the stored records. Each page request selects its own view; use the same view across pages for a consistent response shape.

**Pagination:**
Omit page or set page=1 for the first page. For JSON responses, follow nextPage or the Link header to retrieve subsequent pages. For CSV responses, use the Link header. The Link header is absent on the last page.

**Response format:**
Use the Accept header to request application/json (default) or text/csv. JSON responses include values, limit, total and nextPage. CSV responses contain no JSON envelope. Read the response body until the stream completes.

**Job availability:**
Returns 409 Conflict with temporary=true while the job is Created or In progress; poll the status endpoint until Completed. For an Errored job, returns 409 Conflict with temporary=false; check errorMessage on the status endpoint before starting a new extraction.

**Examples:**
* Retrieve page 1 using the default index view: GET /fnms/v1/orgs/12345/licenses-async/6f689130-2bf1-47b2-8be2-7d05307c63c4/retrieve?page=1
* Retrieve page 1 using the extended view: GET /fnms/v1/orgs/12345/licenses-async/6f689130-2bf1-47b2-8be2-7d05307c63c4/retrieve?view=extended&page=1
* Retrieve page 2 using the extended view: GET /fnms/v1/orgs/12345/licenses-async/6f689130-2bf1-47b2-8be2-7d05307c63c4/retrieve?view=extended&page=2

```
flexera-cli fnms license licenses-async retrieve [flags]
```

### Examples

```
Illustrative only: replace uppercase tokens; provide your own request.json for body input.
  flexera-cli fnms license licenses-async retrieve --org-id ORG_ID --job-id JOB_ID
```

### Options

```
  -h, --help[=true|false]   help for retrieve
      --job-id string       jobId (path, required); The job ID returned from the licenses-async call.; required by API; illustrative example: "a1b2c3d4-e5f6-7890-abcd-ef1234567890"
      --page int            page (query); Page number to retrieve (1-based). Omit or set to 1 for the first page or when pagination is disabled.; format: int64; minimum: 1; API default: 1; illustrative example: 18251767752719763000
      --view string         view (query); Optional view used to render list of licenses; enum: ["index","extended"]; API default: "index"; illustrative example: "extended"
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

* [flexera-cli fnms license licenses-async](flexera-cli_fnms_license_licenses-async.md)	 - licenses-async operations

