# AES operations and troubleshooting

[Türkçe](../tr/operations.md) · [AES](./README.md)

## Starting and stopping

On `SIGINT` or `SIGTERM`, AES stops the scheduler and closes the tap and database
connections. Pending retries stay in the database and continue at the next start.
Events that occur while AES is down are not recorded.

Run a single AES instance. Every instance receives the same tap stream, so a
second one using the same database writes the logs twice.

## Upgrading the schema

The current schema version is `2`. To move from v1:

1. Back up the database.
2. Start AES once with `E5_AES_DB_GENERATE_IF_NOT_EXIST=true`.

This adds the `aes_request` table and the `aes_event_tap.is_error` column, and
updates the version. With automatic creation off, AES exits with an error on an
old schema. A newer schema version is always rejected.

## Monitoring

```sql
-- Deliveries by state
SELECT state, COUNT(*) FROM aes_delivery GROUP BY state;

-- Deliveries that were given up or left hanging
SELECT id, state,
       JSON_UNQUOTE(JSON_EXTRACT(data, '$.subject'))    AS subject,
       JSON_UNQUOTE(JSON_EXTRACT(data, '$.group'))      AS consumer_group,
       JSON_UNQUOTE(JSON_EXTRACT(data, '$.last_error')) AS last_error
FROM aes_delivery
WHERE state IN ('exhausted', 'retry_disabled', 'kept');
```

For what the states mean, see [how it works](./how-it-works.md#delivery-states).

## Table growth

Logs of events that match no rule, connection logs, and records with a removal
timeout of `0` are not cleaned automatically. Monitor the size of `aes_event_tap`
and apply your own retention policy if needed. Do not manually delete logs of
tracked deliveries.

## Idempotency

The same event may be processed more than once. In the consumer:

1. Use `OriginalMessageId` as the key, or `MessageId` if it is empty.
2. Save the key in the same database transaction as the result of the work.
3. If the key already exists, skip the work and send `CONSUMING_SUCCESS`.

Always use the `MessageId` you **received** in the result message, not
`OriginalMessageId`.

## Troubleshooting

| Symptom | Likely cause and fix |
|---|---|
| `connect AES database` error | MySQL is not ready, the credentials are wrong, or the database does not exist |
| `e5-tap: reconnecting...` repeats | The tap is off, or `E5_EXHAUST_KEY` or `E5_EXHAUST_TLS` does not match the broker |
| `retry rejected by broker` | Wrong broker address, `E5_TLS`, `E5_AES_AUTH_KEY` or `default` permissions |
| `no active consumer in target group` | Nobody in the group listens to the subject; AES tries again after `try_after` |
| Processed events arrive again | The consumer does not send `CONSUMING_SUCCESS`, or uses the wrong `MessageId` |
| `missing messageId or subject` | The sender does not set `MessageId`; the event cannot be tracked |
| A missed event is not resent | If the group never received it, `rules` is not enough; define `target_rules` |
| A rule change has no effect | Restart AES; existing deliveries keep their old rules |
| AES fails at startup with a rule error | Unknown field, invalid regex or negative value; do not add `$schema` |

## Known limitations

- The tap is not a durable queue. Event records can be lost during a disconnect or
  if AES falls behind.
- There is no manual retry or management interface.
- The MySQL connection does not use TLS; keep AES and MySQL on a trusted network.
