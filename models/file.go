package models

import (
	"chong_backend_golang/dao"
	"errors"

	"gorm.io/gorm"
)

type FileHash struct {
	Id       int    `gorm:"column:id;primaryKey;autoIncrement"`
	Hash     string `gorm:"column:hash"`
	FilePath string `gorm:"column:filePath"`
}

func (FileHash) TableName() string {
	return "FileHash"
}

func CheckFileExistedByHash(hash string) (*FileHash, error) {
	var file FileHash
	err := dao.Db.Where("hash = ?", hash).First(&file).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &file, nil
}

func CreateHash(hash string, filePath string) (int, error) {
	fileHash := FileHash{Hash: hash, FilePath: filePath}

	err := dao.Db.Create(&fileHash).Error
	if err != nil {
		return 0, err
	}
	return fileHash.Id, nil
}
