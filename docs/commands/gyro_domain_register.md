## gyro domain register

Register domain

### Synopsis

Register domain

Register domain. Domain operations run against the registrar module of the domain. **Spends money / creates an invoice.** Money rules apply (AK-40): `"confirm": true` in the body, an `Idempotency-Key` header, account balance only (no stored card), daily limit of paid API operations per account (default 50, operator can override per account/reseller, resets 00:00 Europe/Istanbul); violations answer 422 with `[confirm_required]`, `[idempotency_key_required]`, `[balance_only]` or `[daily_limit]` in the message. Core WISECP client endpoint (Turkish reference: https://dev.wisecp.com/tr/alan-adi-edinme). <!-- 2.48.0 order refs -->**external_ref (2.48.0):** the new domain service gets the reference; the answer adds `external_refs`, `external_ref` and `external_ref_status` (assigned | unassigned).

API: POST /domains/register (operationId coreRegisterDomain, scope Domains/RegisterDomain)

```
gyro domain register [flags]
```

### Options

```
      --accept-premium           Özel fiyatlı adın fiyatını kabul. Böyle bir adda zorunludur.
      --addons string            Birlikte alınacak ek hizmetler. Alan adı yönetimi, kayıt gizliliği ve yönlendirme; yalnız uzantı sunuyorsa.
      --auth-code string         auth_code
      --billing-profile-id int   Fatura profilinin numarası.
      --card-id string           card_id
      --contacts string          Rol bazında kişiler. Her rol ya kayıtlı bir profil numarası ya da satır içi bir kişi taşır ve o rol için profili ezer. (JSON)
      --coupons string           Kupon kodları.
      --data string              request body as JSON, @file or @- (stdin)
      --domain string            Tam alan adı.
      --dry-run                  show the price quote / request without changing anything
      --external-ref string      Your own unique reference for the new service(s) (unique per account, case-sensitive; with quantity > 1 use {n} or -1..-N is appended; 409 external_ref_exists when used; "." and ".." are not allowed)
  -h, --help                     help for register
      --idempotency-key string   idempotency key (automatic for money operations)
      --method string            method
      --nameservers string       Ad sunucuları. İkiden dörde; verilmezse hesabın varsayılanları uygulanır.
      --notes string             Sipariş notu.
      --payment string           Ödeme kaynağı. Hesap bakiyesi ya da kayıtlı kart. (JSON)
      --set stringArray          extra body field key=value (repeatable)
      --terms                    Şartların kabulü. Doğru gönderilmelidir.
      --whois-profile-id int     Kayıtlı kayıt sahibi profili. Dört rolü birden doldurur.
      --years int                Kayıt süresi. Uzantının penceresi içinde olmalı; özel fiyatlı adlar ne gönderilirse gönderilsin bir yıl kaydedilir.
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

* [gyro domain](gyro_domain.md)	 - Domains: search, register, transfer, nameservers, DNS, WHOIS

