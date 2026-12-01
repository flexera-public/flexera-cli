## flexera-cli fnms system-tasks retrieve

Retrieve async system tasks execution results

### Synopsis

Retrieve async system tasks execution results

Retrieves paginated results from a completed async system tasks execution.

        Each page is a pre-computed chunk stored during job execution. Retrieval does not re-execute the query. It simply fetches the corresponding pre-computed page. The page size and task results are fixed at the values specified
        when the job was initiated and cannot be changed.

        On the first call, you can omit the page parameter or set page=1 to retrieve the first page. For JSON responses, the body includes pagination metadata. For CSV responses, use the Link header to navigate pages; when the Link header is absent, all pages have been retrieved.

        The endpoint streams the response body; clients should read the response body until the stream completes.

        **409 Conflict responses:**
        * **Results not yet ready**: If retrieval is attempted before the job has completed, a 409 Conflict is returned with temporary=true. Poll the status endpoint until the job reaches Completed before retrieving results.

```
flexera-cli fnms system-tasks retrieve [flags]
```

### Examples

```
Illustrative only: replace uppercase tokens; provide your own request.json for body input.
  flexera-cli fnms system-tasks retrieve --org-id ORG_ID --job-id JOB_ID
```

### Options

```
  -h, --help[=true|false]   help for retrieve
      --job-id string       jobId (path, required); The job ID returned from the system-tasks-async call.; required by API; illustrative example: "1758bfa6-bb8f-451c-83c0-9758b25d641a"
      --page int            page (query); Page number to retrieve (1-based). Omit or set to 1 for the first page.; format: int64; API default: 1; illustrative example: 13487558176808653000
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

