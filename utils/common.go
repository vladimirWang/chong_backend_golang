package utils

import (
	"os"
	"strings"
)

const (
	defaultBaseURL = "http://localhost:8888"
)

// getPublicBaseURL 供前端访问接口和静态资源的域名/基础 URL，需与 PUBLIC_BASE_URL 环境变量一致
func GetPublicBaseURL() string {
	if v := os.Getenv("PUBLIC_BASE_URL"); v != "" {
		return strings.TrimSuffix(v, "/")
	}
	return defaultBaseURL
}
