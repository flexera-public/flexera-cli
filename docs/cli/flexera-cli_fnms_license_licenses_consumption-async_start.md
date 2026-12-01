## flexera-cli fnms license licenses consumption-async start

Initiate an async license consumption extraction

### Synopsis

Initiate an async license consumption extraction

Starts an asynchronous extraction of consumption records for a license.

Use the optional limit query parameter to set the number of records per result page. It defaults to 10000 and must be between 5000 and 10000. The page size is fixed for the lifetime of the job.

If an identical extraction for the same organization, license and limit is already running, returns 409 Conflict with the existing job details. Set forceNewExecution=true to start a new job regardless.

**Workflow:**
* **Step 1 - Start:** POST to .../licenses/{licenseId}/consumption-async with optional limit and forceNewExecution query parameters and no request body. The response includes jobId and statusUrl.
* **Step 2 - Check status:** GET {statusUrl} until status is "Completed" or "Errored". If the job errored, check errorMessage before starting a new extraction.
* **Step 3 - Retrieve results:** When the job is completed, GET the retrieveUrl returned by the status endpoint. See the retrieval endpoint for response views, formats and pagination.

**Example:**
* Start an extraction with 5000 records per page: POST /fnms/v1/orgs/12345/licenses/794ca625-4230-4c8d-9bfc-3849d9d89857/consumption-async?limit=5000

```
flexera-cli fnms license licenses consumption-async start [flags]
```

### Examples

```
Illustrative only: replace uppercase tokens; provide your own request.json for body input.
  flexera-cli fnms license licenses consumption-async start --org-id ORG_ID --license-id LICENSE_ID
  flexera-cli fnms license licenses consumption-async start --org-id ORG_ID --license-id LICENSE_ID --dry-run
```

### Options

```
      --dry-run[=true|false]               print the planned operation as JSON and exit without calling the API
      --force-new-execution[=true|false]   forceNewExecution (query); Skip deduplication check and force a new extraction.; API default: false; illustrative example: false
  -h, --help[=true|false]                  help for start
      --license-id string                  licenseId (path, required); Globally unique identifier for the license.; required by API; illustrative example: "794ca625-4230-4c8d-9bfc-3849d9d89857"
      --limit int                          limit (query); Number of rows per result page. Fixed at job creation time.; format: int64; minimum: 5000; maximum: 10000; API default: 10000; illustrative example: 10000
      --yes[=true|false]                   confirm the operation (required for destructive ops)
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

