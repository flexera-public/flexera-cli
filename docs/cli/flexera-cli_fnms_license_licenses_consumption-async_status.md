## flexera-cli fnms license licenses consumption-async status

Get async license consumption extraction status

### Synopsis

Get async license consumption extraction status

Returns the current status of an async license consumption extraction job. Poll until status is "Completed" or "Errored".

**Job statuses:**
* **Created**: The extraction is queued for processing.
* **In progress**: The extraction is actively running.
* **Completed**: Results are available via retrieveUrl; total and totalPages are available.
* **Errored**: The extraction failed. See errorMessage and initiate a new extraction to try again.

The job must belong to the organization and license identified in the URL; otherwise returns 404 Not Found.

```
flexera-cli fnms license licenses consumption-async status [flags]
```

### Examples

```
Illustrative only: replace uppercase tokens; provide your own request.json for body input.
  flexera-cli fnms license licenses consumption-async status --org-id ORG_ID --license-id LICENSE_ID --job-id JOB_ID
```

### Options

```
  -h, --help[=true|false]   help for status
      --job-id string       jobId (path, required); The job ID returned from the consumption-async request.; required by API; illustrative example: "a1b2c3d4-e5f6-7890-abcd-ef1234567890"
      --license-id string   licenseId (path, required); Globally unique identifier for the license.; required by API; illustrative example: "794ca625-4230-4c8d-9bfc-3849d9d89857"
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

