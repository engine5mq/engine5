# Sorun giderme ve bilinen kısıtlar

[English](../en/troubleshooting.md) · [Engine5](./README.md)

Önce logları açın: `E5_LOG_LEVEL=DEBUG`. `E5_ENV=production` konsol logunu
varsayılan olarak kapatır. Tüm akışı izlemek için [e5-tap](./exhaust.md) kullanın.

## Sık karşılaşılan sorunlar

| Belirti | Olası neden ve çözüm |
|---|---|
| `Failed to create TLS config` | Sertifika yok. [Sertifika üretin](./installation.md#sertifikalar) veya geliştirmede `ENABLE_TLS=false` yapın |
| `Non-TLS connection to TLS server` logu | Client düz TCP ile bağlanıyor; TLS ayarını eşitleyin |
| Bağlantı `CONNECT` sonrası cevapsız kapanıyor veya takılıyor | Yanlış veya eksik `AuthKey`. Broker logunda `AUTH_REJECTED` arayın |
| Kendi client'ınız cevap alamıyor | Alan adları `Command` gibi büyük harfle başlamalı; ilk mesaj `CONNECT` olmalı |
| Bağlantılar düzenli aralıkla kopuyor | `CONNECTION_TIMEOUT` düşük; bu değer toplam bağlantı ömrüdür |
| `rate limit exceeded` | `rate_limit` değerini yükseltin; `0` her şeyi reddeder |
| `permission denied for action` | `CLIENT_PERMISSIONS` içindeki izin ve subject'i kontrol edin |
| Event ulaşmıyor | Logda `EVENT_NO_LISTENER` arayın; subject birebir aynı olmalı |
| Bir instance event almayı bıraktı | Aynı `InstanceId` ile bağlanan başka bir client kapanmış olabilir |
| Gruptaki tek instance tüm event'leri alıyor | Beklenen davranış; bkz. [event akışı](./protocol.md#event-akışı) |

TLS'i dışarıdan denemek için:

```bash
openssl s_client -connect localhost:3535 -CAfile certs/ca.crt
```

## Bilinen kısıtlar

Güncel kaynak kod için geçerlidir. `0.0.19-alpha` ve önceki imajlarda ayrıca
şu sorunlar vardır; sonraki sürümde düzelecektir:

- `MAX_CONNECTIONS` etkisizdir.
- Cevaplanmayan bir istek, bir CPU çekirdeğini sürekli meşgul eder.
- Kimlik doğrulaması başarısız olan bağlantı kapanmaz, askıda kalır.

| Kısıt | Etkisi | Öneri |
|---|---|---|
| Healthcheck çalışmaz | `--health-check` parametresi kodda yok; komut ikinci bir broker başlatmayı dener ve hata verir. Container `unhealthy` görünür | Healthcheck'i kapatın veya TCP port kontrolü kullanın |
| `CONNECT_ERROR` client'a ulaşmaz | Reddedilen client nedenini öğrenemez, bağlantı cevapsız kapanır | Broker logunda `AUTH_REJECTED` arayın |
| Aynı `InstanceId` engellenmez | İki bağlantı da aynı adı kullanır; biri kapanınca diğeri de mesaj alamaz | Her instance'a benzersiz `InstanceId` verin |
| Mesajlar kalıcı değildir | Broker kapanınca veya dinleyici yoksa mesaj kaybolur | Önemli event'ler için [AES](../../aes/tr/README.md) kullanın |
| Yavaş client mesaj kaybedebilir | Client başına gönderim kuyruğu 100 mesajdır; doluysa yeni mesaj düşer. Exhaust'ta yine de `EVENT_DELIVERED` görünür | `INTERNAL_ERROR` ve `write queue full` loglarını izleyin |
| Request için broker timeout'u yok | Cevaplanmayan istek, isteyen vazgeçse bile broker'ın belleğinde kalır | Alıcılar her isteğe cevap versin |
| Gelen mesaj boyutu sınırsız | Büyük uzunluk bildiren bir client çok bellek ayırtabilir | Portu yalnızca güvenilen ağa açın |
