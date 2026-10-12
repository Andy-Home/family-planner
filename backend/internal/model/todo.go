package model

import (
	"time"

	"gorm.io/gorm"
)

type Todo struct {
	gorm.Model
	FamilyID            uint          `gorm:"index;not null"`
	TemplateID          uint          `gorm:"index;default:0"` // 0 表示非重复任务
	CreatorID           uint          `gorm:"index;not null"`
	AssigneeID          uint          `gorm:"index;not null"`
	Title               string        `gorm:"type:varchar(200);not null"`
	Description         string        `gorm:"type:text"`
	CategoryID          uint          `gorm:"index"`
	Priority            int           `gorm:"default:1"`
	DueDate             *time.Time    `gorm:"index"`
	Completed           bool          `gorm:"default:false;index"`
	PointsPerCompletion int           `gorm:"default:1"`
	PointsAwarded       bool          `gorm:"default:false"` // 是否已发放积分，防止刷分
	HasAttachment       bool          `gorm:"-" json:"HasAttachment"`
	Template            *TodoTemplate `gorm:"-" json:"Template,omitempty"`
	CompletedAt         *time.Time
	Abandoned           bool `gorm:"default:false;index"`
	AbandonedAt         *time.Time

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

// TodoTemplate 重复任务模板
type TodoTemplate struct {
	gorm.Model
	FamilyID            uint   `gorm:"index;not null"`
	CreatorID           uint   `gorm:"index;not null"`
	AssigneeID          uint   `gorm:"index;not null"`
	Title               string `gorm:"type:varchar(200);not null"`
	Description         string `gorm:"type:text"`
	CategoryID          uint   `gorm:"index"`
	Priority            int    `gorm:"default:1"`
	RepeatType          string `gorm:"type:varchar(20);not null"` // daily/weekly/monthly/weekday/custom
	RepeatInterval      int    `gorm:"default:1"`                 // custom 时使用
	RepeatDaysOfWeek    string `gorm:"type:varchar(20)"`
	RepeatDaysOfMonth   string `gorm:"type:varchar(50)"`
	TagIDsJSON          string `gorm:"type:text"` // 标签 ID 列表 JSON
	Active              bool   `gorm:"default:true"`
	PointsPerCompletion int    `gorm:"default:1"`
}

type TodoAttachment struct {
	gorm.Model
	TodoID     uint   `gorm:"index;not null"`
	FamilyID   uint   `gorm:"index;not null"`
	FileName   string `gorm:"type:varchar(255);not null"` // 原始文件名（展示用）
	FilePath   string `gorm:"type:varchar(500);not null"` // 相对路径
	FileSize   int64  `gorm:"not null"`
	MimeType   string `gorm:"type:varchar(100)"`
	UploadedBy uint   `gorm:"not null"`
}
