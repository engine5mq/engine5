# AES

[English](../en/README.md) · [Ana sayfa](../../../readme.tr.md)

AES, [Engine5](../../engine5/tr/README.md) broker'ının yanında çalışan ayrı bir
servistir. Broker'ın mesajları kalıcı değildir; AES şunları ekler:

- Event loglarını MySQL'e kaydeder.
- İşlenemeyen event'leri kurallara göre tekrar gönderir.
- Kapalı olduğu için event'i kaçıran gruplara sonradan ulaştırır.
- Seçilen request/response loglarını saklar.
- Süresi dolan kayıtları temizler.

AES, broker'ın [tap](../../engine5/tr/exhaust.md) portunu dinler ve retry'ları
broker'ın normal portundan gönderir. AES kapalıyken broker çalışmaya devam eder,
ancak o sırada olan event'ler takip edilmez.

## Kullanmadan önce

1. **Tüketiciler sonuç bildirmelidir.** AES bir event'in işlendiğini yalnızca
   `CONSUMING_SUCCESS` mesajından anlar. Depodaki Go ve TypeScript client'ları
   bunu göndermez; bkz. [client'lar](../../engine5/tr/clients.md).
2. **Tüketiciler tekrarlara dayanıklı olmalıdır.** Aynı event birden fazla kez
   gelebilir. `OriginalMessageId` ile daha önce işlenip işlenmediğini kontrol edin.
3. **Her event benzersiz bir `MessageId` taşımalıdır.** Kimliği olmayan event
   takip edilemez.

## Hızlı başlangıç

MySQL'de `engine5_aes` veritabanı oluşturulmuş olmalıdır. Yerel geliştirme için:

```bash
# 1. terminal: tap'ı açık broker
ENABLE_TLS=false REQUIRE_AUTH=false E5_EXHAUST_ENABLE=true go run ./cmd/engine5

# 2. terminal: AES
E5_EXHAUST_TLS=false \
E5_AES_DB_NAME=engine5_aes E5_AES_DB_USER=root E5_AES_DB_PASSWORD=secret \
E5_AES_RULES_FILE=aes.rules.json \
go run ./cmd/aes
```

AES tabloları ilk çalıştırmada kendisi oluşturur.

## İçindekiler

- [Kurulum](./installation.md)
- [Yapılandırma](./configuration.md)
- [Kurallar](./rules.md)
- [Nasıl çalışır](./how-it-works.md)
- [İşletim ve sorun giderme](./operations.md)
