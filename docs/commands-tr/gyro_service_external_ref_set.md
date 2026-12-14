## gyro service external_ref set

Bir hizmetin external_ref değerini ayarla

### Synopsis

Bir hizmetin external_ref değerini ayarla

Hizmetin external_ref değerini ayarlar (değiştirir). Gövde: `external_ref` (A-Z a-z 0-9 . _ : -, 1-128). Referans kullanımdaysa 409 external_ref_exists; 422 invalid_external_ref ya da invalid_service_state (iptal edilmiş hizmet).

API: PUT /cloud/services/{id}/external_ref (operationId setServiceExternalRef, scope services_write)

```
gyro service external_ref set <ID> [flags]
```

### Options

```
      --data string              istek gövdesi JSON, @dosya ya da @- (stdin)
      --dry-run                  hiçbir şeyi değiştirmeden teklifi / isteği göster
      --external-ref string      Yeni hizmet(ler) için kendi benzersiz referansınız (hesap içinde benzersiz, büyük/küçük harf duyarlı; quantity > 1 için {n} kullanın ya da -1..-N sona eklenir; kullanımdaysa 409 external_ref_exists; "." ve ".." kullanılamaz)
  -h, --help                     help for set
      --idempotency-key string   tekrar güvenliği anahtarı (para işlemlerinde otomatik)
      --set stringArray          ek gövde alanı anahtar=değer (tekrarlanabilir)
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

* [gyro service external_ref](gyro_service_external_ref.md)	 - Bir hizmetin external_ref değerini getir

