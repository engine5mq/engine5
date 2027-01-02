# Engine5 security

[Türkçe](../tr/security.md) · [Engine5](./README.md)

To report a vulnerability, see [SECURITY.md](../../../SECURITY.md).

## TLS

TLS is enabled by default. The minimum version is TLS 1.2, for which these
cipher suites are accepted:

- `TLS_ECDHE_RSA_WITH_AES_256_GCM_SHA384`
- `TLS_ECDHE_RSA_WITH_CHACHA20_POLY1305`
- `TLS_ECDHE_RSA_WITH_AES_128_GCM_SHA256`

They require an RSA certificate; TLS 1.2 connections fail with an ECDSA one.

To generate certificates, see [installation](./installation.md#certificates).

### mTLS

To accept only clients signed by your own CA:

```env
TLS_REQUIRE_CLIENT_AUTH=true
TLS_CA_FILE=./certs/ca.crt
```

Connections without a client certificate are rejected at the TLS layer. The same
setting applies to a tap port with TLS. AES and `e5-tap` cannot send a client
certificate, so they cannot connect to these ports while mTLS is on.

## Authentication

All clients share one key (`AUTH_SECRET`) and send it as `AuthKey` in `CONNECT`.
Without TLS, the key travels over the network in clear text.

```bash
openssl rand -base64 32
```

If `AUTH_SECRET` is empty, the broker generates a new key at every start and
prints it to the console. Always set it yourself for a lasting deployment.

Authorization ends with the connection. Up to `0.0.21-alpha` it also expires
24 hours after connecting, and clients then receive `UNAUTHORIZED`.

## Permissions

`CLIENT_PERMISSIONS` is single-line JSON mapping an `InstanceId` to permissions.
With `REQUIRE_AUTH=false`, permissions and rate limits are not applied.

```json
{
  "orders-1": {
    "can_publish": true,
    "can_subscribe": true,
    "can_request": false,
    "allowed_subjects": ["order.*", "system.health"],
    "rate_limit": 600
  },
  "default": {
    "can_publish": false,
    "can_subscribe": true,
    "can_request": false,
    "allowed_subjects": ["public.*"],
    "rate_limit": 60
  }
}
```

| Field | Description |
|---|---|
| `can_publish` | Send `EVENT` and `RETRY_EVENT` |
| `can_subscribe` | `LISTEN` |
| `can_request` | Send `REQUEST` |
| `allowed_subjects` | `*`, an exact subject, or a prefix ending in `*` |
| `rate_limit` | Total of the commands above per minute. A negative value (`-1`) is unlimited. |

- If the variable is not set, everyone can access every subject, at 60 per minute.
- If it is set, unlisted instances use the `default` entry. Without a `default`,
  they cannot do anything.
- Omitted fields count as `false` or `0`. **`rate_limit: 0` is not unlimited**; it
  rejects every command.
- Wildcards in the middle, such as `users.*.events`, are not supported.
- Invalid JSON raises no error, but then nobody can do anything.
- `RESPONSE`, `CONSUMING_SUCCESS` and `CONSUMING_ERROR` skip permission checks.

> Permissions are not strong isolation. The key is shared and clients declare
> their own `InstanceId`, so anyone with the key can use another instance's name.
> Run separate brokers for parties that do not trust each other.

## Exhaust / tap

The tap publishes message content **unmasked**. When you enable it:

- Set `E5_EXHAUST_KEY`; if empty, anyone who can reach the port reads every message.
- Keep TLS on, and expose the port only to the network of consumers such as AES.

## Production checklist

- [ ] `ENABLE_TLS=true` with a valid certificate
- [ ] `REQUIRE_AUTH=true` with a randomly generated `AUTH_SECRET`
- [ ] Secrets are not in git; the sample values in this repository's `.env` are not used
- [ ] Narrow `CLIENT_PERMISSIONS` for the instances that need them
- [ ] Tap disabled, or protected by a key, TLS and network isolation
- [ ] Ports restricted by a firewall, and `MAX_CONNECTIONS` suits your needs
- [ ] `CONNECTION_TIMEOUT` suits your needs and is not `30`
- [ ] [Known limitations](./troubleshooting.md#known-limitations) reviewed
