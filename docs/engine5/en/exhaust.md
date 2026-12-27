# Engine5 exhaust output (logs and tap)

[Türkçe](../tr/exhaust.md) · [Engine5](./README.md)

The exhaust is Engine5's central logging and observability layer. It publishes
what happens inside the broker (event received, delivered or not delivered,
parse error, connection opened or closed) as structured data.

There are two outputs:

1. **Console (slog):** controlled by environment variables. **Off by default in
   production.**
2. **Tap (separate port):** publishes events as **NDJSON** over its own TCP port.
   External applications such as `e5-tap` can follow it in real time.

---

## 1) Console output

| Variable | Default | Description |
|---|---|---|
| `E5_ENV` | `development` | `production` turns the console **off** |
| `E5_LOG_LEVEL` | dev=`DEBUG`, prod=`OFF` | `DEBUG` / `INFO` / `WARN` / `ERROR` / `OFF` |
| `E5_LOG_FORMAT` | dev=`text`, prod=`json` | Console format |
| `E5_EXHAUST_INCLUDE_CONTENT` | `false` | When `false`, `content` is masked on the console (`[hidden]`); the tap body is unaffected |

> In production, setting `E5_LOG_LEVEL` to a level turns the console back on.

### Privacy

The payload `content` may hold sensitive data, so it is masked **on the console**
by default. To show it:

```env
E5_EXHAUST_INCLUDE_CONTENT=true
```

The tap always sends the original body to its listeners; this variable does not
affect it. For AES retry and retention settings, see the
[AES documentation](../../aes/en/README.md).

---

## 2) Enabling the tap

The tap listens on a separate TCP port and publishes events as NDJSON, one JSON
event per line.

| Variable | Default | Description |
|---|---|---|
| `E5_EXHAUST_ENABLE` | `false` | Opens the tap port |
| `E5_EXHAUST_PORT` | `3536` | Tap port |
| `E5_EXHAUST_KEY` | (empty) | Shared key; if empty, the key is not checked |
| `E5_EXHAUST_TLS` | same as `ENABLE_TLS` | Whether the tap port uses TLS |

```bash
E5_EXHAUST_ENABLE=true \
E5_EXHAUST_KEY=super-secret-key \
go run ./cmd/engine5
```

### Security notes

- If `E5_EXHAUST_KEY` is set, a listener must send it as the **first line** after
  connecting. It is compared in constant time; a wrong key closes the connection.
- The tap port can use the same TLS certificate as the main server. With
  `ENABLE_TLS=false`, the tap stays plain TCP even if `E5_EXHAUST_TLS=true`.
- Slow consumer protection: every listener has its own buffer. When it is full,
  events are dropped for that listener; broker performance is not affected.

---

## 3) Event format (NDJSON)

Each event is a single line of JSON:

```json
{
	"time": "2026-06-27T16:17:44.289Z",
	"level": "INFO",
	"kind": "EVENT_DELIVERED",
	"instance": "users-service-1",
	"group": "users-service",
	"subject": "user.created",
	"messageId": "abc-123",
	"remote": "10.0.0.5:5567",
	"content": "{\"userId\":42}",
	"msg": "Event delivered to client"
}
```

Empty fields are omitted. `err` is added when there is an error, and
`originalMessageId` for events resent by AES.

For `RESPONSE_RECEIVED` / `RESPONSE_DELIVERED`, `"isError": true` is added when
the response was sent with `isError=true`, and omitted when false.

### Event kinds (`kind`)

| Kind | Meaning |
|---|---|
| `SERVER_START` / `SERVER_ERROR` | Server lifecycle |
| `CLIENT_CONNECTING` | New incoming connection |
| `CLIENT_CONNECTED` | Client connected |
| `CLIENT_CLOSING` / `CLIENT_CLOSED` | Connection closing / closed |
| `CLIENT_RENAMED` | The `InstanceId` was in use, so the client got a new name; the requested one is in `err` |
| `AUTH_OK` / `AUTH_REJECTED` | Authentication result |
| `CLIENT_LISTEN` | Client started listening to a subject |
| `EVENT_RECEIVED` | Client sent an event |
| `EVENT_DELIVERED` | Event delivered to a client |
| `EVENT_NO_LISTENER` | No client listens to the event |
| `CONSUMING_SUCCESS` | Consumer processed the message |
| `CONSUMING_ERROR` | Consumer failed to process the message |
| `REQUEST_RECEIVED` | Client sent a request |
| `REQUEST_ROUTED` | Request routed to a client |
| `REQUEST_NO_TARGET` | No matching client found |
| `RESPONSE_RECEIVED` | Client answered a request |
| `RESPONSE_DELIVERED` | Response delivered to the requester |
| `PROTOCOL_ERROR` / `PARSE_ERROR` / `INTERNAL_ERROR` | Errors |

---

## 4) Listening with `e5-tap`

`e5-tap` is a standalone command-line tool that listens to the exhaust port. It
is not part of the Docker images; run it from source.

### Running

```bash
# With TLS and a key (production)
E5_EXHAUST_KEY=super-secret-key go run ./cmd/e5-tap -host localhost -port 3536

# Plain TCP (development)
go run ./cmd/e5-tap -tls=false

# Self-signed certificate (skip TLS verification)
go run ./cmd/e5-tap -insecure

# Raw JSON output (e.g. for jq)
go run ./cmd/e5-tap -raw | jq
```

### Flags

| Flag | Environment variable | Default | Description |
|---|---|---|---|
| `-host` | `E5_EXHAUST_HOST` | `localhost` | Tap server address |
| `-port` | `E5_EXHAUST_PORT` | `3536` | Tap port |
| `-key` | `E5_EXHAUST_KEY` | (empty) | Shared key |
| `-tls` | `E5_EXHAUST_TLS` | `true` | Connect with TLS |
| `-insecure` | — | `false` | Skip TLS certificate verification (dev) |
| `-ca` | `E5_EXHAUST_CA_FILE` | (empty) | CA file to verify the server |
| `-raw` | — | `false` | Print raw NDJSON instead of formatted output |
| `-reconnect` | `E5_EXHAUST_RECONNECT` | `true` | Reconnect automatically after a disconnect |

### Sample output

```
16:17:44.288  INFO   CLIENT_CONNECTING   remote=[::1]:45610  Incoming connection
16:17:44.289  WARN   CLIENT_RENAMED      instance=users-service-1-6240463f-... err=old=users-service-1  Duplicate instance name, renamed
16:17:44.289  INFO   EVENT_DELIVERED     instance=users-service-1 subject=user.created  Event delivered to client
16:17:44.289  INFO   CLIENT_CLOSING      instance=6240463f-...  Connection closed by client
```

---

## 5) Typical uses

- **Production observability:** keep the console off (`E5_ENV=production`) and the
  tap on (`E5_EXHAUST_ENABLE=true`). A monitoring application or `e5-tap` collects
  the stream.
- **Debugging:** with `E5_EXHAUST_INCLUDE_CONTENT=true`, payloads are also visible
  on the console; the tap always carries the original body.
- **Integration:** NDJSON is easy to process with `jq` or a consumer in any language.
