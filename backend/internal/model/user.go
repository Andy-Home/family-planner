package model

import "gorm.io/gorm"

type User struct {
	gorm.Model
	FamilyID     uint   `gorm:"index;not null"`
	Username     string `gorm:"type:varchar(50);uniqueIndex;not null"`
	PasswordHash string `gorm:"type:varchar(255);not null"`
	DisplayName  string `gorm:"type:varchar(50);not null"`
	Role         string `gorm:"type:varchar(20);not null;default:'member'"`
	Permissions  string `gorm:"type:text"` // JSON 数组字符串
}
