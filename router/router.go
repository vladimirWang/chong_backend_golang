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
			// 使用 "" 匹配 /go_api/user，避免 /user 被重定向到 /user/ 导致 Authorization 丢失
			userApi.GET("/", func(ctx *gin.Context) {
				(&controller.UserController{}).GetUser(ctx)
			})

			userApi.POST("/upload", func(ctx *gin.Context) {
				(&controller.UserController{}).UploadFile(ctx)
			})
			userApi.GET("/checkFileExisted/:hash", func(ctx *gin.Context) {
				(&controller.UserController{}).CheckFileExistedByHash(ctx)
			})
			userApi.GET("/info/:id", func(ctx *gin.Context) {
				(&controller.UserController{}).GetUserInfo(ctx)
			})
			userApi.POST("/createHash", func(ctx *gin.Context) {
				(&controller.UserController{}).CreateHash(ctx)
			})
			userApi.POST("/uploadChunk", func(ctx *gin.Context) {
				(&controller.UserController{}).UploadChunks(ctx)
			})

			userApi.POST("/mergeChunks", func(ctx *gin.Context) {
				(&controller.UserController{}).MergeChunks(ctx)
			})
		}
	}

	return r
}
