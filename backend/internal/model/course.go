package model

import (
	"time"

	"gorm.io/gorm"
)

// Course 课程主表
type Course struct {
	gorm.Model
	FamilyID       uint    `gorm:"index;not null;default:0"`
	ChildName      string  `gorm:"type:varchar(50);index;not null"`
	CourseName     string  `gorm:"type:varchar(100);not null"`
	TotalHours     float64 `gorm:"not null;default:0"`
	RemainingHours float64 `gorm:"not null;default:0"`
	PricePerHour   float64 `gorm:"default:0"`
	TotalPrice     float64 `gorm:"default:0"`
	Teacher        string  `gorm:"type:varchar(100)"`
	Location       string  `gorm:"type:varchar(200)"`
}

// CourseTransaction 课时变动记录
type CourseTransaction struct {
	gorm.Model
	CourseID        uint      `gorm:"index;not null"`
	ChangeAmount    float64   `gorm:"not null"`                  // 正为增加，负为消耗
	TransactionType string    `gorm:"type:varchar(20);not null"` // add, consume, gift
	TransactionDate time.Time `gorm:"not null"`
	Note            string    `gorm:"type:varchar(255)"`
	PaidAmount      float64   `gorm:"default:0"` // 实付金额（新增或赠送时）
}

// CourseSchedule 每周固定课表
type CourseSchedule struct {
	gorm.Model
	CourseID  uint   `gorm:"index;not null"`
	ChildName string `gorm:"type:varchar(50);index;not null"`
	DayOfWeek int    `gorm:"not null"`                  // 0=Sunday, 1=Monday...
	StartTime string `gorm:"type:varchar(10);not null"` // "10:00"
	EndTime   string `gorm:"type:varchar(10);not null"`
	Location  string `gorm:"type:varchar(200)"`
}
