## flexera-cli fnms license licenses consumption-async retrieve

Retrieve async license consumption extraction results

### Synopsis

Retrieve async license consumption extraction results

Streams one page of consumption records from a completed extraction. Results are stored in pre-partitioned immutable pages; retrieval does not re-execute the query. The page size is fixed by the limit specified when the job was created.

**Response view:**
Use the optional view query parameter to select index (default) or extended. The view is selected at retrieval time, not when starting the extraction, and changes only the response representation of the stored records. Each page request selects its own view; use the same view across pages for a consistent response shape.

**Pagination:**
Omit page or set page=1 for the first page. For JSON responses, follow nextPage or the Link header to retrieve subsequent pages. For CSV responses, use the Link header. The Link header is absent on the last page.

**Response format:**
Use the Accept header to request application/json (default) or text/csv. JSON responses include values, limit, total and nextPage. CSV responses contain no JSON envelope. Read the response body until the stream completes.

**Job availability:**
Returns 409 Conflict with temporary=true while the job is Created or In progress; poll the status endpoint until Completed. For an Errored job, returns 409 Conflict with temporary=false; check errorMessage on the status endpoint before starting a new extraction.

The job must belong to the organization and license identified in the URL; otherwise returns 404 Not Found.

**Examples:**
* Retrieve page 1 using the default index view: GET /fnms/v1/orgs/12345/licenses/794ca625-4230-4c8d-9bfc-3849d9d89857/consumption-async/a1b2c3d4-e5f6-7890-abcd-ef1234567890/retrieve?page=1
* Retrieve page 1 using the extended view: GET /fnms/v1/orgs/12345/licenses/794ca625-4230-4c8d-9bfc-3849d9d89857/consumption-async/a1b2c3d4-e5f6-7890-abcd-ef1234567890/retrieve?view=extended&page=1
* Retrieve page 2 using the extended view: GET /fnms/v1/orgs/12345/licenses/794ca625-4230-4c8d-9bfc-3849d9d89857/consumption-async/a1b2c3d4-e5f6-7890-abcd-ef1234567890/retrieve?view=extended&page=2

```
flexera-cli fnms license licenses consumption-async retrieve [flags]
```

### Examples

```
Illustrative only: replace uppercase tokens; provide your own request.json for body input.
  flexera-cli fnms license licenses consumption-async retrieve --org-id ORG_ID --license-id LICENSE_ID --job-id JOB_ID
```

### Options

```
  -h, --help[=true|false]   help for retrieve
      --job-id string       jobId (path, required); The job ID returned from the consumption-async request.; required by API; illustrative example: "a1b2c3d4-e5f6-7890-abcd-ef1234567890"
      --license-id string   licenseId (path, required); Globally unique identifier for the license.; required by API; illustrative example: "794ca625-4230-4c8d-9bfc-3849d9d89857"
      --page int            page (query); Page number to retrieve (1-based).; format: int64; minimum: 1; API default: 1; illustrative example: 5693585432322380000
      --view string         view (query); Response view for this page. Defaults to index.; enum: ["index","extended"]; API default: "index"; illustrative example: "extended"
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

* [flexera-cli fnms license licenses consumption-async](flexera-cli_fnms_license_licenses_consumption-async.md)	 - consumption-async operations

