package main

import (
	"chong_backend_golang/redisClient"
	"chong_backend_golang/router"
	"log"
	"os"
)

func main() {
	if err := redisClient.Init(); err != nil {
		log.Fatalf("redis init failed: %v", err)
	}
	addr := getServerAddr()
	r := router.Router()
	r.Run(addr)
}

// getServerAddr 从环境变量读取服务地址，便于不同环境配置
// 优先级: SERVER_ADDR > PORT > 默认 ":8888"
func getServerAddr() string {
	if v := os.Getenv("SERVER_ADDR"); v != "" {
		return v
	}
	if v := os.Getenv("PORT"); v != "" {
		return ":" + v
	}
	return ":8888"
}
