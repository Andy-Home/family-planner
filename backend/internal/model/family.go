package model

import "gorm.io/gorm"

type Family struct {
	gorm.Model
	Name string `gorm:"type:varchar(50);not null"`
}

type FamilySettings struct {
	gorm.Model
	FamilyID             uint `gorm:"uniqueIndex;not null"`
	DefaultPointsPerTodo int  `gorm:"default:1"`
}

type RewardPointLog struct {
	gorm.Model
	FamilyID    uint   `gorm:"index;not null"`
	ChildUserID uint   `gorm:"index;not null"`
	TodoID      uint   `gorm:"index;not null"`
	TemplateID  uint   `gorm:"index;default:0"`
	Points      int    `gorm:"not null"`
	Title       string `gorm:"type:varchar(200)"`
}
