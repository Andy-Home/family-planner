package repository

import (
	"errors"

	"family-planner/backend/internal/model"

	"gorm.io/gorm"
)

type UserVocabSettingRepo struct{ db *gorm.DB }

func NewUserVocabSettingRepo(db *gorm.DB) *UserVocabSettingRepo {
	return &UserVocabSettingRepo{db: db}
}

func (r *UserVocabSettingRepo) FindByUserID(userID uint) (*model.UserVocabSetting, error) {
	var setting model.UserVocabSetting
	err := r.db.Where("user_id = ?", userID).First(&setting).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil // 返回 nil, nil 表示没找到，而不是报错
	}
	return &setting, err
}

func (r *UserVocabSettingRepo) Save(setting *model.UserVocabSetting) error {
	return r.db.Save(setting).Error
}
