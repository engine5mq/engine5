# Engine5 configuration

[Türkçe](../tr/configuration.md) · [Engine5](./README.md)

All settings are environment variables, read once at startup. The broker does
**not** read `.env` itself; Docker, your IDE or the shell must load it:

```bash
set -a; . ./.env; set +a
go run ./cmd/engine5
```

Boolean settings accept `true/false`, `1/0`, `yes/no`, `on/off` and
`enable/disable`. Unrecognized values fall back to the default.

## Connections

| Variable | Default | Description |
|---|---|---|
| `E5_PORT` | `3535` | Broker port |
| `LISTEN_HOST` | (empty) | Address to listen on. Empty means every network interface; use `127.0.0.1` for this computer only |
| `EXIT_WITH_STDIN` | `false` | The broker ends when its stdin is closed. For programs that start the broker and want it to end with them |
| `CONNECTION_TIMEOUT` | `86400` | How long an unused connection stays open, in seconds. Every received or delivered message starts it again. Up to `0.0.21-alpha` it is the total lifetime |
| `MAX_CONNECTIONS` | `1000` | Maximum simultaneous connections; any beyond that are closed at once. Has no effect up to `0.0.19-alpha` |
| `E5_MAX_MESSAGE_SIZE` | `16777216` | Largest accepted message in bytes (16 MB). A client exceeding it is disconnected |

> `.env.example` sets `CONNECTION_TIMEOUT=30`, which drops every connection
> without messages for 30 seconds. Raise it if you copied that file.

## TLS

| Variable | Default | Description |
|---|---|---|
| `ENABLE_TLS` | `true` | TLS on the broker port |
| `TLS_CERT_FILE` | `server.crt` | Server certificate |
| `TLS_KEY_FILE` | `server.key` | Server key |
| `TLS_REQUIRE_CLIENT_AUTH` | `false` | Require client certificates (mTLS) |
| `TLS_CA_FILE` | `ca.crt` | CA that verifies client certificates under mTLS |
| `TLS_SERVER_NAME` | `localhost` | Read, but not used in the TLS setup |

## Authentication

| Variable | Default | Description |
|---|---|---|
| `REQUIRE_AUTH` | `true` | Require an `AuthKey` when connecting |
| `AUTH_SECRET` | (random) | Shared key. If empty, a new one is generated and printed at every start |
| `CLIENT_PERMISSIONS` | (open to all) | Per-instance permissions as JSON. See [security](./security.md#permissions) |

## Logging and exhaust

| Variable | Default | Description |
|---|---|---|
| `E5_ENV` | `development` | `production` turns console logging off |
| `E5_LOG_LEVEL` | dev `DEBUG`, prod `OFF` | `DEBUG`, `INFO`, `WARN`, `ERROR`, `OFF` |
| `E5_LOG_FORMAT` | dev `text`, prod `json` | Console format |
| `E5_EXHAUST_INCLUDE_CONTENT` | `false` | Show message content on the console |
| `E5_EXHAUST_ENABLE` | `false` | Open the tap port. Required by AES |
| `E5_EXHAUST_PORT` | `3536` | Tap port |
| `E5_EXHAUST_KEY` | (empty) | Shared tap key; if empty, the key is not checked |
| `E5_EXHAUST_TLS` | same as `ENABLE_TLS` | TLS on the tap port. With `ENABLE_TLS=false` the tap stays plain TCP even if this is `true` |

## Variables with no effect

These variables appear in `.env.example` but are not read by the code. Do not
rely on the security-related ones:

`TOKEN_EXPIRY_HOURS`, `DEFAULT_RATE_LIMIT`, `LOG_LEVEL`, `LOG_FORMAT`,
`ENABLE_AUDIT_LOG`, `ENABLE_CONNECTION_LOGGING`, `ENABLE_IP_WHITELIST`,
`ALLOWED_IPS`, `DEBUG_MODE`, `DISABLE_SECURITY`

For logging, use `E5_LOG_LEVEL` and `E5_LOG_FORMAT`.
