## flexera-cli finops-onboarding bill-connect aws iam-role create

Creates an AWS bill connect using the IAM Role-based authorization method

### Synopsis

Creates an AWS bill connect using the IAM Role-based authorization method

Creates an AWS bill connect using the IAM Role-based authorization method, users should set up
            cross-account roles which allows to grant Flexera access to their account in a defined and constrained way.

See here to set up
[cross-account roles](https://docs.flexera.com/flexera/EN/Administration/BillConnectConfigsAWS.htm#cloudsettings_2940581292_1190117)

```
flexera-cli finops-onboarding bill-connect aws iam-role create [flags]
```

### Examples

```
Illustrative only: replace uppercase tokens; provide your own request.json for body input.
  flexera-cli finops-onboarding bill-connect aws iam-role create --org-id ORG_ID --body @request.json
  flexera-cli finops-onboarding bill-connect aws iam-role create --org-id ORG_ID --body @request.json --dry-run
Using body field flags:
  flexera-cli finops-onboarding bill-connect aws iam-role create --org-id ORG_ID --bill-account-id BILL_ACCOUNT_ID --bucket-name BUCKET_NAME --bucket-path BUCKET_PATH --sts-role-arn STS_ROLE_ARN --sts-role-session-name STS_ROLE_SESSION_NAME --dry-run
Validated illustrative body, when available (review before use):
  flexera-cli cli schema finops-onboarding bill-connect aws iam-role create --example > request.json
```

### Options

```
      --bill-account-id string                   billAccountId (body); required by API; Aws account ID of the billing account; minLength: 1; illustrative example: "123456789012"
      --body string                              raw JSON body (inline | @file | @-); overrides body field flags
      --bucket-name string                       bucketName (body); required by API; Name of the S3 bucket where bill files are saved; minLength: 1; illustrative example: "bills-bucket"
      --bucket-path string                       bucketPath (body); required by API; Path to the bill files from the AWS S3 bucket root; minLength: 1; illustrative example: "billing/path/"
      --dry-run[=true|false]                     print the planned operation as JSON and exit without calling the API
      --effective-from string                    effectiveFrom (body); The earliest billing month (UTC) from which to start processing data, formatted YYYY-MM. If omitted when creating an AWS bill connect, the current UTC month is used. If omitted when updating, the existing value is unchanged.; pattern: "^20[\\d]{2}-((0[1-9])|(1[012]))$"; illustrative example: "2025-10"
  -h, --help[=true|false]                        help for create
  -i, --interactive[=true|false]                 edit inputs in a terminal form, review a plan and approve with typed yes
      --sts-external-id string                   stsExternalId (body); Unique identifier used when assuming a role in the customers account. This defaults to the customers org_id; minLength: 2; maxLength: 1224; pattern: "^[^ ]+$"; illustrative example: "abcdef1234567890"
      --sts-inventory-external-id string         stsInventoryExternalId (body); Unique identifier used when assuming the inventory role. Only allowed when stsInventoryRoleArn is provided. This defaults to the customer's orgId.; minLength: 2; maxLength: 1224; pattern: "^[^ ]+$"; illustrative example: "abcdef1234567890"
      --sts-inventory-role-arn string            stsInventoryRoleArn (body); Optional Amazon Resource Name (ARN) of the IAM role used for AWS inventory APIs (Organizations, Reserved Instances, Savings Plans). The role account must match billAccountId, and this should only be provided when stsRoleArn is in a different account than billAccountId.; illustrative example: "arn:aws:iam::123456789012:role/inventory_access_role"
      --sts-inventory-role-session-name string   stsInventoryRoleSessionName (body); Identifier for the assumed inventory sts role session. Only allowed when stsInventoryRoleArn is provided. This will default to flexera-finops if not supplied.; illustrative example: "flexera-finops"
      --sts-role-arn string                      stsRoleArn (body); required by API; Amazon Resource Name (ARN) of the assumed sts role; minLength: 1; illustrative example: "arn:aws:iam::210987654321:role/bill_access_role"
      --sts-role-session-name string             stsRoleSessionName (body); required by API; Identifier for the assumed sts role session, this will default to flexera-finops if not supplied; illustrative example: "flexera-finops"
      --yes[=true|false]                         confirm the operation (required for destructive ops)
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

* [flexera-cli finops-onboarding bill-connect aws iam-role](flexera-cli_finops-onboarding_bill-connect_aws_iam-role.md)	 - iam-role operations

