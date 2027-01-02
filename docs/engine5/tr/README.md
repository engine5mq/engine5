# Engine5

[English](../en/README.md) · [Ana sayfa](../../../readme.tr.md)

Engine5, Go ile yazılmış hafif bir mesaj broker'ıdır. Servisler broker'a TCP
veya TLS üzerinden bağlanır ve iki şekilde haberleşir:

- **Event:** Bir mesaj, subject'i dinleyen her gruba bir kez iletilir.
- **Request/response:** Bir istek tek bir dinleyiciye gider, cevabı isteyene döner.

> ⚠️ Engine5 alpha aşamasındadır. Kullanmadan önce
> [bilinen kısıtları](./troubleshooting.md#bilinen-kısıtlar) okuyun.

Engine5 mesajları diske yazmaz ve kendiliğinden tekrar göndermez. Kalıcı kayıt
ve retry için yanında [AES](../../aes/tr/README.md) çalıştırılır.

## Hızlı başlangıç

Yalnızca yerel geliştirme için, TLS ve kimlik doğrulama kapalı:

```bash
ENABLE_TLS=false REQUIRE_AUTH=false go run ./cmd/engine5
```

Broker `3535` portunu dinler. Bağlanmak için [client'lara](./clients.md) bakın.

## Temel kavramlar

| Kavram | Anlamı |
|---|---|
| Subject | Mesajın konusu, ör. `order.created`. Dinlemede birebir eşleşir; wildcard yoktur |
| Instance | Bağlı tek bir client. Her birinin `InstanceId` değeri benzersiz olmalıdır |
| Instance group | Aynı işi yapan instance'lar. Bir event gruptan yalnızca bir instance'a gider |
| Exhaust / tap | Broker'da olan biteni ayrı bir porttan yayınlayan akış |

## İçindekiler

- [Kurulum](./installation.md)
- [Yapılandırma](./configuration.md)
- [Protokol ve mesaj akışı](./protocol.md)
- [Client'lar](./clients.md)
- [Güvenlik](./security.md)
- [Exhaust ve `e5-tap`](./exhaust.md)
- [Sorun giderme ve bilinen kısıtlar](./troubleshooting.md)
