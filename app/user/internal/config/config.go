package config

import (
	"github.com/zeromicro/go-zero/zrpc"

	c "school/config"
)

type Config struct {
	zrpc.RpcServerConf
	Jwt      c.Auth
	Rds      c.Redis
	Postgres c.Postgres
}
