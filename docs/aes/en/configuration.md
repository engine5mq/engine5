# AES configuration

[Türkçe](../tr/configuration.md) · [AES](./README.md)

All settings are environment variables. AES does not read an env file itself;
Docker, your IDE or the shell must load it. Retry and cleanup behavior is defined
in the [rules file](./rules.md).

AES opens two connections: one to the tap to read events, and one to the broker
to send retries. Each has its own TLS setting.

## Tap connection

| Variable | Default | Description |
|---|---|---|
| `E5_EXHAUST_HOST` | `localhost` | Tap address |
| `E5_EXHAUST_PORT` | `3536` | Tap port |
| `E5_EXHAUST_KEY` | (empty) | Must match `E5_EXHAUST_KEY` on the broker |
| `E5_EXHAUST_TLS` | `true` | Must match whether the broker's tap uses TLS |
| `E5_EXHAUST_CA_FILE` | (empty) | CA file to verify the server; used for both connections |
| `E5_EXHAUST_RECONNECT` | `true` | Reconnects 2 seconds after a disconnect. If `false`, AES exits |

## Broker connection

| Variable | Default | Description |
|---|---|---|
| `E5_HOST` | `localhost` | Broker address |
| `E5_PORT` | `3535` | Broker port |
| `E5_TLS` | `false` | Connect to the broker with TLS. TLS is **on** by default on the broker |
| `E5_AES_AUTH_KEY` | (empty) | The broker's `AUTH_SECRET` |

Certificate verification cannot be skipped; for a self-signed certificate, set
`E5_EXHAUST_CA_FILE`. AES does not send a client certificate, so it cannot connect
to a broker that requires mTLS.

### Broker permissions

AES uses a new `InstanceId` of the form `aes-<uuid>` at every start. It therefore
cannot have its own entry in `CLIENT_PERMISSIONS`, and the **`default` entry**
applies. In that entry:

- `can_publish` must be `true`,
- `allowed_subjects` must cover the subjects to be resent,
- `rate_limit` must be enough for the retries per minute (default `60`).

## Database

| Variable | Default | Description |
|---|---|---|
| `E5_AES_DB_DRIVER` | `mysql` | Only `mysql` is supported |
| `E5_AES_DB_HOST` | `localhost` | |
| `E5_AES_DB_PORT` | `3306` | |
| `E5_AES_DB_USER` | `user` | |
| `E5_AES_DB_PASSWORD` | `password` | May be set to empty |
| `E5_AES_DB_NAME` | `aes_db` | The database must already exist |
| `E5_AES_DB_GENERATE_IF_NOT_EXIST` | `true` | Creates tables and updates the schema |
| `E5_AES_DB_SHOW_QUERIES` | `false` | Read, but currently has no effect on AES queries |
| `E5_AES_DB_SSL_MODE` | `false` | Read, but **has no effect**; the MySQL connection is not encrypted |

## Rules file

| Variable | Default | Description |
|---|---|---|
| `E5_AES_RULES_FILE` | `aes.rules.json` | Resolved relative to the working directory. `/config/aes.rules.json` in the Docker image |

## Not used yet

`E5_AES_REST_API_ENABLE`, `E5_AES_REST_API_HOST` and `E5_AES_REST_API_PORT` are
read, but AES has no REST API yet.

## Message content

AES stores message bodies unmasked. `E5_EXHAUST_INCLUDE_CONTENT` only affects the
broker's console output. Restrict database access accordingly.
