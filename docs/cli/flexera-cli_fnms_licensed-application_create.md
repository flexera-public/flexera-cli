## flexera-cli fnms licensed-application create

Initiate an async licensed applications extraction

### Synopsis

Initiate an async licensed applications extraction

Async version of the licensed applications index endpoint. Starts an asynchronous extraction of all licensed applications in the organization, optionally filtered by status. The extraction is executed in the background, and results are partitioned into pages and stored for later retrieval.

**Benefits and Practical Applications:**
* **Background Processing:** Large licensed application datasets are processed in the background instead of within a single synchronous request.<br><br>
* **Paged Retrieval:** Results are pre-partitioned into pages, so retrieval does not re-execute the query.<br><br>

**Important:**
* The limit parameter is fixed at job creation time and defaults to 10000 if not specified. Results are pre-partitioned into immutable pages in the background based on that limit value. It cannot be changed after the job has been initiated.
* If an identical extraction is already running, a new job is not created. Instead, a 409 Conflict is returned with the existing job details. Set forceNewExecution=true to start a new job regardless.

**Steps:**
* **Step 1:** POST to .../licensed-applications-async with optional status, limit and forceNewExecution parameters. Returns a jobId and statusUrl.
* **Step 2:** GET {statusUrl} to poll until status is "Completed".
* **Step 3:** Use the retrieveUrl from the completed status response to fetch the first page of results. Navigate to subsequent pages by sending the page query parameter.

```
flexera-cli fnms licensed-application create [flags]
```

### Examples

```
Illustrative only: replace uppercase tokens; provide your own request.json for body input.
  flexera-cli fnms licensed-application create --org-id ORG_ID
  flexera-cli fnms licensed-application create --org-id ORG_ID --dry-run
```

### Options

```
      --dry-run[=true|false]               print the planned operation as JSON and exit without calling the API
      --force-new-execution[=true|false]   forceNewExecution (query); Skip deduplication check and force a new execution.; API default: false; illustrative example: true
  -h, --help[=true|false]                  help for create
      --limit int                          limit (query); Number of rows per result page. Defaults to 10000 if not specified. Must be between 5000 and 10000.; format: int64; minimum: 5000; maximum: 10000; API default: 10000; illustrative example: 10000
      --status string                      status (query); Filter licensed applications by status; enum: ["Unmanaged","Authorized","Unauthorized","Ignored","Inactive","Deferred"]; illustrative example: "Unmanaged"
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

* [flexera-cli fnms licensed-application](flexera-cli_fnms_licensed-application.md)	 - Licensed Application operations (generated from the unified OpenAPI spec)

