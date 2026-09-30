package model

import "gorm.io/gorm"

type Family struct {
	gorm.Model
	Name string `gorm:"type:varchar(50);not null"`
}
