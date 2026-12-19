## gyro s3 connect get

GET connect (GyroDepolama)

### Synopsis

GET connect (GyroDepolama)

Typed shortcut of the generic bridge: tool `connect`. Body fields are the tool's own fields. White-label reseller accounts: `endpoint` is `https://tr1.s3-tr.com` (Protected Storage: `https://tr1-k.s3-tr.com`), region `tr-ist-1`, path-style only, `vhost_url` empty; static websites use `<label>.web.s3-tr.com` / `<label>.kweb.s3-tr.com`.

API: GET /cloud/storage/{id}/connect (operationId typed_get_storage__id__connect, scope services_read)

```
gyro s3 connect get <ID> [flags]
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

* [gyro s3 connect](gyro_s3_connect.md)	 - GET connect (GyroDepolama)

