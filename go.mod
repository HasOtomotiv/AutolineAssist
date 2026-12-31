module AutolineAssist

go 1.26.0

// Go files of npm packages are not part of this module.
ignore ./webui/node_modules

require (
	github.com/BurntSushi/toml v1.6.0
	github.com/NetYazilim/edoc-bridge v0.0.0
	github.com/alexbrainman/odbc v0.0.0-20261208063826-a1826c3cff41
	github.com/jmoiron/sqlx v1.4.0
	github.com/labstack/echo/v5 v5.5.0
	github.com/sirupsen/logrus v1.10.2
	golang.org/x/sys v0.51.0
	golang.org/x/text v0.45.0
)

require github.com/hooklift/gowsdl v0.5.0 // indirect

require golang.org/x/time v0.15.0 // indirect

replace github.com/NetYazilim/edoc-bridge => ../edoc-bridge
