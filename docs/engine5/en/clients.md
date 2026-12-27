# Clients

[Türkçe](../tr/clients.md) · [Engine5](./README.md)

| | Go | TypeScript |
|---|---|---|
| Location | [clients/go](../../../clients/go/client.go) | [clients/ts](../../../clients/ts/src/connection.ts) |
| Status | In this repository | **No longer maintained** |
| TLS / mTLS | Yes | Yes |
| `AuthKey` | Yes | **No** |
| Automatic reconnect | No | Yes, every 5 seconds |
| Sends consumption results | **No** | **No** |
| `IsError` | No | No |

> **If you use AES:** neither client sends `CONSUMING_SUCCESS` or
> `CONSUMING_ERROR`, or passes an event's `MessageId` to the callback. With an
> `on_consumption_timeout: "try"` rule, events that were processed are sent again.
> Consumers need a client that sends these messages; see the
> [protocol](./protocol.md#consumption-result).

## Go

The module is named `engine5`, so `go get` cannot fetch the package directly.
Clone the repository next to your project and use `replace`:

```
require engine5 v0.0.0
replace engine5 => ../engine5go
```

```go
package main

import (
	"context"
	"fmt"
	"log"

	engine5client "engine5/clients/go"
)

func main() {
	ctx := context.Background()
	client := engine5client.NewClient(engine5client.Options{
		Host:          "localhost",
		Port:          3535,
		InstanceID:    "users-service-1",
		InstanceGroup: "users-service",
		AuthKey:       "super-secret-key",
	})
	if err := client.Connect(ctx); err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	// The same callback serves events and requests;
	// for a request, the return value is sent as the response.
	err := client.Listen(ctx, "user.get", func(data any) any {
		return map[string]any{"name": "Ada"}
	})
	if err != nil {
		log.Fatal(err)
	}

	var user struct{ Name string }
	if err := client.RequestInto(ctx, "user.get", map[string]any{"id": 42}, &user); err != nil {
		log.Fatal(err)
	}
	fmt.Println(user.Name)

	if err := client.SendEvent(ctx, "user.viewed", map[string]any{"id": 42}); err != nil {
		log.Fatal(err)
	}
}
```

| Option | Default |
|---|---|
| `InstanceID` | `default-id`; set a unique value for each instance |
| `InstanceGroup` | Same as `InstanceID` |
| `TLSConfig` | Empty, meaning plain TCP |
| `ConnectTimeout` | 10 seconds |
| `RequestTimeout` | 30 seconds |

If you call `Connect` again after a disconnect, repeat your `Listen` calls too;
the client does not restore subscriptions. A permission or rate limit rejection
(`UNAUTHORIZED`) is not returned as an error; the request times out instead.

## TypeScript

The source of the bundled TypeScript client says it is no longer maintained and
recommends the `Connection` class in `@ubs-platform/microservice-setup-util`.
That package lives outside this repository and is not covered by the table above.

The old client does not send an `AuthKey`, so it can only connect to a broker
with `REQUIRE_AUTH=false`:

```typescript
import { Engine5Connection } from "@engine5/client";

const connection = Engine5Connection.create({
  host: "localhost",
  port: 3535,
  instanceId: "users-service-1",
  instanceGroup: "users-service",
});

await connection.init();
await connection.listen("user.get", async () => ({ name: "Ada" }));
const user = await connection.sendRequest("user.get", { id: 42 });
await connection.sendEvent("user.viewed", { id: 42 });
```

Other differences: `sendEvent` does not send a `MessageId`, so AES cannot track
those events. `RESPONSE_ERROR` is not handled; a request without a listener times
out after 30 seconds.

## `e5-client-demo`

`cmd/e5-client-demo` does not connect to the broker; it only prints the settings
it read.
