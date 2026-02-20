package models

import "chong_backend_golang/dao"

type User struct {
	// Id        int    `gorm:"primaryKey"`
	// Username  string `gorm:"not null;unique"`
	// Email     string `gorm:"not null;unique"`
	// Password  string `gorm:"not null"`
	// CreatedAt time.Time
	// UpdatedAt time.Time
	Id       int
	Username string
}

func (User) TableName() string {
	return "user"
}

func GetUserTest(id int) (User, error) {
	var user User
	err := dao.Db.Where("id = ?", id).First(&user).Error
	return user, err
}
