package db

import (
	"time"

	"school/config"
	"school/pkg/log"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var postgresDB *gorm.DB
var postgresDebugDB *gorm.DB
var postgresDebug bool

// InitPostgres 初始化
func InitPostgres(rc config.Postgres) *gorm.DB {
	var err error
	postgresDB, err = gorm.Open(postgres.Open(rc.Dsn), &gorm.Config{CreateBatchSize: 500})
	if err != nil {
		log.Logrus().Panic("数据库链接错误")
	}
	sqlDB, _ := postgresDB.DB()
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(100)
	sqlDB.SetConnMaxLifetime(59 * time.Second)
	postgresDebugDB = postgresDB.Debug()
	return postgresDB
}

// GetPostgres ...
func GetPostgres() *gorm.DB {
	if postgresDebug {
		return postgresDebugDB
	}
	return postgresDB
}

// SetPostgresDebug ...
func SetPostgresDebug(ok bool) {
	postgresDebug = ok
}
