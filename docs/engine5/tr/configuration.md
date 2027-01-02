# Engine5 yapılandırması

[English](../en/configuration.md) · [Engine5](./README.md)

Tüm ayarlar ortam değişkenidir ve başlangıçta bir kez okunur. Broker `.env`
dosyasını **kendisi okumaz**; dosyayı Docker, IDE veya shell yüklemelidir:

```bash
set -a; . ./.env; set +a
go run ./cmd/engine5
```

Boolean ayarlar `true/false`, `1/0`, `yes/no`, `on/off` ve `enable/disable`
kabul eder. Tanınmayan değerlerde varsayılan kullanılır.

## Bağlantı

| Değişken | Varsayılan | Açıklama |
|---|---|---|
| `E5_PORT` | `3535` | Broker portu |
| `LISTEN_HOST` | (boş) | Dinlenecek adres. Boşsa tüm ağ arayüzleri; yalnızca aynı bilgisayar için `127.0.0.1` |
| `EXIT_WITH_STDIN` | `false` | Broker, stdin'i kapanınca kapanır. Broker'ı başka bir program başlatıyorsa onunla birlikte sonlanması için |
| `CONNECTION_TIMEOUT` | `86400` | Kullanılmayan bir bağlantının açık kalacağı süre, saniye. Gelen ya da iletilen her mesajda baştan başlar. `0.0.21-alpha` ve öncesinde toplam ömürdür |
| `MAX_CONNECTIONS` | `1000` | Aynı anda açık en fazla bağlantı sayısı; aşan bağlantılar hemen kapatılır. `0.0.19-alpha` ve öncesinde etkisizdir |
| `E5_MAX_MESSAGE_SIZE` | `16777216` | Kabul edilen en büyük mesaj, byte (16 MB). Aşan client'ın bağlantısı kapatılır |

> `.env.example` içinde `CONNECTION_TIMEOUT=30` yazar. Bu değerle 30 saniye
> mesajlaşmayan her bağlantı kopar; kopyaladıysanız yükseltin.

## TLS

| Değişken | Varsayılan | Açıklama |
|---|---|---|
| `ENABLE_TLS` | `true` | Broker portunda TLS |
| `TLS_CERT_FILE` | `server.crt` | Sunucu sertifikası |
| `TLS_KEY_FILE` | `server.key` | Sunucu anahtarı |
| `TLS_REQUIRE_CLIENT_AUTH` | `false` | Client sertifikası zorunluluğu (mTLS) |
| `TLS_CA_FILE` | `ca.crt` | mTLS'te client sertifikalarını doğrulayan CA |
| `TLS_SERVER_NAME` | `localhost` | Okunur, ancak TLS ayarında kullanılmaz |

## Kimlik doğrulama

| Değişken | Varsayılan | Açıklama |
|---|---|---|
| `REQUIRE_AUTH` | `true` | Bağlanırken `AuthKey` zorunluluğu |
| `AUTH_SECRET` | (rastgele) | Ortak anahtar. Boşsa her başlangıçta yenisi üretilip konsola yazılır |
| `CLIENT_PERMISSIONS` | (herkese açık) | Instance bazlı izinler, JSON. Ayrıntı: [güvenlik](./security.md#izinler) |

## Log ve exhaust

| Değişken | Varsayılan | Açıklama |
|---|---|---|
| `E5_ENV` | `development` | `production` konsol logunu kapatır |
| `E5_LOG_LEVEL` | dev `DEBUG`, prod `OFF` | `DEBUG`, `INFO`, `WARN`, `ERROR`, `OFF` |
| `E5_LOG_FORMAT` | dev `text`, prod `json` | Konsol formatı |
| `E5_EXHAUST_INCLUDE_CONTENT` | `false` | Mesaj içeriğini konsolda gösterir |
| `E5_EXHAUST_ENABLE` | `false` | Tap portunu açar. AES için gereklidir |
| `E5_EXHAUST_PORT` | `3536` | Tap portu |
| `E5_EXHAUST_KEY` | (boş) | Tap ortak anahtarı; boşsa doğrulama yapılmaz |
| `E5_EXHAUST_TLS` | `ENABLE_TLS` ile aynı | Tap portunda TLS. `ENABLE_TLS=false` ise `true` verilse de tap düz TCP kalır |

## Etkisi olmayan değişkenler

`.env.example` içinde bulunan şu değişkenler kodda okunmaz. Özellikle güvenlik
amaçlı olanlara güvenmeyin:

`TOKEN_EXPIRY_HOURS`, `DEFAULT_RATE_LIMIT`, `LOG_LEVEL`, `LOG_FORMAT`,
`ENABLE_AUDIT_LOG`, `ENABLE_CONNECTION_LOGGING`, `ENABLE_IP_WHITELIST`,
`ALLOWED_IPS`, `DEBUG_MODE`, `DISABLE_SECURITY`

Log için `E5_LOG_LEVEL` ve `E5_LOG_FORMAT` kullanın.
