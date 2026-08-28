package model

import "gorm.io/gorm"

type Child struct {
    gorm.Model
    Name string `gorm:"type:varchar(50);uniqueIndex;not null"`
}