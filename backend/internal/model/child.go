package model

import "gorm.io/gorm"

type Child struct {
	gorm.Model
	FamilyID uint   `gorm:"index;not null;default:0"`
	Name     string `gorm:"type:varchar(50);not null"`
}
