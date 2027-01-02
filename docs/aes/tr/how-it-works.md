# AES nasıl çalışır

[English](../en/how-it-works.md) · [AES](./README.md)

## Genel akış

```mermaid
sequenceDiagram
    participant P as Gönderen
    participant E as Engine5
    participant C as Tüketici
    participant A as AES
    P->>E: EVENT
    E-->>A: tap: EVENT_RECEIVED
    E->>C: EVENT
    E-->>A: tap: EVENT_DELIVERED
    C->>E: CONSUMING_ERROR
    E-->>A: tap: CONSUMING_ERROR
    Note over A: try_after kadar bekler
    A->>E: RETRY_EVENT
    E->>C: EVENT (yeni messageId)
    C->>E: CONSUMING_SUCCESS
    E-->>A: tap: CONSUMING_SUCCESS
```

AES, eşleşen her teslimatı mesaj + subject + tüketici grubu bazında ayrı bir
kayıt olarak takip eder. Bir gruptaki hata diğer grupları etkilemez.

## Teslimat durumları

| Durum | Anlamı | Sonraki adım |
|---|---|---|
| `awaiting_delivery` | Hedef grubun event'i alması bekleniyor (`target_rules`) | Teslim edilirse `awaiting_result`, edilmezse hata sayılır |
| `awaiting_result` | Teslim edildi, tüketim sonucu bekleniyor | Sonuç veya `consumption_timeout` |
| `retry_pending` | Tekrar gönderim sırada | `try_after` dolunca `RETRY_EVENT` |
| `kept` | Sonuç gelmedi, `keep` nedeniyle korunuyor | Yalnızca geç gelen bir sonuç değiştirir |
| `succeeded` | Başarıyla işlendi | `remove_successful_timeout` sonra silinir |
| `retry_disabled` | Hata oldu, retry kapalı (`try_after=0`) | `remove_failed_timeout` sonra silinir |
| `exhausted` | Retry sayısı veya `max_pending` doldu | `remove_failed_timeout` sonra silinir |

Silme süresi `0` olan kayıtlar otomatik silinmez.

## Retry protokolü

AES `RETRY_EVENT` gönderir. Broker yalnızca hata veren gruptan, subject'i
dinleyen tek aktif tüketiciye normal `EVENT` teslim eder. İlk tüketiciye bağlı
kalınmaz; aynı gruptaki başka bir instance kullanılabilir. `target_rules`
`target_instance` verdiyse `RETRY_EVENT` `instanceId` taşır; broker o instance
bağlıysa onu, değilse gruptaki başka bir dinleyiciyi seçer. Normal `EVENT`
yayınının tüm gruplara dağıtım davranışı değişmez.

Her retry yeni `messageId` taşır; `originalMessageId` ilk mesajı belirtir.
Tüketici consumption sonucunda **aldığı `messageId` değerini** ve subject'i
göndermelidir. Group broker'daki gerçek bağlantıdan alınır.

`RETRY_ACCEPTED` broker'ın tüketici kuyruğuna aldığı anlamına gelir,
consumption başarısı değildir. `RETRY_NO_TARGET`/`RETRY_ERROR` veya bağlantı
kurulamaması retry limitini tüketmez; `try_after` sonrasında yeniden denenir.
Gönderimden sonra bağlantının belirsiz şekilde kopması durumunda ayrılmış
deneme korunur; consumption sonucu/timeout beklenir. AES tam gönderim sırasında
çökerse aynı koruma geçerlidir. Timeout kapalıysa belirsiz deneme saklanır.

Gecikmiş bir başarı aynı delivery'yi tamamlayabilir. Eski/tekrarlanan hatalar
yeni deneme planlamaz ve başarılı kaydı geri açmaz.

## Zamanlama ve temizleme

Tek scheduler goroutine'i her saniye, en fazla 100 zamanı gelmiş request'i ve
100 event delivery kaydını işler.
Süreler en erken işlem zamanıdır; DB/ağ yükü uygulamayı geciktirebilir.
Terminal kayıt silinirken delivery, attempt eşleştirmeleri ve ilgili grubun
logları birlikte temizlenir. Ortak `EVENT_RECEIVED` logu son takip edilen grup
temizlenince silinir. Diğer grupların logları korunur.

## Garantiler

Exhaust/tap kalıcı, ACK'li bir kuyruk değildir; kopma/tampon taşması sırasında
olay kaybolabilir. AES aldığı ve başarıyla DB'ye yazdığı olayları takip eder.
Event retry duplicate işleme ihtimali taşır; tüketicide `originalMessageId` bazlı
idempotency önerilir.

## Veritabanı tabloları

- `aes_event_tap`: mevcut olay logları. `is_error` kolonu, `RESPONSE_RECEIVED`/`RESPONSE_DELIVERED`
  kayıtlarında yanıtın `isError=true` ile gönderildiğini belirtir (varsayılan `0`).
- `aes_delivery`: body, durum, retry sayacı, zamanlar ve policy snapshot.
- `aes_attempt`: attempt message ID → delivery eşleştirmesi.
- `aes_request`: yalnızca saklanacak request'lerin subject, süre ve deadline bilgileri.
- `aes_schema_version`: tek satır, `id=1`, `version=2`.

Güncel durum, `aes_delivery` tablosundaki `state` ve `due_at` kolonlarındadır.
Kaydın ayrıntıları `data` kolonunda JSON olarak durur.
