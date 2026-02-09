package utils

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"unicode/utf8"
)

func SanitizeFilename(filename string) (safeMain string, ext string, err error) {
	// trim头尾
	filename = strings.TrimSpace(filename)
	if filename == "" {
		return "", "", errors.New("文件名不合法")
	}

	ext = filepath.Ext(filename)
	main := strings.TrimSuffix(filename, ext)
	main = strings.TrimSpace(main)

	// 5. 过滤非法字符（路径分隔符、系统禁止字符）
	unsafeChars := regexp.MustCompile(`[\\/:*?"<>|\r\n\t]`)
	main = unsafeChars.ReplaceAllString(main, "_")

	const maxMainLength = 100
	if utf8.RuneCountInString(main) > maxMainLength {
		main = string([]rune(main)[:maxMainLength])
	}

	return main, ext, nil
}

// 生成唯一UUID（简化版，也可使用github.com/google/uuid库）
func GenerateUUID() string {
	b := make([]byte, 16)
	_, err := rand.Read(b)
	if err != nil {
		return fmt.Sprintf("tmp_%d", os.Getpid())
	}
	return hex.EncodeToString(b)
}
