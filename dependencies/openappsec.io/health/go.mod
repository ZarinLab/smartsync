module openappsec.io/health

go 1.26.0

require (
	openappsec.io/errors v0.7.0
	openappsec.io/httputils v0.11.1
	openappsec.io/log v0.9.0
)

require (
	github.com/sirupsen/logrus v1.10.2 // indirect
	golang.org/x/sys v0.51.0 // indirect
	golang.org/x/xerrors v0.0.0-20240903120638-7835f813f4da // indirect
	openappsec.io/ctxutils v0.5.0 // indirect
)

replace openappsec.io/ctxutils => ../ctxutils

replace openappsec.io/errors => ../errors

replace openappsec.io/httputils => ../httputils

replace openappsec.io/log => ../log
