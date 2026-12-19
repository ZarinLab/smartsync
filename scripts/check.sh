#!/bin/sh
# The module cache must already be populated. Never fetch dependencies here.
set -eu
cd "$(dirname "$0")/.."
export GOENV=off GOWORK=off GOTOOLCHAIN=local GOPROXY=off CGO_ENABLED=0
unformatted=$(gofmt -l cmd internal models | sed "/wire_gen\\.go$/d")
if [ -n "$unformatted" ]; then
    printf 'Run gofmt on:\n%s\n' "$unformatted" >&2
    exit 1
fi
go vet -mod=readonly ./...
go test -mod=readonly -count=1 ./...
mkdir -p out
go build -mod=readonly -trimpath -buildvcs=false -ldflags='-w -s' -o out/smartsync ./cmd/server
go version -m out/smartsync
