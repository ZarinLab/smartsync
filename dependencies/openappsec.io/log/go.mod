module openappsec.io/log

go 1.26.0

require (
	github.com/sirupsen/logrus v1.10.2
	openappsec.io/ctxutils v0.5.0
	openappsec.io/errors v0.7.0
)

require (
	golang.org/x/sys v0.51.0 // indirect
	golang.org/x/xerrors v0.0.0-20240903120638-7835f813f4da // indirect
)

replace openappsec.io/ctxutils => ../ctxutils

replace openappsec.io/errors => ../errors
