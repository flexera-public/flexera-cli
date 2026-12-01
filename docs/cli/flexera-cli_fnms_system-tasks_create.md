## flexera-cli fnms system-tasks create

Initiate an async system task execution

### Synopsis

Initiate an async system task execution

Starts an asynchronous execution to retrieve system tasks. The execution is performed in the background, and results are partitioned into pages and stored for efficient retrieval.

        **Benefits and Practical Applications:**
        * **Background Processing:** Large system tasks retrievals are processed asynchronously, avoiding the constraints of synchronous timeouts.<br><br>
        * **Efficient Retrieval:** Results are pre-partitioned into pages, so each retrieval call is fast regardless of total result size.<br><br>
        * **Deduplication:** If an identical execution is already running, the API returns the existing job details (409 Conflict) unless forceNewExecution=true is specified.<br><br>

        **Important:** The request parameters are fixed at job creation time and cannot be changed after the job has been initiated.

        **Steps:**
        * **Step 1:** POST to .../system-tasks-async with the necessary request parameters. Returns a jobId and statusUrl.
        * **Step 2:** GET {statusUrl} to poll until status is "Completed".
        * **Step 3:** Use the retrieveUrl from the completed status response to fetch the first page of results. Navigate to subsequent pages by sending the page query parameter.

```
flexera-cli fnms system-tasks create [flags]
```

### Examples

```
Illustrative only: replace uppercase tokens; provide your own request.json for body input.
  flexera-cli fnms system-tasks create --org-id ORG_ID
  flexera-cli fnms system-tasks create --org-id ORG_ID --dry-run
```

### Options

```
      --all-runs string                    allRuns (query); Filter system tasks to include/exclude all runs; illustrative example: "true"
      --days int                           days (query); Filter system tasks run in the last 'days' days; format: int64; minimum: 1; maximum: 30; API default: 14; illustrative example: 26
      --dry-run[=true|false]               print the planned operation as JSON and exit without calling the API
      --force-new-execution[=true|false]   forceNewExecution (query); Skip deduplication check and force a new execution.; API default: false; illustrative example: false
  -h, --help[=true|false]                  help for create
      --limit int                          limit (query); Number of rows per result page. Defaults to 10000 if not specified. Must be between 5000 and 10000.; format: int64; minimum: 5000; maximum: 10000; API default: 10000; illustrative example: 10000
      --task-status strings                taskStatus (query); Filter system tasks by task status; API default: ["completed","completedWithErrors","failed","inProgress","inProgressWithErrors","pending","scheduled","skipped","started","timedOut","unknown"]; CLI: comma-separated values or repeated flag; items.enum: ["completed","completedWithErrors","failed","inProgress","inProgressWithErrors","pending","scheduled","skipped","started","timedOut","unknown"]; illustrative example: ["completed","failed","inProgress"]
      --task-type strings                  taskType (query); Filter system tasks by task type; API default: ["activeDirectory","businessImport","dataWarehouseExport","discoveryAndInventoryRule","enterpriseGroupOneOff","inventoryImport","oracleGlasArchive","purchaseOrderOneOff","pvuImport... (see cli schema); CLI: comma-separated values or repeated flag; items.enum: ["activeDirectory","businessImport","dataWarehouseExport","discoveryAndInventoryRule","enterpriseGroupOneOff","inventoryImport","oracleGlasArchive","purchaseOrderOneOff","pvuImport... (see cli schema); illustrative example: ["inventoryImport","businessImport","sapImport"]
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

* [flexera-cli fnms system-tasks](flexera-cli_fnms_system-tasks.md)	 - System Tasks operations (generated from the unified OpenAPI spec)

