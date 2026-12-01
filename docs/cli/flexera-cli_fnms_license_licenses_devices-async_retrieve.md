## flexera-cli fnms license licenses devices-async retrieve

Retrieve async licensed devices extraction results

### Synopsis

Retrieve async licensed devices extraction results

Retrieves paginated results from a completed async licensed devices extraction.

Each page is pre-computed during extraction. Retrieval does not re-execute the query, and the page size is fixed at the limit specified when the job was initiated.
The view parameter controls the device details returned: index is the default, and extended includes additional device and application details. No filters are supported.

Omit page or set page=1 to retrieve the first page. For JSON responses, the body includes pagination metadata. For CSV responses, use the Link header to navigate pages; when the Link header is absent, all pages have been retrieved. Pagination URLs preserve the selected view.
This endpoint streams the response body; clients should read until the stream completes.

Retrieval before the job is completed returns 409 Conflict. Poll the status endpoint until the status is "Completed". If the job is "Errored", initiate a new extraction.

```
flexera-cli fnms license licenses devices-async retrieve [flags]
```

### Examples

```
Illustrative only: replace uppercase tokens; provide your own request.json for body input.
  flexera-cli fnms license licenses devices-async retrieve --org-id ORG_ID --license-id LICENSE_ID --job-id JOB_ID
```

### Options

```
  -h, --help[=true|false]   help for retrieve
      --job-id string       jobId (path, required); The job ID returned from the devices-async call.; required by API; illustrative example: "a1b2c3d4-e5f6-7890-abcd-ef1234567890"
      --license-id string   licenseId (path, required); Globally unique identifier for the license.; required by API; illustrative example: "794ca625-4230-4c8d-9bfc-3849d9d89857"
      --page int            page (query); Page number to retrieve (1-based). Omit or set to 1 for the first page.; format: int64; minimum: 1; API default: 1; illustrative example: 1260771128520031000
      --view string         view (query); Optional view used to render list devices associated with the license; enum: ["index","extended"]; API default: "index"; illustrative example: "extended"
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

