# AES

[Türkçe](../tr/README.md) · [Home](../../../readme.md)

AES is a separate service that runs alongside the
[Engine5](../../engine5/en/README.md) broker. The broker does not persist
messages; AES adds the following:

- Saves event logs to MySQL.
- Resends events that could not be processed, according to rules.
- Delivers events later to groups that missed them while offline.
- Keeps selected request/response logs.
- Cleans up expired records.

AES listens to the broker's [tap](../../engine5/en/exhaust.md) port and sends
retries through its normal port. The broker keeps working while AES is down, but
events during that time are not tracked.

## Before you start

1. **Consumers must report results.** `CONSUMING_SUCCESS` is the only way AES
   knows an event was processed. The Go and TypeScript clients in this repository
   do not send it; see [clients](../../engine5/en/clients.md).
2. **Consumers must tolerate duplicates.** The same event may arrive more than
   once. Use `OriginalMessageId` to check whether it was already processed.
3. **Every event needs a unique `MessageId`.** Events without one cannot be tracked.

## Quick start

The `engine5_aes` database must already exist in MySQL. For local development:

```bash
# Terminal 1: broker with the tap enabled
ENABLE_TLS=false REQUIRE_AUTH=false E5_EXHAUST_ENABLE=true go run ./cmd/engine5

# Terminal 2: AES
E5_EXHAUST_TLS=false \
E5_AES_DB_NAME=engine5_aes E5_AES_DB_USER=root E5_AES_DB_PASSWORD=secret \
E5_AES_RULES_FILE=aes.rules.json \
go run ./cmd/aes
```

AES creates its tables on the first run.

## Contents

- [Installation](./installation.md)
- [Configuration](./configuration.md)
- [Rules](./rules.md)
- [How it works](./how-it-works.md)
- [Operations and troubleshooting](./operations.md)
