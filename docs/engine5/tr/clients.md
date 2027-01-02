# Client'lar

[English](../en/clients.md) · [Engine5](./README.md)

| | Go | TypeScript |
|---|---|---|
| Konum | [clients/go](../../../clients/go/client.go) | [clients/ts](../../../clients/ts/src/connection.ts) |
| Durum | Depoda | **Artık bakımı yapılmıyor** |
| TLS / mTLS | Var | Var |
| `AuthKey` | Var | **Yok** |
| Otomatik yeniden bağlanma | Yok | Var, 5 saniyede bir |
| Tüketim sonucu gönderme | **Yok** | **Yok** |
| `IsError` | Yok | Yok |

> **AES kullanıyorsanız:** İki client da `CONSUMING_SUCCESS` veya
> `CONSUMING_ERROR` göndermez ve event'in `MessageId` değerini callback'e vermez.
> `on_consumption_timeout: "try"` kuralında işlenmiş event'ler tekrar gönderilir.
> Tüketici tarafında bu mesajları gönderen bir client gerekir; bkz.
> [protokol](./protocol.md#tüketim-sonucu).

## Go

Modül adı `engine5` olduğundan paket `go get` ile doğrudan alınamaz. Depoyu
yanınıza klonlayıp `replace` kullanın:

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

	// Aynı callback event ve request'ler için çalışır;
	// request'te dönüş değeri cevap olarak gönderilir.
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

| Seçenek | Varsayılan |
|---|---|
| `InstanceID` | `default-id`; her instance için benzersiz bir değer verin |
| `InstanceGroup` | `InstanceID` ile aynı |
| `TLSConfig` | Boş, yani düz TCP |
| `ConnectTimeout` | 10 saniye |
| `RequestTimeout` | 30 saniye |

Bağlantı koptuktan sonra yeniden `Connect` çağırırsanız `Listen` çağrılarını da
tekrarlayın; client abonelikleri kendiliğinden yenilemez. İzin veya rate limit
reddi (`UNAUTHORIZED`) hata olarak dönmez, request timeout ile biter.

## TypeScript

Depodaki TypeScript client'ının kaynak kodunda bakımının bırakıldığı ve
`@ubs-platform/microservice-setup-util` içindeki `Connection` sınıfının
kullanılması gerektiği yazar. O paket bu deponun dışındadır; bu sayfadaki
özellik tablosu onu kapsamaz.

Eski client `AuthKey` göndermediği için yalnızca `REQUIRE_AUTH=false` olan bir
broker'a bağlanabilir:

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

Diğer farklar: `sendEvent` bir `MessageId` göndermez, bu yüzden AES bu event'leri
takip edemez. `RESPONSE_ERROR` işlenmez; dinleyicisi olmayan istek 30 saniyede
timeout olur.

## `e5-client-demo`

`cmd/e5-client-demo` broker'a bağlanmaz; yalnızca okuduğu ayarları yazdırır.
