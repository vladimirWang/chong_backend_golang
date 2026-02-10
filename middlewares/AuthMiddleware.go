package middlewares

import (
	"chong_backend_golang/global"
	"context"
	"encoding/json"
	"net/http"

	"github.com/gin-gonic/gin"
)

type UserPayload struct {
	UserId   int32  `json:"userId"`
	Email    string `json:"email"`
	Username string `json:"username"`
	Exp      string `json:"exp"`
}

func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		token := c.GetHeader("Authorization")
		if token == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			c.Abort()
			return
		}
		tokenValue, err := global.RedisClient.Get(context.Background(), "token:"+token).Result()
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			c.Abort()
			return
		}
		var userPayload UserPayload
		if err := json.Unmarshal([]byte(tokenValue), &userPayload); err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			c.Abort()
			return
		}
		c.Next()
	}
}
