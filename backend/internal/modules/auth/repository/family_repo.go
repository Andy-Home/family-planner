package repository

import (
	"errors"

	"family-planner/backend/internal/model"

	"gorm.io/gorm"
)

type FamilyRepo struct{ db *gorm.DB }

func NewFamilyRepo(db *gorm.DB) *FamilyRepo { return &FamilyRepo{db: db} }

func (r *FamilyRepo) Create(f *model.Family) error { return r.db.Create(f).Error }

func (r *FamilyRepo) FindByID(id uint) (*model.Family, error) {
	var f model.Family
	err := r.db.First(&f, id).Error
	return &f, err
}

func (r *FamilyRepo) ListAllIDs() ([]uint, error) {
	var ids []uint
	err := r.db.Model(&model.Family{}).Pluck("id", &ids).Error
	return ids, err
}

/////// FamilySetting ///////

type FamilySettingsRepo struct{ db *gorm.DB }

func NewFamilySettingsRepo(db *gorm.DB) *FamilySettingsRepo {
	return &FamilySettingsRepo{db: db}
}

// Ensure 确保家庭有设置记录，不存在则创建
func (r *FamilySettingsRepo) Ensure(familyID uint) (*model.FamilySettings, error) {
	var s model.FamilySettings
	err := r.db.Where("family_id = ?", familyID).First(&s).Error
	if err == nil {
		return &s, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	s = model.FamilySettings{
		FamilyID:             familyID,
		DefaultPointsPerTodo: 1,
	}
	if err := r.db.Create(&s).Error; err != nil {
		return nil, err
	}
	return &s, nil
}

func (r *FamilySettingsRepo) Update(s *model.FamilySettings) error {
	return r.db.Save(s).Error
}
