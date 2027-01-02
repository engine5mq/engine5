# Development and releases

[Türkçe](./development.tr.md) · [Home](../readme.md)

## Repository layout

| Path | Contents |
|---|---|
| `cmd/engine5`, `internal/server` | Broker |
| `cmd/aes`, `internal/aes`, `internal/e5dbase` | AES and its database layer |
| `cmd/e5-tap` | Tool for following the exhaust stream |
| `internal/common` | Environment variables and settings |
| `clients/` | Go and TypeScript clients |

## Building and testing

You need Go `1.24.4` or newer. AES tests use SQLite, so they also need CGO and a
C compiler.

```bash
go build ./...
go test ./...
```

The MySQL test is skipped by default. To run it, set `E5_AES_TEST_MYSQL_DSN` to
the DSN of an **empty test database**.

## Releasing images

Both images share the `IMAGE_TAG` version in [release.env](../release.env).

```bash
./build-push-docker.sh                      # build and push both images
TARGETS="aes" ./build-push-docker.sh        # AES only
PUSH=false ./build-push-docker.sh           # build check, no push
```

The script **pushes to the registry** by default. On Jenkins, `Jenkinsfile` builds
both images; `jenkins/engine5.Jenkinsfile` and `jenkins/aes.Jenkinsfile` build one
each.

## Updating the documentation

- Engine5 and AES pages live in `docs/engine5` and `docs/aes`.
- Every page has a `tr` and an `en` version with the same filename; update both.
- When a version changes, update the image tags in the installation pages.
- When a limitation is fixed, remove it from the "Known limitations" sections.
