# Build SmartSync

[Overview](README.md) · [Operations](docs/operations.md) · [Contributing](CONTRIBUTING.md)

Use a clean checkout or the source archive from the [latest release](https://github.com/ZarinLab/smartsync/releases/latest). Keep `dependencies/` with the source. It contains local Go modules referenced by [go.mod](go.mod).

## Published image

The [public Linux amd64 image](https://github.com/ZarinLab/smartsync/pkgs/container/smartsync) uses the v0.1.0 Go source with BusyBox, busybox-binsh and ssl_client updated to `1.38.0-r13` in the runtime layer. The original v0.1.0 source archive predates that runtime update. Use the immutable digest for deployments.

```sh
docker pull --platform linux/amd64 ghcr.io/zarinlab/smartsync@sha256:858d4ac749bb72f916eb6a5a4735590d5f7b9632cd85f405e9f52d782ee54678
```

## Verify a release

Download the named source archive and `SHA256SUMS` into an empty directory. On Linux, run these commands from that directory.

```sh
sha256sum -c SHA256SUMS
tar -xzf smartsync-v0.1.0-source.tar.gz
cd smartsync-v0.1.0
```

## Build and test the image

Use Docker with BuildKit on Linux amd64 or with amd64 emulation. The [Dockerfile](build/package/Dockerfile) pins the frontend, Go 1.27.5 builder and Alpine runtime by digest. Staging requires the image registry, Go module proxy, checksum service and Alpine package repositories. The Go checks and compilation run with networking disabled.

```sh
docker build --platform linux/amd64 -f build/package/Dockerfile -t smartsync:check .
./scripts/smoke.sh smartsync:check
```

The smoke test starts a non-root container with temporary storage and no uplink. It checks liveness on port 80, readiness on 8080 and a clean stop on SIGTERM. It makes no requests to a real learning store.

## Build without Docker

On Linux amd64, stage Go 1.27.5 and the modules in a clean environment. Run from the source root in the same shell. The example uses the public Go proxy without a direct VCS fallback. Use an approved mirror if required.

```sh
set -eu
export GOENV=off GOTOOLCHAIN=local GOWORK=off GOVCS='*:off'
export GOPROXY=https://proxy.golang.org
work=$(mktemp -d)
export GOPATH="$work/go" GOMODCACHE="$work/go/pkg/mod"
sha256sum go.mod go.sum > "$work/modules.sha256"
go mod download
go mod verify
sha256sum -c "$work/modules.sha256"
```

Disconnect the build environment after staging. The [check script](scripts/check.sh) disables module downloads and CGO, checks formatting, runs vet and tests, then builds a native executable without local source paths or VCS metadata.

```sh
export GOPROXY=off
./scripts/check.sh
sha256sum -c "$work/modules.sha256"
sha256sum out/smartsync
```

Confirm `GOOS=linux`, `GOARCH=amd64` and `CGO_ENABLED=0` in the printed build settings. Preserve the [configuration files](configs/bootstrapConfig.yaml) and [error catalogue](configs/error-responses.json) under `configs/` in the working directory. Review the [runtime settings](docs/operations.md) before starting a service.
