package svc

import (
	"school/app/user/internal/config"
	"school/migrate"
	"school/pkg/db"
	"school/pkg/dlock"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type ServiceContext struct {
	Config config.Config
	Redis  redis.UniversalClient
	DB     *gorm.DB
	Dlock  dlock.Locker
}

func NewServiceContext(c config.Config) *ServiceContext {
	rds := db.InitRedis(c.Rds)
	pg := db.InitPostgres(c.Postgres)
	migrate.InitAutoMigrate(pg)
	return &ServiceContext{
		Config: c,
		Redis:  rds,
		DB:     pg,
		Dlock:  dlock.NewLocker(rds),
	}
}
