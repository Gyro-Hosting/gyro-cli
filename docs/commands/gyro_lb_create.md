## gyro lb create

Order a load balancer

### Synopsis

Order a load balancer

Orders and pays from the account balance (same money rules as servers): `"confirm": true`, an `Idempotency-Key` header, `dry_run` for a quote. Ready in about a minute; then add services and targets.

API: POST /cloud/load-balancers (operationId createLoadBalancer, scope cloud_order)

```
gyro lb create [flags]
```

### Options

```
      --cycle string                   cycle
      --data string                    request body as JSON, @file or @- (stdin)
      --dry-run                        show the price quote / request without changing anything
      --end-customer-id int            end_customer_id
      --external-ref string            Your own unique reference for the new service(s) (unique per account, case-sensitive; with quantity > 1 use {n} or -1..-N is appended; 409 external_ref_exists when used; "." and ".." are not allowed)
  -h, --help                           help for create
      --idempotency-key string         idempotency key (automatic for money operations)
      --product-id int                 product_id
      --project-id project_not_found   Optional project for the new service(s) (0 = default project). Checked before the order: unknown id = 404 project_not_found (GyroAPI order endpoints) or 422 `checkout_blocked` with `[project_not_found]` (POST /orders).
      --region string                  region (eu-de-1|eu-de-2|eu-fi-1)
      --set stringArray                extra body field key=value (repeatable)
      --size string                    size (small|medium|large)
```

### Options inherited from parent commands

```
      --account gyro account list   act in another account you are a panel user of (id from gyro account list; "self" = your own; env GYRO_ACCOUNT, profile default: `gyro account use`)
      --api-url string              API base URL (env GYRO_API_URL)
      --debug                       log HTTP requests to stderr (secrets masked)
      --lang string                 message language: tr or en (default from locale)
      --no-color                    disable colours (also NO_COLOR)
      --no-header                   omit the table header
  -o, --output string               output format: table, json, yaml, text
  -p, --profile string              profile to use (env GYRO_PROFILE)
      --query string                JMESPath query applied to the result
  -q, --quiet                       print only ids
      --timeout duration            overall timeout, e.g. 30s, 10m
      --wide                        show all table columns
  -y, --yes                         do not ask for confirmation
```

### SEE ALSO

* [gyro lb](gyro_lb.md)	 - List load balancers

