# Protokol ve mesaj akışı

[English](../en/protocol.md) · [Engine5](./README.md)

Bu sayfa client yazanlar içindir. Hazır client'lar için
[clients.md](./clients.md) sayfasına bakın.

## Çerçeve formatı

Bağlantı TCP veya TLS'tir. Her iki yönde her mesaj şu şekilde gönderilir:

1. 4 byte uzunluk (`uint32`, big-endian)
2. O uzunlukta, MessagePack ile kodlanmış bir `Payload` map'i

`E5_MAX_MESSAGE_SIZE` değerinden (varsayılan 16 MB) büyük mesaj gönderen client'ın
bağlantısı kapatılır.

Map anahtarları **büyük harfle başlar** (`Command`, `InstanceId`). Küçük harfli
`command` gibi anahtarlar tanınmaz. Bu sayfadaki JSON örnekleri yalnızca okuma
kolaylığı içindir; hatta giden veri MessagePack'tir.

## Payload alanları

| Alan | Tip | Kullanım |
|---|---|---|
| `Command` | string | Komut adı, her mesajda zorunlu |
| `Subject` | string | Event, request veya dinleme konusu |
| `Content` | string | Mesaj gövdesi. Broker yorumlamaz; client'lar JSON metni koyar |
| `MessageId` | string | Gönderenin ürettiği benzersiz kimlik |
| `InstanceId` | string | Client kimliği |
| `InstanceGroup` | string | Client grubu; `REQUEST` içinde hedef grup filtresi |
| `AuthKey` | string | `CONNECT` içindeki ortak anahtar |
| `ResponseOfMessageId` | string | Cevabın ait olduğu request'in `MessageId` değeri |
| `IsError` | bool | Cevabın hata taşıdığını belirtir |
| `ResponseErrorSide` | string | `RESPONSE_ERROR` kaynağı |
| `OriginalMessageId` | string | Retry'larda ilk event'in `MessageId` değeri |
| `Completed` | bool | Kullanılmıyor |

Broker `MessageId` **üretmez**. Request cevapları ve AES takibi bu alana
bağlı olduğundan her event ve request için benzersiz bir değer gönderin.

## Bağlanma

İlk mesaj `CONNECT` olmalıdır:

```json
{
  "Command": "CONNECT",
  "InstanceId": "users-service-1",
  "InstanceGroup": "users-service",
  "AuthKey": "super-secret-key"
}
```

Başarılıysa cevap gelir:

```json
{
  "Command": "CONNECT_SUCCESS",
  "InstanceId": "users-service-1",
  "InstanceGroup": "users-service"
}
```

- `InstanceId` boşsa broker bir UUID üretir ve cevapta döner.
- `InstanceGroup` boşsa grup, gönderilen `InstanceId` olur.
- `InstanceId` kullanımdaysa yeni bağlantı `users-service-1-<uuid>` gibi bir ad
  alır. Geçerli ad her zaman `CONNECT_SUCCESS` içindekidir.
- Bağlıyken yeniden gönderilen `CONNECT` adı ve grubu değiştirmez.
- Kimlik doğrulama başarısızsa `CONNECT_ERROR` tasarlanmıştır, ancak mevcut
  sürümde client'a ulaşmaz; bağlantı cevapsız kapanır. Client'ta yine de bağlantı
  timeout'u kullanın.

## Komutlar

### Client'tan broker'a

| Komut | Gerekli alanlar | Broker'ın cevabı |
|---|---|---|
| `CONNECT` | Auth açıksa `AuthKey` | `CONNECT_SUCCESS` |
| `LISTEN` | `Subject` | `RECIEVED` |
| `EVENT` | `Subject`, `MessageId`, `Content` | `RECIEVED` |
| `REQUEST` | `Subject`, `MessageId`, `Content` | `RECIEVED`, ardından `RESPONSE` veya `RESPONSE_ERROR` |
| `RESPONSE` | `ResponseOfMessageId`, `Content` | `RECIEVED` |
| `CONSUMING_SUCCESS` | `Subject`, `MessageId` | Yok |
| `CONSUMING_ERROR` | `Subject`, `MessageId`, isteğe bağlı `Content` | Yok |
| `RETRY_EVENT` | `Subject`, `MessageId`, `OriginalMessageId`, `InstanceGroup` | `RETRY_ACCEPTED`, `RETRY_NO_TARGET` veya `RETRY_ERROR` |
| `CLOSE` | Yok | Bağlantı kapanır |

`RECIEVED` yazımı protokolde bu şekildedir; `RECEIVED` olarak beklemeyin.

### Broker'dan client'a

Yukarıdaki cevaplara ek olarak client `EVENT` ve `REQUEST` alır. İzin veya rate
limit reddinde `UNAUTHORIZED` döner; nedeni `Content` içindedir.

`APPLIED`, `ERROR`, `AUTH`, `AUTH_SUCCESS` ve `AUTH_ERROR` kodda tanımlıdır
ancak kullanılmaz.

## Event akışı

1. Gönderen `EVENT` yollar, broker `RECIEVED` ile aldığını bildirir.
2. Broker event'i, subject'i dinleyen **her gruptan bir instance'a** iletir.
3. Tüketici işi bitirince `CONSUMING_SUCCESS` veya `CONSUMING_ERROR` gönderir.

`RECIEVED` yalnızca broker'ın event'i aldığını gösterir; işlendiğini göstermez.
Dinleyen yoksa event kaybolur ve gönderene bildirilmez.

Aynı grupta birden çok dinleyici varsa event'ler sırayla dağıtılmaz; bağlantı
listesindeki **ilk** uygun instance alır. Bu, yük dağıtımı değil yedekliliktir.

### Tüketim sonucu

Sonuç, **alınan** event'in `MessageId` ve `Subject` değerlerini taşımalıdır:

```json
{
  "Command": "CONSUMING_SUCCESS",
  "Subject": "order.created",
  "MessageId": "abc-123"
}
```

Broker sonucu yalnızca exhaust'a yazar. AES kullanıyorsanız bu mesajlar
gereklidir: AES bir event'in işlendiğini başka türlü bilemez.

## Request/response akışı

1. Broker isteği, subject'i dinleyen **tek** bir instance'a sırayla (round-robin) yollar.
   `InstanceGroup` verilirse yalnızca o gruptan seçer.
2. Alıcı, `ResponseOfMessageId` alanına isteğin `MessageId` değerini koyarak
   `RESPONSE` gönderir.
3. Broker cevabı isteyene iletir.

Uygun dinleyici yoksa isteyen `RESPONSE_ERROR` alır. Alıcı 5 dakika içinde cevap
vermezse broker isteği siler ve yine `RESPONSE_ERROR` gönderir; sonradan gelen
cevap iletilmez. Kontrol 30 saniyede bir yapılır. Daha kısa süreleri client
yönetmelidir.

### Hata taşıyan cevaplar

`RESPONSE` içinde `IsError: true` gönderilebilir. Broker alanı değiştirmeden
iletir, komut yine `RESPONSE` kalır. Hata içeriğinin formatı client'lara aittir.
`RESPONSE_ERROR` ise broker'ın isteği yönlendiremediğini veya zamanında cevap
alamadığını anlatır.

## Retry

`RETRY_EVENT` komutunu AES kullanır. Broker mesajı normal `EVENT` olarak hedef
gruptaki tek bir instance'a kuyruklar; `InstanceId` verilirse önce onu dener.
Tüketici yeni bir `MessageId` ve ilk mesajı gösteren `OriginalMessageId` alır.
Ayrıntı: [AES nasıl çalışır](../../aes/tr/how-it-works.md).
