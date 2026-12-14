## gyro external-ref get

external_ref değeriyle hizmeti bul

### Synopsis

external_ref değeriyle hizmeti bul

Bu tam external_ref değerine sahip hizmeti döndürür (büyük/küçük harf duyarlı). 404 external_ref_not_found; 422 invalid_external_ref. `:` içeren referans bu yolda kullanılamaz (istek API'ye ulaşmaz): böyle bir referans için GET /cloud/services?external_ref=<ref> (URL kodlu) kullanın.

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

* [gyro external-ref](gyro_external-ref.md)	 - external_ref değeriyle hizmeti bul

