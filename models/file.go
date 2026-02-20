package models

import (
	"chong_backend_golang/dao"
	"errors"

	"gorm.io/gorm"
)

type File struct {
	// Id        int    `gorm:"primaryKey"`
	// Username  string `gorm:"not null;unique"`
	// Email     string `gorm:"not null;unique"`
	// Password  string `gorm:"not null"`
	// CreatedAt time.Time
	// UpdatedAt time.Time
	Id       int
	Hash     string
	FilePath string
}

func (File) TableName() string {
	return "file"
}

func CheckFileExistedByHash(hash string) (*File, error) {
	var file File
	err := dao.Db.Where("hash = ?", hash).First(&file).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &file, nil
}
