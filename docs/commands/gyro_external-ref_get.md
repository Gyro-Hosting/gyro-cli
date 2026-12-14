## gyro external-ref get

Find the service by its external_ref

### Synopsis

Find the service by its external_ref

Returns the service that has this exact external_ref value (case-sensitive). 404 external_ref_not_found; 422 invalid_external_ref. A reference that contains `:` cannot be used on this path (the request does not reach the API): use GET /cloud/services?external_ref=<ref> (URL-encoded) for it.

API: GET /cloud/external-refs/{ref} (operationId findByExternalRef, scope services_read)

```
gyro external-ref get <REF> [flags]
```

### Options

```
  -h, --help   help for get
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

* [gyro external-ref](gyro_external-ref.md)	 - Find the service by its external_ref

