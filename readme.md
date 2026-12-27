# Engine5

[Türkçe](./readme.tr.md)

> ⚠️ Not ready for production. Use at your own risk.

A lightweight message broker written in Go, and its companion service for
persistence and retries.

| Application | What it does | Documentation | Docker image |
|---|---|---|---|
| **Engine5** | Broker: routes events and request/response messages between services | [English](./docs/engine5/en/README.md) · [Türkçe](./docs/engine5/tr/README.md) | `hcangunduz/engine5` |
| **AES** | Optional: records events in MySQL and resends those not processed | [English](./docs/aes/en/README.md) · [Türkçe](./docs/aes/tr/README.md) | `hcangunduz/engine5-aes` |

Engine5 works on its own. Add AES if you need important events to be resent when
a consumer fails or is offline.

## Quick start

For local development only, with TLS and authentication disabled:

```bash
ENABLE_TLS=false REQUIRE_AUTH=false go run ./cmd/engine5
```

Next: [install Engine5](./docs/engine5/en/installation.md),
[connect a client](./docs/engine5/en/clients.md) or
[set up AES](./docs/aes/en/installation.md).

## More

- [Development and releases](./docs/development.md)
- [Reporting a vulnerability](./SECURITY.md)
- [Questions and bugs](https://github.com/engine5mq/engine5/issues)
- [MIT License](./LICENSE)
