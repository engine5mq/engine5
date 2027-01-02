# Engine5 güvenliği

[English](../en/security.md) · [Engine5](./README.md)

Güvenlik açığı bildirmek için [SECURITY.md](../../../SECURITY.md) sayfasına bakın.

## TLS

TLS varsayılan olarak açıktır. En düşük sürüm TLS 1.2'dir. TLS 1.2 için şu
cipher suite'ler kabul edilir:

- `TLS_ECDHE_RSA_WITH_AES_256_GCM_SHA384`
- `TLS_ECDHE_RSA_WITH_CHACHA20_POLY1305`
- `TLS_ECDHE_RSA_WITH_AES_128_GCM_SHA256`

Bunlar RSA sertifikası gerektirir; ECDSA sertifikasıyla TLS 1.2 bağlantısı kurulamaz.

Sertifika üretimi için [kuruluma](./installation.md#sertifikalar) bakın.

### mTLS

Yalnızca kendi CA'nızın imzaladığı client'ları kabul etmek için:

```env
TLS_REQUIRE_CLIENT_AUTH=true
TLS_CA_FILE=./certs/ca.crt
```

Client sertifikası olmayan bağlantılar TLS aşamasında reddedilir. Aynı ayar
TLS açık tap portuna da uygulanır. AES ve `e5-tap` client sertifikası
gönderemediği için mTLS açıkken bu portlara bağlanamaz.

## Kimlik doğrulama

Tüm client'lar tek bir ortak anahtar (`AUTH_SECRET`) kullanır ve bunu `CONNECT`
içinde `AuthKey` olarak gönderir. TLS kapalıysa anahtar ağda açık gider.

```bash
openssl rand -base64 32
```

`AUTH_SECRET` boşsa broker her başlangıçta yeni bir anahtar üretip konsola
yazar. Kalıcı kurulumda anahtarı mutlaka kendiniz verin.

Yetki bağlantı ile birlikte sona erer. `0.0.21-alpha` ve öncesinde ayrıca 24 saat
sonra dolar ve client'lar `UNAUTHORIZED` alır.

## İzinler

`CLIENT_PERMISSIONS`, `InstanceId` değerini izinlere eşleyen tek satırlık bir
JSON'dur. `REQUIRE_AUTH=false` ise izinler ve rate limit uygulanmaz.

```json
{
  "orders-1": {
    "can_publish": true,
    "can_subscribe": true,
    "can_request": false,
    "allowed_subjects": ["order.*", "system.health"],
    "rate_limit": 600
  },
  "default": {
    "can_publish": false,
    "can_subscribe": true,
    "can_request": false,
    "allowed_subjects": ["public.*"],
    "rate_limit": 60
  }
}
```

| Alan | Açıklama |
|---|---|
| `can_publish` | `EVENT` ve `RETRY_EVENT` gönderme |
| `can_subscribe` | `LISTEN` |
| `can_request` | `REQUEST` gönderme |
| `allowed_subjects` | `*`, birebir subject veya sonu `*` ile biten önek |
| `rate_limit` | Yukarıdaki komutların dakikalık toplamı. Negatif değer (`-1`) sınırsızdır. |

- Değişken hiç verilmezse herkes her subject'e erişir, limit dakikada 60'tır.
- Değişken verilirse listede olmayan instance'lar `default` kaydını kullanır.
  `default` yoksa hiçbir işlem yapamazlar.
- Yazılmayan alan `false` veya `0` sayılır. **`rate_limit: 0` sınırsız değildir**,
  tüm komutları reddeder.
- `users.*.events` gibi ortada wildcard desteklenmez.
- Geçersiz JSON hata vermez; bu durumda kimse işlem yapamaz.
- `RESPONSE`, `CONSUMING_SUCCESS` ve `CONSUMING_ERROR` izin kontrolünden geçmez.

> İzinler güçlü bir yalıtım sağlamaz. Anahtar ortaktır ve `InstanceId` değerini
> client kendisi bildirir; anahtarı bilen biri başka bir instance'ın adını
> kullanabilir. Birbirine güvenmeyen taraflar için ayrı broker çalıştırın.

## Exhaust / tap

Tap akışı mesaj içeriklerini **maskelemeden** yayınlar. Açtığınızda:

- `E5_EXHAUST_KEY` verin; boşsa porta ulaşan herkes tüm mesajları okur.
- TLS'i açık tutun ve portu yalnızca AES gibi tüketicilerin ağına açın.

## Production kontrol listesi

- [ ] `ENABLE_TLS=true` ve geçerli bir sertifika
- [ ] `REQUIRE_AUTH=true` ve rastgele üretilmiş `AUTH_SECRET`
- [ ] Secret'lar git'te değil; bu depodaki `.env` örnek değerleri kullanılmıyor
- [ ] Gerekli instance'lar için dar `CLIENT_PERMISSIONS`
- [ ] Tap kapalı veya anahtarlı, TLS'li ve ağdan yalıtılmış
- [ ] Portlar firewall ile sınırlı, `MAX_CONNECTIONS` ihtiyaca uygun
- [ ] `CONNECTION_TIMEOUT` ihtiyaca uygun, `30` değil
- [ ] [Bilinen kısıtlar](./troubleshooting.md#bilinen-kısıtlar) değerlendirildi
