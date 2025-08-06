package config

import (
	c "school/config"

	"github.com/zeromicro/go-zero/rest"
	"github.com/zeromicro/go-zero/zrpc"
)

type Config struct {
	rest.RestConf
	Auth     c.Auth
	Redis    c.Redis
	Postgres c.Postgres
	UserRpc  zrpc.RpcClientConf
}
