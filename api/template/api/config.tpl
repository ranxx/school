package config

import (
	{{.authImport}}

	"school/config"
)

type Config struct {
	rest.RestConf
	{{.auth}}
	{{.jwtTrans}}
	Redis config.Redis
}
