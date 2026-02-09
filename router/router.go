package router

import (
	"chong_backend_golang/controller"

	"github.com/gin-gonic/gin"
)

func Router() *gin.Engine {
	r := gin.Default()

	api := r.Group("/go_api")

	{
		userApi := api.Group("/user")
		{
			userApi.GET("/", func(ctx *gin.Context) {
				(&controller.UserController{}).GetUser(ctx)
			})

			userApi.POST("/upload", func(ctx *gin.Context) {
				(&controller.UserController{}).UploadFile(ctx)
			})
		}
	}

	return r
}
