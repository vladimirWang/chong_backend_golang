package global

import (
	"github.com/redis/go-redis/v9"
)

// RedisClient 全局 Redis 客户端，在 main 中通过 redisclient.Init() 初始化后使用
var RedisClient *redis.Client
