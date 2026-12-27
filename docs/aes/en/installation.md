# Installing AES

[Türkçe](../tr/installation.md) · [AES](./README.md)

## Requirements

- An Engine5 broker with the tap port open (`E5_EXHAUST_ENABLE=true`)
- MySQL with an existing database. AES creates the tables but **not the database**
- Permission to create, alter, read and write tables and indexes in that database

```sql
CREATE DATABASE engine5_aes CHARACTER SET utf8mb4;
CREATE USER 'aes'@'%' IDENTIFIED BY 'change-me';
GRANT ALL PRIVILEGES ON engine5_aes.* TO 'aes'@'%';
```

## Docker

The image is `hcangunduz/engine5-aes`. It shares its version number with Engine5;
run both at the same version.

An example without TLS, for an internal network only:

```yaml
services:
  engine5:
    image: hcangunduz/engine5:0.0.20-alpha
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
    image: hcangunduz/engine5-aes:0.0.20-alpha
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

`restart` is needed because AES exits with an error if MySQL is not ready yet.

> **Always mount your own rules file.** The image ships the example rules as
> `/config/aes.rules.json`. Without a mount those examples are active, including
> policies such as `remove` that delete data.

## From source

You need Go `1.24.4` or newer.

```bash
go build -o aes ./cmd/aes
set -a; . ./aes.env; set +a
./aes
```

The repository's `aes.env` is a development example. Change `E5_AES_RULES_FILE`
and the database settings for your environment.

## Checking that it works

When AES connects to the tap it prints `e5-tap: connected to <address>` to
stderr. Then send an event and check the record:

```sql
SELECT time, kind, subject, message_id FROM aes_event_tap ORDER BY time DESC LIMIT 10;
```
