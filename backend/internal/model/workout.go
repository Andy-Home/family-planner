package model

import (
	"time"

	"gorm.io/gorm"
)

// WorkoutSession 一次锻炼会话
type WorkoutSession struct {
	gorm.Model
	FamilyID   uint         `gorm:"index;not null;default:0"`
	UserID     uint         `gorm:"index;not null"`
	Date       time.Time    `gorm:"index;not null"`
	Note       string       `gorm:"type:varchar(255)"`
	Sets       []WorkoutSet `gorm:"foreignKey:SessionID"`
	SourceType string       `gorm:"type:varchar(20);default:'manual'"` // manual / todo / import
	SourceID   uint         `gorm:"default:0"`
}

// WorkoutSet 一条动作记录（一个等级的一组或多组）
type WorkoutSet struct {
	gorm.Model
	SessionID    uint   `gorm:"index;not null"`
	ExerciseName string `gorm:"type:varchar(50);index;not null"` // 俯卧撑/举腿/引体向上/深蹲/桥/倒立撑
	Level        int    `gorm:"not null"`                        // 1-10
	Sets         int    `gorm:"not null"`                        // 组数
	Reps         int    `gorm:"not null"`                        // 每组次数
	Unit         string `gorm:"type:varchar(10);default:'reps'"`
	Modifier     string `gorm:"type:varchar(20)"`  // left/right/fast/weak/空
	OriginalText string `gorm:"type:varchar(255)"` // 原始文本
	IsWarmup     bool   `gorm:"default:false"`
}

// WorkoutPlan 训练计划
type WorkoutPlan struct {
	gorm.Model
	FamilyID   uint   `gorm:"index;not null"`
	UserID     uint   `gorm:"index;not null"` // 计划所属人（承担人）
	Name       string `gorm:"type:varchar(100);not null"`
	Frequency  string `gorm:"type:varchar(50);not null"` // daily / every:N / weekly:1,2,3
	Active     bool   `gorm:"default:true"`
	CategoryID uint   `gorm:"index"`
	Priority   int    `gorm:"default:0"`

	Items []WorkoutPlanItem `gorm:"foreignKey:PlanID"`
}

// WorkoutPlanItem 计划里的动作配置
type WorkoutPlanItem struct {
	gorm.Model
	PlanID       uint   `gorm:"index;not null"`
	FamilyID     uint   `gorm:"index;not null"`
	ExerciseName string `gorm:"type:varchar(50);not null"`
	Level        int    `gorm:"not null"`
	Sets         int    `gorm:"not null;default:1"`
	Reps         int    `gorm:"not null"`                        // 默认次数
	Unit         string `gorm:"type:varchar(20);default:'reps'"` // reps / seconds
	Modifier     string `gorm:"type:varchar(20);default:''"`     // '' / left / right
	SortOrder    int    `gorm:"not null;default:0"`
}
