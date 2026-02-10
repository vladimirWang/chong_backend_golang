package router

import (
	"chong_backend_golang/controller"
	"chong_backend_golang/middlewares"

	"github.com/gin-gonic/gin"
)

func Router() *gin.Engine {
	r := gin.Default()

	// 静态资源：通过 /uploads/* 访问 uploads 目录下的图片等文件
	r.Static("/uploads", "./uploads")

	api := r.Group("/go_api")

	{
		userApi := api.Group("/user", middlewares.AuthMiddleware())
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
