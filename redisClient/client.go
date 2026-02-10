package redisClient

import (
	"chong_backend_golang/global"
	"context"
	"os"
	"strconv"

	"github.com/redis/go-redis/v9"
)

const (
	defaultRedisAddr = "localhost:6379"
	defaultRedisDB   = 0
)

// Init 根据环境变量创建 Redis 客户端并绑定到 global.RedisClient
// 环境变量: REDIS_ADDR, REDIS_PASSWORD, REDIS_DB
func Init() error {
	addr := os.Getenv("REDIS_ADDR")
	if addr == "" {
		addr = defaultRedisAddr
	}
	password := os.Getenv("REDIS_PASSWORD")
	db := defaultRedisDB
	if v := os.Getenv("REDIS_DB"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			db = n
		}
	}

	global.RedisClient = redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: password,
		DB:       db,
	})

	ctx := context.Background()
	return global.RedisClient.Ping(ctx).Err()
}
