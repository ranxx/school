package svc

import (
	"school/api/internal/config"
	"school/api/internal/middleware"
	"school/app/user/userservice"
	"school/migrate"
	"school/pkg/captcha"
	"school/pkg/db"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/zeromicro/go-zero/rest"
	"github.com/zeromicro/go-zero/zrpc"
	"gorm.io/gorm"
)

// ServiceContext holds the dependencies for the service
type ServiceContext struct {
	Config    config.Config
	Authority rest.Middleware
	UserRPC   userservice.UserService
	Redis     redis.UniversalClient
	Postgres  *gorm.DB
	Captcha   captcha.Captchaer
}

// NewServiceContext creates a new ServiceContext with the given config
func NewServiceContext(c config.Config) *ServiceContext {
	rds := db.InitRedis(c.Redis)
	pg := db.InitPostgres(c.Postgres)
	migrate.InitAutoMigrate(pg)
	return &ServiceContext{
		Config:    c,
		Authority: middleware.NewAuthorityMiddleware(rds, pg, c.Auth).Handle,
		UserRPC: userservice.NewUserService(zrpc.MustNewClient(c.UserRpc,
			zrpc.WithTimeout(time.Second*10),
		)),
		Redis:    rds,
		Postgres: pg,
		Captcha:  captcha.NewCaptcha(rds),
	}
}
