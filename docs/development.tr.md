# Geliştirme ve sürüm çıkarma

[English](./development.md) · [Ana sayfa](../readme.tr.md)

## Depo yapısı

| Yol | İçerik |
|---|---|
| `cmd/engine5`, `internal/server` | Broker |
| `cmd/aes`, `internal/aes`, `internal/e5dbase` | AES ve veritabanı katmanı |
| `cmd/e5-tap` | Exhaust akışını izleme aracı |
| `internal/common` | Ortam değişkenleri ve ayarlar |
| `clients/` | Go ve TypeScript client'ları |

## Derleme ve test

Go `1.24.4` veya daha yenisi gerekir. AES testleri SQLite kullandığı için CGO ve
bir C derleyicisi de gerekir.

```bash
go build ./...
go test ./...
```

MySQL testi varsayılan olarak atlanır. Çalıştırmak için `E5_AES_TEST_MYSQL_DSN`
değişkenine **boş bir test veritabanının** DSN değerini verin.

## İmaj yayınlama

İki imaj da [release.env](../release.env) içindeki `IMAGE_TAG` sürümünü kullanır.

```bash
./build-push-docker.sh                      # iki imajı derler ve gönderir
TARGETS="aes" ./build-push-docker.sh        # yalnızca AES
PUSH=false ./build-push-docker.sh           # göndermeden derleme kontrolü
```

Script varsayılan olarak imajları **registry'ye gönderir**. Jenkins'te
`Jenkinsfile` iki imajı birden, `jenkins/engine5.Jenkinsfile` ve
`jenkins/aes.Jenkinsfile` ise tek imajı derler.

## Dokümantasyonu güncelleme

- Engine5 ve AES sayfaları `docs/engine5` ve `docs/aes` altındadır.
- Her sayfanın aynı dosya adıyla `tr` ve `en` sürümü vardır; ikisini de güncelleyin.
- Sürüm değişince kurulum sayfalarındaki imaj etiketlerini güncelleyin.
- Bir kısıt giderilince "Bilinen kısıtlar" bölümlerinden çıkarın.
