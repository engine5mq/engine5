# AES yapılandırması

[English](../en/configuration.md) · [AES](./README.md)

Tüm ayarlar ortam değişkenidir. AES env dosyasını kendisi okumaz; Docker, IDE
veya shell yüklemelidir. Retry ve temizleme davranışı ise
[kural dosyasında](./rules.md) tanımlanır.

AES iki ayrı bağlantı kurar: event'leri okumak için tap'a, retry göndermek için
broker'a. TLS ayarları her biri için ayrıdır.

## Tap bağlantısı

| Değişken | Varsayılan | Açıklama |
|---|---|---|
| `E5_EXHAUST_HOST` | `localhost` | Tap adresi |
| `E5_EXHAUST_PORT` | `3536` | Tap portu |
| `E5_EXHAUST_KEY` | (boş) | Broker'daki `E5_EXHAUST_KEY` ile aynı olmalı |
| `E5_EXHAUST_TLS` | `true` | Broker'daki tap TLS durumuyla aynı olmalı |
| `E5_EXHAUST_CA_FILE` | (boş) | Sunucuyu doğrulayan CA dosyası; iki bağlantıda da kullanılır |
| `E5_EXHAUST_RECONNECT` | `true` | Kopunca 2 saniye sonra yeniden bağlanır. `false` ise AES kapanır |

## Broker bağlantısı

| Değişken | Varsayılan | Açıklama |
|---|---|---|
| `E5_HOST` | `localhost` | Broker adresi |
| `E5_PORT` | `3535` | Broker portu |
| `E5_TLS` | `false` | Broker'a TLS ile bağlanma. Broker'da TLS varsayılan olarak **açıktır** |
| `E5_AES_AUTH_KEY` | (boş) | Broker'daki `AUTH_SECRET` değeri |

Sertifika doğrulaması atlanamaz; self-signed sertifikada `E5_EXHAUST_CA_FILE`
verin. AES client sertifikası göndermediği için mTLS isteyen broker'a bağlanamaz.

### Broker izinleri

AES her başlangıçta `aes-<uuid>` biçiminde yeni bir `InstanceId` kullanır. Bu
yüzden `CLIENT_PERMISSIONS` içinde ona özel kayıt açılamaz, **`default` kaydı**
geçerli olur. Bu kayıtta:

- `can_publish: true` olmalı,
- `allowed_subjects` tekrar gönderilecek subject'leri kapsamalı,
- `rate_limit` dakikadaki retry sayısına yetmelidir (varsayılan `60`).

## Veritabanı

| Değişken | Varsayılan | Açıklama |
|---|---|---|
| `E5_AES_DB_DRIVER` | `mysql` | Yalnızca `mysql` desteklenir |
| `E5_AES_DB_HOST` | `localhost` | |
| `E5_AES_DB_PORT` | `3306` | |
| `E5_AES_DB_USER` | `user` | |
| `E5_AES_DB_PASSWORD` | `password` | Boş değer verilebilir |
| `E5_AES_DB_NAME` | `aes_db` | Veritabanı önceden var olmalı |
| `E5_AES_DB_GENERATE_IF_NOT_EXIST` | `true` | Tabloları oluşturur ve şemayı günceller |
| `E5_AES_DB_SHOW_QUERIES` | `false` | Okunur, ancak AES sorgularında şu anda etkisizdir |
| `E5_AES_DB_SSL_MODE` | `false` | Okunur ancak **etkisizdir**; MySQL bağlantısı şifrelenmez |

## Kural dosyası

| Değişken | Varsayılan | Açıklama |
|---|---|---|
| `E5_AES_RULES_FILE` | `aes.rules.json` | Çalışma dizinine göre çözülür. Docker imajında `/config/aes.rules.json` |

## Henüz kullanılmayanlar

`E5_AES_REST_API_ENABLE`, `E5_AES_REST_API_HOST` ve `E5_AES_REST_API_PORT`
okunur, ancak AES'in bir REST API'si henüz yoktur.

## Mesaj içeriği

AES mesaj gövdelerini maskelemeden saklar. `E5_EXHAUST_INCLUDE_CONTENT` yalnızca
broker'ın konsol çıktısını etkiler. Veritabanı erişimini buna göre sınırlayın.
