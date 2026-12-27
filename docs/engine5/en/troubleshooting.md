# Troubleshooting and known limitations

[Türkçe](../tr/troubleshooting.md) · [Engine5](./README.md)

Turn on logs first: `E5_LOG_LEVEL=DEBUG`. `E5_ENV=production` disables console
logging by default. To watch the whole stream, use [e5-tap](./exhaust.md).

## Common problems

| Symptom | Likely cause and fix |
|---|---|
| `Failed to create TLS config` | No certificate. [Generate one](./installation.md#certificates), or set `ENABLE_TLS=false` in development |
| `Non-TLS connection to TLS server` in the log | The client connects over plain TCP; align the TLS settings |
| Connection closes without a reply, or hangs, after `CONNECT` | Wrong or missing `AuthKey`. Look for `AUTH_REJECTED` in the broker log |
| Your own client gets no reply | Field names must be capitalized like `Command`, and the first message must be `CONNECT` |
| Connections drop at regular intervals | `CONNECTION_TIMEOUT` is low; it is the total connection lifetime |
| `rate limit exceeded` | Raise `rate_limit`; `0` rejects everything |
| `permission denied for action` | Check the permission and subject in `CLIENT_PERMISSIONS` |
| Event does not arrive | Look for `EVENT_NO_LISTENER` in the log; the subject must match exactly |
| An instance stopped receiving events | Another client with the same `InstanceId` may have disconnected |
| One instance gets all of a group's events | Expected; see [event flow](./protocol.md#event-flow) |

To test TLS from outside:

```bash
openssl s_client -connect localhost:3535 -CAfile certs/ca.crt
```

## Known limitations

These apply to the current source code. Images up to and including
`0.0.19-alpha` also have these problems, fixed in the next version:

- `MAX_CONNECTIONS` has no effect.
- An unanswered request keeps one CPU core busy.
- A connection that fails authentication hangs instead of closing.

| Limitation | Effect | Recommendation |
|---|---|---|
| Healthcheck does not work | The code has no `--health-check` option; the command tries to start a second broker and fails. The container appears `unhealthy` | Disable the healthcheck or use a TCP port check |
| `CONNECT_ERROR` does not reach the client | A rejected client is not told why; the connection closes without a reply | Look for `AUTH_REJECTED` in the broker log |
| Duplicate `InstanceId` is not prevented | Both connections use the name; when one closes, the other stops receiving messages too | Give every instance a unique `InstanceId` |
| Messages are not persistent | Messages are lost when the broker stops or nobody listens | Use [AES](../../aes/en/README.md) for important events |
| A slow client may lose messages | Each client has a send queue of 100 messages; when full, new ones are dropped. The exhaust still shows `EVENT_DELIVERED` | Watch for `INTERNAL_ERROR` and `write queue full` in the logs |
| No broker timeout for requests | An unanswered request stays in the broker's memory even after the requester gives up | Make receivers answer every request |
| Incoming message size is unlimited | A client announcing a large length can make the broker allocate a lot of memory | Expose the port only to a trusted network |
