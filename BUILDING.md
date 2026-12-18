# Build SmartSync for Linux

Build a Linux amd64 server from a clean checkout on a Linux amd64 machine.
The commands below target revision `8e4d8b67297c6ac3e9b266c32b0fd1a04b36e67b`.
Use Go 1.26.12 and keep the repository's `dependencies/` directory with
the source. The module file resolves several imports there.

## Prepare the module cache

Run these commands in Bash at the repository root with access to a trusted
Go module proxy. Use your approved proxy URL if your network requires one.
There is no direct VCS fallback. Keep the same shell for both stages.

```bash
set -euo pipefail
out=$(mktemp -d)
export GOWORK=off GOTOOLCHAIN=local GOENV=off
export GOOS=linux GOARCH=amd64 CGO_ENABLED=0
export GOPATH="$out/gopath" GOMODCACHE="$out/gopath/pkg/mod"
export GOPROXY=https://proxy.golang.org GOVCS='*:off'
sha256sum go.mod go.sum > "$out/modules.sha256"
go list -mod=readonly -deps ./... > "$out/packages.txt"
sha256sum -c "$out/modules.sha256"
```

## Compile without network access

Disconnect the build environment from the network after staging the source,
toolchain and module cache. Keep checksum verification enabled during
preparation. A missing dependency should stop the offline build.

```bash
export GOPROXY=off
go build -mod=readonly -trimpath -buildvcs=false -ldflags='-w -s' \
  -o "$out/smartsync.linux-amd64" ./cmd/server
go test -mod=readonly -buildvcs=false ./...
sha256sum -c "$out/modules.sha256"
go version -m "$out/smartsync.linux-amd64"
sha256sum "$out/smartsync.linux-amd64"
```

Check the printed build settings for `GOOS=linux`, `GOARCH=amd64` and
`CGO_ENABLED=0`. Packages that report `[no test files]` received a
compilation check only. The executable stays in the temporary output
directory. These steps do not start a service, build an image or publish
anything.
