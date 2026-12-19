## gyro s3 connect get

connect (GyroDepolama)

### Synopsis

connect (GyroDepolama)

Genel köprünün kısayolu: araç `connect`. Gövde alanları aracın kendi alanlarıdır. Beyaz etiketli bayi hesaplarında: `endpoint` `https://tr1.s3-tr.com` (Korumalı Depolama: `https://tr1-k.s3-tr.com`), bölge `tr-ist-1`, yalnız path-style, `vhost_url` boş; statik siteler `<etiket>.web.s3-tr.com` / `<etiket>.kweb.s3-tr.com` kullanır.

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

* [gyro s3 connect](gyro_s3_connect.md)	 - connect (GyroDepolama)

