## flexera-cli fnms license licenses devices-async start

Initiate an async licensed devices extraction

### Synopsis

Initiate an async licensed devices extraction

Starts an asynchronous extraction of devices associated with a license. Devices are processed in the background and results are partitioned into pages for efficient retrieval.

The limit parameter is fixed at job creation time and defaults to 10000. It cannot be changed after the job has been initiated. No filters are supported.
If an identical extraction is already running, the API returns 409 Conflict with the existing job details.

**Steps:**
* **Step 1:** POST to .../licenses/{licenseId}/devices-async with an optional limit parameter. Returns a jobId and statusUrl.
* **Step 2:** GET {statusUrl} to poll until status is "Completed" or "Errored".
* **Step 3:** Use the retrieveUrl from the completed status response to fetch results. Specify view=index or view=extended on retrieval and use the page parameter for subsequent pages.

```
flexera-cli fnms license licenses devices-async start [flags]
```

### Examples

```
Illustrative only: replace uppercase tokens; provide your own request.json for body input.
  flexera-cli fnms license licenses devices-async start --org-id ORG_ID --license-id LICENSE_ID
  flexera-cli fnms license licenses devices-async start --org-id ORG_ID --license-id LICENSE_ID --dry-run
```

### Options

```
      --dry-run[=true|false]   print the planned operation as JSON and exit without calling the API
  -h, --help[=true|false]      help for start
      --license-id string      licenseId (path, required); Globally unique identifier for the license.; required by API; illustrative example: "794ca625-4230-4c8d-9bfc-3849d9d89857"
      --limit int              limit (query); Number of rows per result page. Defaults to 10000 if not specified. Must be between 5000 and 10000.; format: int64; minimum: 5000; maximum: 10000; API default: 10000; illustrative example: 10000
      --yes[=true|false]       confirm the operation (required for destructive ops)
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

* [flexera-cli fnms license licenses devices-async](flexera-cli_fnms_license_licenses_devices-async.md)	 - devices-async operations

