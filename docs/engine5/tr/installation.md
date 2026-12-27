# Engine5 kurulumu

[English](../en/installation.md) · [Engine5](./README.md)

## Docker

İmaj adı `hcangunduz/engine5`, güncel sürüm [release.env](../../../release.env)
içindeki `IMAGE_TAG` değeridir. İmaj `linux/amd64`, `linux/arm64` ve
`linux/arm/v7` için derlenir.

Yerel geliştirme için TLS ve auth kapalı örnek:

```yaml
services:
  engine5:
    image: hcangunduz/engine5:0.0.20-alpha
    environment:
      ENABLE_TLS: "false"
      REQUIRE_AUTH: "false"
    ports:
      - "127.0.0.1:3535:3535"
```

TLS ve auth açık örnek:

```yaml
services:
  engine5:
    image: hcangunduz/engine5:0.0.20-alpha
    environment:
      AUTH_SECRET: ${AUTH_SECRET}
      TLS_CERT_FILE: /certs/server.crt
      TLS_KEY_FILE: /certs/server.key
    volumes:
      - ./certs:/certs:ro
    ports:
      - "3535:3535"
```

Container root olmayan `engine5user` ile çalışır; bu kullanıcının sertifika ve
anahtar dosyalarını okuyabilmesi gerekir.

İmajdaki healthcheck 30 saniyede bir `/engine5 --health-check` çalıştırır ve
broker portuna TCP bağlantısı açıp kapatır. Bu kontroller exhaust'ta
`CLIENT_CONNECTING` ve `CLIENT_CLOSING` olarak görünür, AES de bunları kaydeder.

`0.0.19-alpha` ve önceki imajlarda healthcheck çalışmaz ve container'ı
`unhealthy` gösterir; `healthcheck: { disable: true }` ile kapatabilirsiniz.

### `docker-compose.secure.yml`

Depodaki [docker-compose.secure.yml](../../../docker-compose.secure.yml) salt
okunur dosya sistemi ve kısıtlı yetkiler içeren bir başlangıç örneğidir.
Kullanmadan önce:

- `nginx` servisi depoda bulunmayan bir `nginx.conf` bekler. Dosyayı ekleyin
  veya yalnızca `engine5go` servisini başlatın.
- Container `1001` kullanıcısıyla çalışır; sertifikaları okuyabildiğinden emin olun.
- `.env` içindeki sertifika yollarını container'daki `/app/certs` klasörüne göre verin.

## Kaynak koddan derleme

`go.mod` içindeki Go sürümü (`1.24.4`) veya daha yenisi gerekir.

```bash
go build -o engine5-server ./cmd/engine5
ENABLE_TLS=false REQUIRE_AUTH=false ./engine5-server
```

## Sertifikalar

TLS varsayılan olarak açıktır ve sertifika bulunamazsa broker başlamaz.
Geliştirme için self-signed sertifika üretin:

```bash
./generate_certs.sh
```

Script `certs/` altına CA, sunucu ve client sertifikalarını yazar. Sunucu
sertifikası `localhost`, `127.0.0.1` ve `::1` için geçerlidir, süresi 365 gündür.

```bash
TLS_CERT_FILE=./certs/server.crt \
TLS_KEY_FILE=./certs/server.key \
AUTH_SECRET="$(openssl rand -base64 32)" \
go run ./cmd/engine5
```

Bu örnekte anahtar ekrana yazılmaz. Client'lara vermek için anahtarı önce
üretip bir secret yöneticisinde saklayın.

Production'da kendi kurumunuzun veya genel bir CA'nın sertifikasını kullanın.
