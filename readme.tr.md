# Engine5

[English](./readme.md)

> ⚠️ Production için hazır değildir. Kullanım riski size aittir.

Go ile yazılmış hafif bir mesaj broker'ı ile kalıcı kayıt ve retry için onun
yanında çalışan servis.

| Uygulama | Ne yapar | Dokümantasyon | Docker imajı |
|---|---|---|---|
| **Engine5** | Broker: servisler arasında event ve request/response mesajlarını taşır | [Türkçe](./docs/engine5/tr/README.md) · [English](./docs/engine5/en/README.md) | `hcangunduz/engine5` |
| **AES** | İsteğe bağlı: event'leri MySQL'e kaydeder, işlenemeyenleri tekrar gönderir | [Türkçe](./docs/aes/tr/README.md) · [English](./docs/aes/en/README.md) | `hcangunduz/engine5-aes` |

Engine5 tek başına çalışır. Tüketici hata verdiğinde veya kapalı olduğunda önemli
event'lerin tekrar gönderilmesini istiyorsanız AES'i ekleyin.

## Hızlı başlangıç

Yalnızca yerel geliştirme için, TLS ve kimlik doğrulama kapalı:

```bash
ENABLE_TLS=false REQUIRE_AUTH=false go run ./cmd/engine5
```

Sonraki adım: [Engine5'i kurun](./docs/engine5/tr/installation.md),
[client bağlayın](./docs/engine5/tr/clients.md) veya
[AES'i kurun](./docs/aes/tr/installation.md).

## Diğer

- [Geliştirme ve sürüm çıkarma](./docs/development.tr.md)
- [Güvenlik açığı bildirme](./SECURITY.md)
- [Sorular ve hatalar](https://github.com/engine5mq/engine5/issues)
- [MIT Lisansı](./LICENSE)
