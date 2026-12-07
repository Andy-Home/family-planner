package contract

import "family-planner/backend/internal/model"

type FamilySettingsRepository interface {
	Ensure(familyID uint) (*model.FamilySettings, error)
	Update(s *model.FamilySettings) error
}
