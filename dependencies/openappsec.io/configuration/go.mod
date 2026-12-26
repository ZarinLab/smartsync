module openappsec.io/configuration

go 1.26.0

require (
	github.com/spf13/cast v1.11.0
	github.com/spf13/viper v1.21.0
	openappsec.io/errors v0.7.0
	openappsec.io/httputils v0.11.1
	openappsec.io/log v0.9.0
)

require (
	github.com/fsnotify/fsnotify v1.10.1 // indirect
	github.com/go-viper/mapstructure/v2 v2.6.0 // indirect
	github.com/pelletier/go-toml/v2 v2.4.3 // indirect
	github.com/sagikazarmark/locafero v0.12.0 // indirect
	github.com/sirupsen/logrus v1.10.2 // indirect
	github.com/spf13/afero v1.16.1 // indirect
	github.com/spf13/pflag v1.1.0 // indirect
	github.com/subosito/gotenv v1.6.0 // indirect
	go.yaml.in/yaml/v3 v3.0.6 // indirect
	golang.org/x/sys v0.51.0 // indirect
	golang.org/x/text v0.45.0 // indirect
	golang.org/x/xerrors v0.0.0-20240903120638-7835f813f4da // indirect
	openappsec.io/ctxutils v0.5.0 // indirect
)

replace openappsec.io/ctxutils => ../ctxutils

replace openappsec.io/errors => ../errors

replace openappsec.io/httputils => ../httputils

replace openappsec.io/log => ../log
