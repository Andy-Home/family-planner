package model

import (
	"time"

	"gorm.io/gorm"
)

// Word 全局词汇表
type Word struct {
	gorm.Model
	Spelling            string `gorm:"type:varchar(100);uniqueIndex;not null"`
	MaimemoVocabularyID string `gorm:"type:varchar(100)"`
}

// UserWord 用户-词关联
type UserWord struct {
	gorm.Model
	UserID uint `gorm:"uniqueIndex:idx_user_word;not null"`
	WordID uint `gorm:"uniqueIndex:idx_user_word;not null"`

	Status         string `gorm:"type:varchar(20);not null"`
	Familiarity    int
	FirstLearnedAt *time.Time
	LastSyncedAt   time.Time `gorm:"index"`
}

// UserVocabSetting 用户墨墨 Token 配置
type UserVocabSetting struct {
	gorm.Model
	UserID                uint   `gorm:"uniqueIndex;not null"`
	MaimemoTokenEncrypted string `gorm:"type:text"`
	MaimemoTokenUpdatedAt *time.Time
	TokenInvalidAt        *time.Time
}

// ArticleGeneration 生成记录
type ArticleGeneration struct {
	gorm.Model
	UserID              uint   `gorm:"index;not null"`
	Theme               string `gorm:"type:varchar(50)"`
	TargetLevel         string `gorm:"type:varchar(50)"`
	ArticleText         string `gorm:"type:text"`
	Translation         string `gorm:"type:text"`
	NewWords            string `gorm:"type:json"` // 存 JSON 字符串
	BackgroundWords     string `gorm:"type:json"`
	UsedNewWords        string `gorm:"type:json"`
	UsedBackgroundWords string `gorm:"type:json"`
}
