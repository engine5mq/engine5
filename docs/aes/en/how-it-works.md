# How AES works

[Türkçe](../tr/how-it-works.md) · [AES](./README.md)

## Overview

```mermaid
sequenceDiagram
    participant P as Sender
    participant E as Engine5
    participant C as Consumer
    participant A as AES
    P->>E: EVENT
    E-->>A: tap: EVENT_RECEIVED
    E->>C: EVENT
    E-->>A: tap: EVENT_DELIVERED
    C->>E: CONSUMING_ERROR
    E-->>A: tap: CONSUMING_ERROR
    Note over A: waits for try_after
    A->>E: RETRY_EVENT
    E->>C: EVENT (new messageId)
    C->>E: CONSUMING_SUCCESS
    E-->>A: tap: CONSUMING_SUCCESS
```

AES tracks every matching delivery as a separate record, by message + subject +
consumer group. A failure in one group does not affect the others.

## Delivery states

| State | Meaning | Next step |
|---|---|---|
| `awaiting_delivery` | The target group is expected to receive the event (`target_rules`) | `awaiting_result` if delivered, otherwise a failure |
| `awaiting_result` | Delivered, waiting for the consumption result | A result or `consumption_timeout` |
| `retry_pending` | A retry is scheduled | `RETRY_EVENT` after `try_after` |
| `kept` | No result arrived; retained because of `keep` | Only a late result changes it |
| `succeeded` | Processed successfully | Deleted after `remove_successful_timeout` |
| `retry_disabled` | Failed, with retry off (`try_after=0`) | Deleted after `remove_failed_timeout` |
| `exhausted` | The retry count or `max_pending` ran out | Deleted after `remove_failed_timeout` |

Records with a removal timeout of `0` are not deleted automatically.

## Retry protocol

AES sends `RETRY_EVENT` to the broker. The broker delivers a normal `EVENT`
to exactly one active listener in the failed group. This may be a different
instance from the original consumer. Rule name filters select the initial
delivery; they do not pin retries to that instance. When a `target_rules`
entry sets `target_instance`, `RETRY_EVENT` carries `instanceId`; the broker
prefers that instance if connected, otherwise another listener in the group. Normal `EVENT` broadcasts
still reach all listening groups.

Each retry has a new `messageId`; `originalMessageId` identifies the original
event. Consumers must report the **`messageId` they received** and subject in
their consumption result. The broker derives the group from the actual
connection.

`RETRY_ACCEPTED` means queued for the consumer, not successfully consumed.
`RETRY_NO_TARGET`, `RETRY_ERROR` and failures before sending do not consume the
retry limit; AES tries again after `try_after`. An ambiguous connection failure
after sending preserves the reserved attempt and waits for a result/timeout.
The same protection applies if AES crashes during publishing; with timeout
disabled, the ambiguous attempt remains retained.

A late success can complete the delivery. Old/duplicate errors do not schedule
extra retries or reopen successful records.

## Scheduling and cleanup

One scheduler goroutine runs every second, processing up to 100 due requests
and 100 due event deliveries.
Durations specify the earliest action time; database/network load may delay
execution. Cleanup deletes terminal deliveries, attempt mappings and that
group's logs together. The shared `EVENT_RECEIVED` log is deleted after the
last tracked group is cleaned. Other groups' logs are preserved.

## Guarantees

Exhaust/tap is not a durable, acknowledged queue: disconnects or buffer overflow
can lose events. AES tracks events it receives and successfully persists.
Retry may cause duplicate processing; consumer-side idempotency using
`originalMessageId` is recommended.

## Database tables

- `aes_event_tap`: event logs. The `is_error` column marks `RESPONSE_RECEIVED`/`RESPONSE_DELIVERED`
  rows whose response was sent with `isError=true` (default `0`).
- `aes_delivery`: body, state, retry counter, timestamps and policy snapshot.
- `aes_attempt`: attempt message ID to delivery mapping.
- `aes_request`: subject, retention timeout and deadline for selected requests only.
- `aes_schema_version`: one row, `id=1`, `version=2`.

The current status is in the `state` and `due_at` columns of `aes_delivery`. The
record's details are stored as JSON in the `data` column.
