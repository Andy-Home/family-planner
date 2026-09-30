package repository

import (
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
