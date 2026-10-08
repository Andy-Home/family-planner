package model

import (
	"time"

	"gorm.io/gorm"
)

type Todo struct {
	gorm.Model
	FamilyID    uint       `gorm:"index;not null"`
	CreatorID   uint       `gorm:"index;not null"`
	AssigneeID  uint       `gorm:"index;not null"`
	Title       string     `gorm:"type:varchar(200);not null"`
	Description string     `gorm:"type:text"`
	CategoryID  uint       `gorm:"index"`
	Priority    int        `gorm:"default:1"`
	DueDate     *time.Time `gorm:"index"`
	Completed   bool       `gorm:"default:false;index"`
	CompletedAt *time.Time

	// 关联
	Category *TodoCategory `gorm:"foreignKey:CategoryID"`
	Tags     []TodoTag     `gorm:"many2many:todo_tag_relations;"`
}

type TodoTag struct {
	gorm.Model
	FamilyID uint   `gorm:"index;not null"`
	Name     string `gorm:"type:varchar(30);not null"`
	Color    string `gorm:"type:varchar(20)"`
}

type TodoCategory struct {
	gorm.Model
	FamilyID  uint   `gorm:"index;not null"`
	Name      string `gorm:"type:varchar(50);not null"`
	Color     string `gorm:"type:varchar(20)"`
	Icon      string `gorm:"type:varchar(20)"`
	SortOrder int    `gorm:"default:0"`
	IsDefault bool   `gorm:"default:false;index"`
}
