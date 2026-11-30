package model

import (
	"time"

	"gorm.io/gorm"
)

// Course 课程主表
type Course struct {
	gorm.Model
	FamilyID    uint   `gorm:"index;not null"`
	ChildUserID uint   `gorm:"index;not null"`
	CourseName  string `gorm:"type:varchar(100);not null"`

	// 课程类型：hourly（课时卡）/ period（周期卡）
	CourseType string `gorm:"type:varchar(20);not null;default:'hourly'"`

	// 课时卡字段（period 时全为 0）
	TotalHours     float64 `gorm:"not null;default:0"`
	RemainingHours float64 `gorm:"not null;default:0"`
	PricePerHour   float64 `gorm:"default:0"`

	// 周期卡字段（hourly 时为 nil）
	PeriodStart *time.Time
	PeriodEnd   *time.Time

	// 公共字段
	TotalPrice float64 `gorm:"default:0"`
	Teacher    string  `gorm:"type:varchar(100)"`
	Location   string  `gorm:"type:varchar(200)"`

	ChildUser User `gorm:"foreignKey:ChildUserID;references:ID" json:"-"`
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
	CourseID    uint   `gorm:"index;not null"`
	ChildUserID uint   `gorm:"index;not null"`
	DayOfWeek   int    `gorm:"not null"`
	StartTime   string `gorm:"type:varchar(10);not null"`
	EndTime     string `gorm:"type:varchar(10);not null"`
	Location    string `gorm:"type:varchar(200)"`
}

// CourseVisit 周期卡打卡记录
type CourseVisit struct {
	gorm.Model
	FamilyID    uint      `gorm:"index;not null"`
	CourseID    uint      `gorm:"index;not null"`
	ChildUserID uint      `gorm:"index;not null"`
	VisitDate   time.Time `gorm:"index;not null"` // 只存日期（时分秒为 0）
	Note        string    `gorm:"type:varchar(255)"`
	RecordedBy  uint      `gorm:"not null"`
	SourceType  string    `gorm:"type:varchar(20);default:'manual'"` // manual / todo
	SourceID    uint      `gorm:"default:0"`                         // 来自待办时存 todo.ID
}
