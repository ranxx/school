package db

import (
	"context"
	"crypto/tls"
	"time"

	"school/config"

	"github.com/redis/go-redis/v9"
)

var redisDB *redis.Client

// InitRedis init redis
func InitRedis(rc config.Redis) *redis.Client {
	opts := &redis.Options{
		Addr:     rc.Host,
		Password: rc.Pwd,
		DB:       rc.DB,
	}

	if rc.TLS {
		opts.TLSConfig = &tls.Config{
			InsecureSkipVerify: true,
		}
	}
	redisDB = redis.NewClient(opts)

	ctx, cancel := context.WithTimeout(context.TODO(), time.Second*5)
	defer cancel()
	if _, err := redisDB.Ping(ctx).Result(); err != nil {
		panic(err)
	}

	return redisDB
}

// Redis ...
func Redis() *redis.Client {
	return redisDB
}
