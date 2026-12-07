package contract

import "family-planner/backend/internal/model"

type UserVocabSettingRepository interface {
	FindByUserID(userID uint) (*model.UserVocabSetting, error)
	Save(setting *model.UserVocabSetting) error
}
