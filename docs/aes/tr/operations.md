# AES işletimi ve sorun giderme

[English](../en/operations.md) · [AES](./README.md)

## Başlatma ve durdurma

AES `SIGINT` veya `SIGTERM` alınca zamanlayıcıyı durdurur, tap ve veritabanı
bağlantılarını kapatır. Bekleyen retry'lar veritabanında kalır ve sonraki
başlangıçta devam eder. AES kapalıyken gerçekleşen event'ler ise kaydedilmez.

Tek bir AES instance'ı çalıştırın. Her instance aynı tap akışını aldığından,
aynı veritabanını kullanan ikinci bir AES logları iki kez yazar.

## Şema güncelleme

Güncel şema sürümü `2`'dir. v1'den geçiş için:

1. Veritabanını yedekleyin.
2. AES'i `E5_AES_DB_GENERATE_IF_NOT_EXIST=true` ile bir kez başlatın.

Bu işlem `aes_request` tablosunu ve `aes_event_tap.is_error` kolonunu ekler,
sürümü günceller. Otomatik oluşturma kapalıysa eski şemada AES hata verip
kapanır. Daha yeni bir şema sürümü her durumda reddedilir.

## Durumu izleme

```sql
-- Durumlara göre teslimat sayısı
SELECT state, COUNT(*) FROM aes_delivery GROUP BY state;

-- Vazgeçilen veya askıda kalan teslimatlar
SELECT id, state,
       JSON_UNQUOTE(JSON_EXTRACT(data, '$.subject'))    AS subject,
       JSON_UNQUOTE(JSON_EXTRACT(data, '$.group'))      AS consumer_group,
       JSON_UNQUOTE(JSON_EXTRACT(data, '$.last_error')) AS last_error
FROM aes_delivery
WHERE state IN ('exhausted', 'retry_disabled', 'kept');
```

Durumların anlamı için [nasıl çalışır](./how-it-works.md#teslimat-durumları)
sayfasına bakın.

## Tablo büyümesi

Kuralla eşleşmeyen event'lerin logları, bağlantı logları ve silme süresi `0`
olan kayıtlar otomatik temizlenmez. `aes_event_tap` boyutunu izleyin ve gerekirse
kendi saklama politikanızı uygulayın. Takip edilen teslimatların loglarını elle
silmeyin.

## Idempotency

Aynı event birden fazla kez işlenebilir. Tüketicide:

1. Anahtar olarak `OriginalMessageId`, boşsa `MessageId` kullanın.
2. Anahtarı iş sonucuyla aynı veritabanı transaction'ında kaydedin.
3. Anahtar zaten varsa işi yapmadan `CONSUMING_SUCCESS` gönderin.

Sonuç mesajında her zaman **alınan** `MessageId` değerini kullanın,
`OriginalMessageId` değerini değil.

## Sorun giderme

| Belirti | Olası neden ve çözüm |
|---|---|
| `connect AES database` hatası | MySQL hazır değil, bilgiler yanlış veya veritabanı oluşturulmamış |
| `e5-tap: reconnecting...` tekrarlanıyor | Tap kapalı ya da `E5_EXHAUST_KEY` veya `E5_EXHAUST_TLS` broker ile uyumsuz |
| `retry rejected by broker` | Broker adresi, `E5_TLS`, `E5_AES_AUTH_KEY` veya `default` izinleri yanlış |
| `no active consumer in target group` | Grupta subject'i dinleyen yok; AES `try_after` sonra tekrar dener |
| İşlenmiş event'ler tekrar geliyor | Tüketici `CONSUMING_SUCCESS` göndermiyor veya yanlış `MessageId` kullanıyor |
| `missing messageId or subject` | Gönderen `MessageId` vermiyor; bu event takip edilemez |
| Kaçırılan event tekrar gönderilmiyor | Grup hiç teslim almadıysa `rules` yetmez, `target_rules` tanımlayın |
| Kural değişikliği etkisiz | AES'i yeniden başlatın; mevcut teslimatlar eski kurallarıyla devam eder |
| AES başlarken kural hatası veriyor | Bilinmeyen alan, geçersiz regex veya negatif değer; `$schema` eklemeyin |

## Bilinen kısıtlar

- Tap kalıcı bir kuyruk değildir. Kopma sırasında veya AES yavaş kalırsa event
  kaydı kaybolabilir.
- Manuel retry veya yönetim arayüzü yoktur.
- MySQL bağlantısı TLS kullanmaz; AES ile MySQL'i güvenilen bir ağda tutun.
