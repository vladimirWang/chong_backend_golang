package controller

import (
	"chong_backend_golang/models"
	"chong_backend_golang/utils"
	"fmt"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

const (
	uploads        = "uploads"
	defaultBaseURL = "http://localhost:8888"
)

// getPublicBaseURL 供前端访问接口和静态资源的域名/基础 URL，需与 PUBLIC_BASE_URL 环境变量一致
func getPublicBaseURL() string {
	if v := os.Getenv("PUBLIC_BASE_URL"); v != "" {
		return strings.TrimSuffix(v, "/")
	}
	return defaultBaseURL
}

type UserController struct{}

func (u *UserController) GetUser(c *gin.Context) {
	c.String(http.StatusOK, "user get")
}

type UploadFileReq struct {
	Hash string                `form:"hash" binding:"required"`
	File *multipart.FileHeader `form:"file" binding:"required"`
}

func (u *UserController) UploadFile(c *gin.Context) {
	var req UploadFileReq
	if err := c.ShouldBind(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "参数异常: " + err.Error(),
			"code":    -1,
		})
		return
	}

	hash := req.Hash
	file := req.File
	// 检查这个hash是否已经存在
	fileHash, err := models.CheckFileExistedByHash(hash)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "服务器内部异常",
			"code":    -1,
		})
		return
	}

	baseUrl := getPublicBaseURL()
	if fileHash != nil {
		c.JSON(http.StatusOK, gin.H{
			"message": "上传成功",
			"code":    200,
			"data": gin.H{
				"filePath": fileHash.FilePath,
				"baseUrl":  baseUrl,
			},
		})
		return
	}

	// 获取文件名和扩展名
	_, ext, err := utils.SanitizeFilename(file.Filename)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "参数异常: " + err.Error(),
			"code":    -1,
		})
		return
	}

	if err := EnsureUpload(uploads); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "服务器内部异常: " + err.Error(),
			"code":    -1,
		})
		return
	}

	storageFilename := utils.GenerateUUID() + ext
	filePath := filepath.Join(uploads, storageFilename)
	if err := c.SaveUploadedFile(file, filePath); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "服务器内部异常",
			"code":    0,
		})
		return
	}

	// 将文件信息存入数据库
	_, err = models.CreateHash(hash, filePath)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "服务器内部异常",
			"code":    -1,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "上传成功",
		"code":    200,
		"data": gin.H{
			"filePath": filePath,
			"baseUrl":  baseUrl,
		},
	})
}

func EnsureUpload(targetDir string) error {
	return os.MkdirAll(targetDir, 0755)
}

func (u *UserController) GetUserInfo(c *gin.Context) {
	idStr := c.Param("id")
	id, _ := strconv.Atoi(idStr)
	user, err := models.GetUserTest(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "服务器内部异常",
			"code":    -1,
		})
	}
	c.JSON(http.StatusOK, gin.H{
		"data":    user,
		"message": "获取用户信息成功",
		"code":    200,
	})

}

func (u *UserController) CheckFileExistedByHash(c *gin.Context) {
	hash := c.Param("hash")
	file, err := models.CheckFileExistedByHash(hash)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "服务器内部异常",
			"code":    -1,
		})
		return
	}
	if file != nil {
		c.JSON(http.StatusOK, gin.H{
			"data": gin.H{
				"existed":  true,
				"filePath": file.FilePath,
				"baseUrl":  getPublicBaseURL(),
			},
			"message": "文件上传成功",
			"code":    200,
		})
	} else {
		c.JSON(http.StatusOK, gin.H{
			"data": gin.H{
				"existed":  false,
				"filePath": "",
			},
			"message": "文件上传成功",
			"code":    200,
		})
	}

}

// CreateHashReq createHash 接口的 JSON 入参
type CreateHashReq struct {
	FilePath string `json:"filePath"`
	Hash     string `json:"hash"`
}

func (u *UserController) CreateHash(c *gin.Context) {
	var req CreateHashReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "参数异常: " + err.Error(),
			"code":    -1,
		})
		return
	}
	hash := req.Hash
	filePath := req.FilePath
	id, err := models.CreateHash(hash, filePath)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "服务器内部异常",
			"code":    -1,
		})
		return
	}
	fmt.Println("----id----", id)
	// if file != nil {
	// 	c.JSON(http.StatusOK, gin.H{
	// 		"message": "文件已存在",
	// 		"code":    200,
	// 	})
	// 	return
	// }

	c.JSON(http.StatusOK, gin.H{
		"message": "创建哈希成功",
		"code":    200,
		"data": gin.H{
			"filePath": filePath,
			"hash":     hash,
		},
	})
}

type UploadChunkFileReq struct {
	Index string                `form:"index" binding:"required"`
	Hash  string                `form:"hash" binding:"required"` // 完整文件的hash
	File  *multipart.FileHeader `form:"file" binding:"required"`
}

func (u *UserController) UploadChunks(c *gin.Context) {
	var req UploadChunkFileReq
	if err := c.ShouldBind(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "参数异常: " + err.Error(),
			"code":    -1,
		})
		return
	}
	hash := req.Hash
	index := req.Index
	file := req.File

	// 获取文件名和扩展名
	_, ext, err := utils.SanitizeFilename(file.Filename)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "参数异常: " + err.Error(),
			"code":    -1,
		})
		return
	}

	// 创建存放分片文件的目录
	targetDir := uploads + "/" + hash
	if err := EnsureUpload(targetDir); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "服务器内部异常: " + err.Error(),
			"code":    -1,
		})
		return
	}
	fmt.Println("----ext----", ext)
	// 生成存储文件名
	// storageFilename := utils.GenerateUUID() + ext
	storageFilename := "chunk_" + index + ext
	filePath := filepath.Join(targetDir, storageFilename)
	// 保存分片文件
	if err := c.SaveUploadedFile(file, filePath); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "服务器内部异常",
			"code":    0,
		})
		return
	}
	// id, err := models.CreateHash(hash, filePath)
	// if err != nil {
	// 	c.JSON(http.StatusInternalServerError, gin.H{
	// 		"message": "服务器内部异常",
	// 		"code":    -1,
	// 	})
	// }
	c.JSON(http.StatusOK, gin.H{
		"message": "文件上传成功 chunk",
		"code":    200,
	})
}

type MergeChunksReq struct {
	Hash     string `json:"hash"`
	Filename string `json:"filename"`
}

func (u *UserController) MergeChunks(c *gin.Context) {
	var req MergeChunksReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "参数异常: " + err.Error(),
			"code":    -1,
		})
		return
	}
	hash := req.Hash
	fileName := req.Filename
	fmt.Println("---MergeChunks-hash----", hash)
	fmt.Println("---MergeChunks-fileName----", fileName)
	// chunks, err := models.GetChunksByHash(hash)
	// if err != nil {
	// 	c.JSON(http.StatusInternalServerError, gin.H{
	// 		"message": "服务器内部异常",
	// 		"code":    -1,
	// 	})
	// }
	c.JSON(http.StatusOK, gin.H{
		"message": "合并分片文件成功",
		"code":    200,
	})
}
