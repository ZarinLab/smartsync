# Build SmartSync

[Overview](README.md) · [Operations](docs/operations.md) · [Contributing](CONTRIBUTING.md)

Use a clean checkout or the source archive from the [latest release](https://github.com/ZarinLab/smartsync/releases/latest). Keep `dependencies/` with the source. It contains local Go modules referenced by [go.mod](go.mod).

## Published image

The [public Linux amd64 image](https://github.com/ZarinLab/smartsync/pkgs/container/smartsync) uses the checked-in runtime pins. Deploy by digest and verify the [Kubernetes settings](docs/operations.md#private-kubernetes-deployment) before upgrading.

```sh
docker pull --platform linux/amd64 ghcr.io/zarinlab/smartsync@sha256:a6ada00fcbfb966d2d54dab1af470f49e48a4afe78efbb22f1f26db9c4e009a0
```

## Verify a release

Download the named source archive and `SHA256SUMS` into an empty directory. On Linux, run these commands from that directory.

```sh
sha256sum -c SHA256SUMS
tar -xzf smartsync-v0.1.3-source.tar.gz
cd smartsync-v0.1.3
```

## Build and test the image

Use Docker with BuildKit on Linux amd64 or with amd64 emulation. The [Dockerfile](build/package/Dockerfile) pins the frontend, Go 1.27.5 builder and Alpine runtime by digest. Staging requires the image registry, Go module proxy, checksum service and Alpine package repositories. The Go checks and compilation run with networking disabled.

```sh
docker build --platform linux/amd64 -f build/package/Dockerfile -t smartsync:check .
./scripts/smoke.sh smartsync:check
```

The smoke test starts a non-root container with temporary storage and no uplink. It checks both probes on 8081 and 8080 and a clean stop on SIGTERM. It makes no requests to a real learning store.

On a disposable Linux Docker host, [the paired test](scripts/test-pair.sh) pulls the reviewed Shared Files digest, creates an internal bridge and checks both agents’ contributions to indicator and type records across two synthetic windows. Run `scripts/test-pair.sh smartsync:check` after building that local tag. The host must be able to reach the bridge directly. This test requires no cloud registration.

The same job seeds an existing score of 10 and runs four additional windows on one asset. With ten distinct ordinary sources in full agreement, Type gains 25 per window. Indicators gains approximately 52.4 because its minimum source count is three. The test checks each score and its confidence flag, repeats sources within and across agents, and resubmits the same window while the merger is running. Repeating a single source must never meet the minimum. This checks immediate retries within the active lock lifetime. It makes no guarantee about replay after a restart.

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

## Stable publication

A reviewed change to `VERSION` on protected `main` declares a release.
Use a higher stable version without a leading v. The Main workflow requires
the build and security workflows, then builds, smoke-tests and scans the
candidate again before pushing the Linux amd64 image. It checks the pulled
image ID and publishes the source archive, `IMAGE` (the registry digest)
and `SHA256SUMS` for the same commit. No registry credentials are needed
for consumers. Pull the digest in the verified release's `IMAGE` file.
Deployment examples stay pinned until their upgrade is tested.

An unchanged version skips publication. If publication fails after an image
or tag exists, inspect the partial release before choosing a fresh version.
Never repoint a published tag.
