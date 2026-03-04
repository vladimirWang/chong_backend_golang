package config

import "os"

// GetMysqldb 返回 MySQL DSN，优先从环境变量 MYSQL_DSN 读取（便于 Docker 等环境）
// 格式: user:password@tcp(host:port)/dbname?charset=utf8mb4&parseTime=True&loc=Local
func GetMysqldb() string {
	if v := os.Getenv("MYSQL_DSN"); v != "" {
		return v
	}
	return "root:123456@tcp(127.0.0.1:3306)/gallary_development?charset=utf8mb4&parseTime=True&loc=Local"
}

// Mysqldb 兼容旧代码，建议改用 GetMysqldb()
var Mysqldb = GetMysqldb()
