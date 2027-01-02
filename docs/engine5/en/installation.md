# Installing Engine5

[Türkçe](../tr/installation.md) · [Engine5](./README.md)

## Docker

The image is `hcangunduz/engine5`. The current version is the `IMAGE_TAG` value
in [release.env](../../../release.env). Images are built for `linux/amd64`,
`linux/arm64` and `linux/arm/v7`.

Local development, with TLS and authentication disabled:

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

With TLS and authentication enabled:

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

The container runs as the non-root user `engine5user`, which must be able to
read the certificate and key files.

The image's healthcheck runs `/engine5 --health-check` every 30 seconds, which
opens and closes a TCP connection to the broker port. These checks appear in the
exhaust as `CLIENT_CONNECTING` and `CLIENT_CLOSING`, and AES records them.

In images up to `0.0.19-alpha` the healthcheck does not work and marks the
container `unhealthy`; turn it off with `healthcheck: { disable: true }`.

### `docker-compose.secure.yml`

[docker-compose.secure.yml](../../../docker-compose.secure.yml) is a starting
point with a read-only filesystem and reduced privileges. Before using it:

- The `nginx` service expects an `nginx.conf` that is not in the repository. Add
  one, or start only the `engine5go` service.
- The container runs as user `1001`; make sure that user can read the certificates.
- Set the certificate paths in `.env` relative to `/app/certs` in the container.

## Building from source

You need the Go version in `go.mod` (`1.24.4`) or newer.

```bash
go build -o engine5-server ./cmd/engine5
ENABLE_TLS=false REQUIRE_AUTH=false ./engine5-server
```

## Certificates

TLS is enabled by default, and the broker does not start without a certificate.
Generate a self-signed one for development:

```bash
./generate_certs.sh
```

The script writes CA, server and client certificates to `certs/`. The server
certificate is valid for `localhost`, `127.0.0.1` and `::1` for 365 days.

```bash
TLS_CERT_FILE=./certs/server.crt \
TLS_KEY_FILE=./certs/server.key \
AUTH_SECRET="$(openssl rand -base64 32)" \
go run ./cmd/engine5
```

This example does not print the secret. To share it with clients, generate it
first and keep it in a secret manager.

In production, use a certificate from your organization's CA or a public CA.
