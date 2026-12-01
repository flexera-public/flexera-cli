## flexera-cli fnms system-tasks status

Get async system tasks execution status

### Synopsis

Get async system tasks execution status

Returns the current status of an async system tasks execution. Poll this endpoint until the status is "Completed", or "Errored"".

        When the job completed successfully, the response includes total, totalPages, and a retrieveUrl to start fetching results.

        **Job Status Reference:**
        * **Created**: The job has been accepted and is queued for processing.
        * **In progress**: The execution is actively running.
        * **Completed**: The execution finished successfully. Results are available via the retrieveUrl.
        * **Errored**: The execution failed due to a non-recoverable error. See errorMessage for details.

```
flexera-cli fnms system-tasks status [flags]
```

### Examples

```
Illustrative only: replace uppercase tokens; provide your own request.json for body input.
  flexera-cli fnms system-tasks status --org-id ORG_ID --job-id JOB_ID
```

### Options

```
  -h, --help[=true|false]   help for status
      --job-id string       jobId (path, required); The job ID returned from the system-tasks-async call.; required by API; illustrative example: "1758bfa6-bb8f-451c-83c0-9758b25d641a"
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

