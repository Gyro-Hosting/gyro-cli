## gyro domain register

Alan Adı Kaydetme

### Synopsis

Alan Adı Kaydetme

**Para harcar / fatura oluşturur.** Para kuralları (AK-40): gövdede `"confirm": true`, `Idempotency-Key` başlığı, yalnız bakiye (kayıtlı kart yok), hesap başına günlük ücretli işlem sınırı (varsayılan 50, hesap/bayi bazında değiştirilebilir, 00:00 TR'de sıfırlanır). Yeni bir alan adı sipariş eder ve tahsil eder. — bakiye ya da kayıtlı kart <!-- 2.48.0 order refs -->**external_ref (2.48.0):** yeni alan adı hizmeti referansı alır; yanıta `external_refs`, `external_ref` ve `external_ref_status` (assigned | unassigned) eklenir.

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
      --data string              istek gövdesi JSON, @dosya ya da @- (stdin)
      --domain string            Tam alan adı.
      --dry-run                  hiçbir şeyi değiştirmeden teklifi / isteği göster
      --external-ref string      Yeni hizmet(ler) için kendi benzersiz referansınız (hesap içinde benzersiz, büyük/küçük harf duyarlı; quantity > 1 için {n} kullanın ya da -1..-N sona eklenir; kullanımdaysa 409 external_ref_exists; "." ve ".." kullanılamaz)
  -h, --help                     help for register
      --idempotency-key string   tekrar güvenliği anahtarı (para işlemlerinde otomatik)
      --method string            method
      --nameservers string       Ad sunucuları. İkiden dörde; verilmezse hesabın varsayılanları uygulanır.
      --notes string             Sipariş notu.
      --payment string           Ödeme kaynağı. Hesap bakiyesi ya da kayıtlı kart. (JSON)
      --set stringArray          ek gövde alanı anahtar=değer (tekrarlanabilir)
      --terms                    Şartların kabulü. Doğru gönderilmelidir.
      --whois-profile-id int     Kayıtlı kayıt sahibi profili. Dört rolü birden doldurur.
      --years int                Kayıt süresi. Uzantının penceresi içinde olmalı; özel fiyatlı adlar ne gönderilirse gönderilsin bir yıl kaydedilir.
```

### Options inherited from parent commands

```
      --account gyro account list   panel kullanıcısı olduğunuz başka bir hesapta işlem yap (gyro account list id'si; "self" = kendi hesabınız; ortam GYRO_ACCOUNT, profil varsayılanı: `gyro account use`)
      --api-url string              API taban adresi (ortam GYRO_API_URL)
      --debug                       HTTP isteklerini stderr'e yaz (sırlar maskeli)
      --lang string                 mesaj dili: tr ya da en (varsayılan yerel ayar)
      --no-color                    renkleri kapat (NO_COLOR da olur)
      --no-header                   tablo başlığını yazma
  -o, --output string               çıktı biçimi: table, json, yaml, text
  -p, --profile string              kullanılacak profil (ortam GYRO_PROFILE)
      --query string                sonuca uygulanacak JMESPath sorgusu
  -q, --quiet                       yalnız kimlikleri yaz
      --timeout duration            toplam zaman aşımı, ör. 30s, 10m
      --wide                        tüm tablo sütunlarını göster
  -y, --yes                         onay sorma
```

### SEE ALSO

* [gyro domain](gyro_domain.md)	 - Alan adları: sorgu, kayıt, transfer, ad sunucuları, DNS, WHOIS

