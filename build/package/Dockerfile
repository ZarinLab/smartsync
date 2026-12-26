# syntax=docker/dockerfile:1.19.0@sha256:b6afd42430b15f2d2a4c5a02b919e98a525b785b1aaff16747d2f623364e39b6
FROM golang:1.27.5-alpine@sha256:8a75a689dd0c842764e6df05ff6d8a06fd2c2824f3668352f747bef28e6b39fa AS builder
WORKDIR /src
ENV CGO_ENABLED=0 GOTOOLCHAIN=local GOWORK=off GOPROXY=https://proxy.golang.org GOVCS=*:off
COPY go.mod go.sum ./
COPY dependencies/ ./dependencies/
RUN sha256sum go.mod go.sum > /tmp/modules.sha256 && \
    go mod download && go mod verify && sha256sum -c /tmp/modules.sha256
COPY cmd/ ./cmd/
COPY internal/ ./internal/
COPY models/ ./models/
COPY scripts/check.sh ./scripts/
RUN --network=none ./scripts/check.sh && sha256sum -c /tmp/modules.sha256

FROM alpine:3.25.1@sha256:deacde40308b959536d03736c06b3d40e090189155a25fe244ec5c606cf9dc2e
COPY --from=builder /src/out/smartsync /go/bin/app
COPY configs/ /configs/
COPY LICENSE /usr/share/licenses/openappsec/LICENSE
RUN apk add --no-cache busybox=1.38.0-r13 busybox-binsh=1.38.0-r13 ssl_client=1.38.0-r13 && \
    addgroup -g 10001 appuser && \
    adduser -D -H -u 10001 -G appuser appuser
RUN mkdir -m 0700 /tmp/cp && chown appuser:appuser /tmp/cp
USER 10001:10001
ENV APPSEC_MODE=standalone
EXPOSE 8081 8080
ENTRYPOINT ["/go/bin/app"]
