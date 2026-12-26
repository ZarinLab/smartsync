module openappsec.io/kafka

go 1.26.0

require (
	github.com/opentracing/opentracing-go v1.2.0
	github.com/segmentio/kafka-go v0.4.51
	github.com/uber/jaeger-client-go v2.30.0+incompatible
	openappsec.io/errors v0.7.0
	openappsec.io/log v0.9.0
	openappsec.io/tracer v0.5.0
)

require (
	github.com/klauspost/compress v1.21.0 // indirect
	github.com/pierrec/lz4/v4 v4.2.0 // indirect
	github.com/pkg/errors v0.9.1 // indirect
	github.com/sirupsen/logrus v1.10.2 // indirect
	github.com/uber/jaeger-lib v2.4.1+incompatible // indirect
	go.uber.org/atomic v1.12.0 // indirect
	golang.org/x/sys v0.51.0 // indirect
	golang.org/x/xerrors v0.0.0-20240903120638-7835f813f4da // indirect
	openappsec.io/ctxutils v0.5.0 // indirect
)

replace openappsec.io/ctxutils => ../ctxutils

replace openappsec.io/errors => ../errors

replace openappsec.io/log => ../log

replace openappsec.io/tracer => ../tracer
