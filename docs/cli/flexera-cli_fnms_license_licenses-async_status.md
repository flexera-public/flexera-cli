## flexera-cli fnms license licenses-async status

Get async license execution status

### Synopsis

Get async license execution status

Returns the status of an async license execution. Poll until status is "Completed" or "Errored". When completed, total and retrieveUrl are available. Pagination fields are present only if pagination was enabled at job creation. If the job failed, check errorMessage for details.

```
flexera-cli fnms license licenses-async status [flags]
```

### Examples

```
Illustrative only: replace uppercase tokens; provide your own request.json for body input.
  flexera-cli fnms license licenses-async status --org-id ORG_ID --job-id JOB_ID
```

### Options

```
  -h, --help[=true|false]   help for status
      --job-id string       jobId (path, required); The job ID returned from the licenses-async call.; required by API; illustrative example: "a1b2c3d4-e5f6-7890-abcd-ef1234567890"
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

