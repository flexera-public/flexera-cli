## flexera-cli fnms license licenses-async start

Initiate an async license execution

### Synopsis

Initiate an async license execution

Starts an asynchronous execution to list software licenses for an organization. Licenses are processed in the background, and optionally results can be partitioned into pages for retrieval.

The optional filter parameter supports filtering by typeCategory (user, device, or processor). All optional parameters are supplied in the query string; no request body is required.

**Pagination:** Pagination is optional. Omit limit to retrieve all matching licenses in a single streamed response without pagination. To enable pagination, specify limit between 5000 and 10000 to set the number of licenses per result page. The filter and pagination settings are fixed when the job is initiated and cannot be changed during retrieval.

**Deduplication:** If a matching license execution is already running, the API returns 409 Conflict with the existing job details. Set forceNewExecution=true to skip this check and start a new execution.

**Steps:**
* **Step 1:** POST to /fnms/v1/orgs/{orgId}/licenses-async with optional filter, limit, and forceNewExecution parameters. A successful request returns 202 Accepted with a jobId and statusUrl.
* **Step 2:** GET the statusUrl to poll until status is "Completed" or "Errored". If the job fails, check errorMessage for details.
* **Step 3:** When completed, use retrieveUrl from the status response to fetch results. If pagination was enabled, use nextPage in JSON responses or the Link header to retrieve subsequent pages.

```
flexera-cli fnms license licenses-async start [flags]
```

### Examples

```
Illustrative only: replace uppercase tokens; provide your own request.json for body input.
  flexera-cli fnms license licenses-async start --org-id ORG_ID
  flexera-cli fnms license licenses-async start --org-id ORG_ID --dry-run
```

### Options

```
      --dry-run[=true|false]               print the planned operation as JSON and exit without calling the API
      --filter string                      filter (query); Optional filter for filtering list of licenses returned. The following filters are supported: | Filter | Description | Allowed Operator | Behavior | Example | | --- | ---| --- | --- | --- | | typeCategory | Filters on the type categories of licenses (user, device, processor) | eq | Equal - The attribute and operator values must be identical for a match. | ty... (see cli schema); minLength: 1; illustrative example: "(typeCategory eq 'processor')"
      --force-new-execution[=true|false]   forceNewExecution (query); Skip deduplication check and force a new execution.; API default: false; illustrative example: false
  -h, --help[=true|false]                  help for start
      --limit int                          limit (query); Optional number of rows per result page. Omit to disable pagination and retrieve all matching licenses in a single streamed response. When specified, must be between 5000 and 10000.; format: int64; minimum: 5000; maximum: 10000; illustrative example: 10000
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

* [flexera-cli fnms license licenses-async](flexera-cli_fnms_license_licenses-async.md)	 - licenses-async operations

