## flexera-cli finops-customizations report-subscriptions-status update

Update report subscription status

### Synopsis

Update report subscription status

Updates a report subscription's global enabled flag or the authenticated user's personal notification preference.
This method requires the scheduled report update privilege, the same privilege used by the report subscription configuration update method. Before applying any action, the service must check that the subscription is visible to the caller under the same rules as the list endpoint: callers can see all shared subscriptions and their own private subscriptions; organization administrators (org_owner) can also see all private subscriptions in the organization.
- Callers without the org_owner role can "pause" or "resume" subscriptions they own and "mute" or "unmute" shared subscriptions they do not own. Recipient membership is not required.
- Organization administrators (org_owner) can perform all four actions on shared subscriptions but only "pause" or "resume" on private subscriptions in the organization.
"Pause" and "resume" affect all recipients. "Mute" and "unmute" change only the authenticated user's preference, including for organization administrators, and do not modify the recipient list.
A missing or non-visible subscription returns 404 Not Found. An action not allowed on a visible subscription returns 403 Forbidden. A successful response returns the full subscription and must apply the same field-level read restrictions as the subscription read endpoints.
Unmuting does not enable a paused subscription; resuming preserves personal mutes.

```
flexera-cli finops-customizations report-subscriptions-status update [flags]
```

### Examples

```
Illustrative only: replace uppercase tokens; provide your own request.json for body input.
  flexera-cli finops-customizations report-subscriptions-status update --org-id ORG_ID --id ID --body @request.json
  flexera-cli finops-customizations report-subscriptions-status update --org-id ORG_ID --id ID --body @request.json --dry-run
Using body field flags:
  flexera-cli finops-customizations report-subscriptions-status update --org-id ORG_ID --id ID --action ACTION --dry-run
Validated illustrative body, when available (review before use):
  flexera-cli cli schema finops-customizations report-subscriptions-status update --example > request.json
```

### Options

```
      --action string              action (body); required by API; Action to apply to the report subscription.; enum: ["pause","resume","mute","unmute"]; illustrative example: "mute"
      --body string                raw JSON body (inline | @file | @-); overrides body field flags
      --dry-run[=true|false]       print the planned operation as JSON and exit without calling the API
  -h, --help[=true|false]          help for update
      --id string                  id (path, required); UUID of the report subscription.; required by API; format: uuid; illustrative example: "550e8400-e29b-41d4-a716-446655440000"
  -i, --interactive[=true|false]   edit inputs in a terminal form, review a plan and approve with typed yes
      --yes[=true|false]           confirm the operation (required for destructive ops)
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

* [flexera-cli finops-customizations report-subscriptions-status](flexera-cli_finops-customizations_report-subscriptions-status.md)	 - Report Subscriptions Status operations (generated from the unified OpenAPI spec)

