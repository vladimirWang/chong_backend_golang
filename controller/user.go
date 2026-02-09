package controller

import (
	"chong_backend_golang/utils"
	"fmt"
	"net/http"
	"os"
	"path/filepath"

	"github.com/gin-gonic/gin"
)

const uploads = "uploads"

type UserController struct{}

func (u *UserController) GetUser(c *gin.Context) {
	c.String(http.StatusOK, "user get")
}

func (u *UserController) UploadFile(c *gin.Context) {
	file, err := c.FormFile("file")

	safeMain, ext, err := utils.SanitizeFilename(file.Filename)
	fmt.Println("----safeMain---", safeMain)
	fmt.Println("----ext----", ext)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "参数异常: " + err.Error(),
			"code":    -1,
		})
		return
	}
	// TODO file.Close
	// defer file.Close()

	if err := EnsureUpload(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "服务器内部异常: " + err.Error(),
			"code":    -1,
		})
	}

	storageFilename := utils.GenerateUUID() + ext

	filePath := filepath.Join(uploads, storageFilename)
	if err := c.SaveUploadedFile(file, filePath); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "服务器内部异常",
			"code":    0,
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "上传成功: " + file.Filename + "; filePath: " + filePath,
		"code":    0,
	})

}

func EnsureUpload() error {
	return os.MkdirAll(uploads, 0755)
}
