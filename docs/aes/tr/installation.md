# AES kurulumu

[English](../en/installation.md) · [AES](./README.md)

## Gereksinimler

- Tap portu açık bir Engine5 (`E5_EXHAUST_ENABLE=true`)
- MySQL ve önceden oluşturulmuş bir veritabanı. AES tabloları oluşturur,
  **veritabanını oluşturmaz**
- Bu veritabanında tablo ve index oluşturma, değiştirme, okuma ve yazma yetkisi

```sql
CREATE DATABASE engine5_aes CHARACTER SET utf8mb4;
CREATE USER 'aes'@'%' IDENTIFIED BY 'change-me';
GRANT ALL PRIVILEGES ON engine5_aes.* TO 'aes'@'%';
```

## Docker

İmaj adı `hcangunduz/engine5-aes`. Engine5 ile aynı sürüm numarasını taşır;
ikisini aynı sürümde kullanın.

Yalnızca iç ağda, TLS kapalı bir örnek:

```yaml
services:
  engine5:
    image: hcangunduz/engine5:0.0.19-alpha
    environment:
      ENABLE_TLS: "false"
      AUTH_SECRET: ${AUTH_SECRET}
      E5_EXHAUST_ENABLE: "true"
      E5_EXHAUST_KEY: ${EXHAUST_KEY}

  mysql:
    image: mysql:8.4
    environment:
      MYSQL_DATABASE: engine5_aes
      MYSQL_USER: aes
      MYSQL_PASSWORD: ${AES_DB_PASSWORD}
      MYSQL_RANDOM_ROOT_PASSWORD: "yes"
    volumes:
      - aes-db:/var/lib/mysql

  aes:
    image: hcangunduz/engine5-aes:0.0.19-alpha
    restart: unless-stopped
    depends_on:
      - engine5
      - mysql
    environment:
      E5_HOST: engine5
      E5_AES_AUTH_KEY: ${AUTH_SECRET}
      E5_EXHAUST_HOST: engine5
      E5_EXHAUST_KEY: ${EXHAUST_KEY}
      E5_EXHAUST_TLS: "false"
      E5_AES_DB_HOST: mysql
      E5_AES_DB_NAME: engine5_aes
      E5_AES_DB_USER: aes
      E5_AES_DB_PASSWORD: ${AES_DB_PASSWORD}
    volumes:
      - ./aes.rules.json:/config/aes.rules.json:ro

volumes:
  aes-db:
```

`restart` gereklidir: AES, MySQL henüz hazır değilse hata verip kapanır.

> **Kendi kural dosyanızı mutlaka bağlayın.** İmaj, `/config/aes.rules.json`
> olarak örnek kuralları içerir. Dosyayı bağlamazsanız `remove` gibi veri silen
> politikalar dahil örnekler etkin olur.

## Kaynak koddan

Go `1.24.4` veya daha yenisi gerekir.

```bash
go build -o aes ./cmd/aes
set -a; . ./aes.env; set +a
./aes
```

Depodaki `aes.env` bir geliştirme örneğidir. `E5_AES_RULES_FILE` ve veritabanı
bilgilerini kendi ortamınıza göre değiştirin.

## Çalıştığını doğrulama

AES tap'a bağlanınca stderr'e `e5-tap: connected to <adres>` yazar. Ardından bir
event gönderip kaydı kontrol edin:

```sql
SELECT time, kind, subject, message_id FROM aes_event_tap ORDER BY time DESC LIMIT 10;
```
