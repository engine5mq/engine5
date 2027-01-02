# Engine5

[Türkçe](../tr/README.md) · [Home](../../../readme.md)

Engine5 is a lightweight message broker written in Go. Services connect over
TCP or TLS and communicate in two ways:

- **Event:** a message is delivered once to every group listening to its subject.
- **Request/response:** a request goes to one listener, and the reply returns to the requester.

> ⚠️ Engine5 is alpha software. Read the
> [known limitations](./troubleshooting.md#known-limitations) before using it.

Engine5 does not store messages on disk or resend them by itself. For
persistence and retries, run [AES](../../aes/en/README.md) alongside it.

## Quick start

For local development only, with TLS and authentication disabled:

```bash
ENABLE_TLS=false REQUIRE_AUTH=false go run ./cmd/engine5
```

The broker listens on port `3535`. See [clients](./clients.md) to connect.

## Core concepts

| Concept | Meaning |
|---|---|
| Subject | The topic of a message, e.g. `order.created`. Listeners match it exactly; there are no wildcards |
| Instance | One connected client. Each needs a unique `InstanceId` |
| Instance group | Instances doing the same job. An event reaches only one instance per group |
| Exhaust / tap | A stream of broker activity published on a separate port |

## Contents

- [Installation](./installation.md)
- [Configuration](./configuration.md)
- [Protocol and message flow](./protocol.md)
- [Clients](./clients.md)
- [Security](./security.md)
- [Exhaust and `e5-tap`](./exhaust.md)
- [Troubleshooting and known limitations](./troubleshooting.md)
