package testutil

import "family-planner/backend/internal/model"

type FakeFamilySettingsRepo struct{}

func (f *FakeFamilySettingsRepo) Ensure(familyID uint) (*model.FamilySettings, error) {
	return &model.FamilySettings{DefaultPointsPerTodo: 1}, nil
}

func (f *FakeFamilySettingsRepo) Update(s *model.FamilySettings) error { return nil }
