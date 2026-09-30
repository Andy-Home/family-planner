package repository

import (
	"errors"

	"family-planner/backend/internal/model"

	"gorm.io/gorm"
)

type ChildRepo struct{ db *gorm.DB }

func NewChildRepo(db *gorm.DB) *ChildRepo { return &ChildRepo{db: db} }

func (r *ChildRepo) Create(child *model.Child) error {
	return r.db.Create(child).Error
}

func (r *ChildRepo) FindAll(familyID uint) ([]model.Child, error) {
	var children []model.Child
	err := r.db.Where("family_id = ?", familyID).Order("name ASC").Find(&children).Error
	return children, err
}

func (r *ChildRepo) FindByID(familyID, id uint) (*model.Child, error) {
	var child model.Child
	err := r.db.Where("family_id = ?", familyID).First(&child, id).Error
	return &child, err
}

func (r *ChildRepo) FindByName(familyID uint, name string) (*model.Child, error) {
	var child model.Child
	err := r.db.Where("family_id = ? AND name = ?", familyID, name).First(&child).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &child, nil
}

func (r *ChildRepo) Delete(familyID, id uint) error {
	return r.db.Where("family_id = ?", familyID).Delete(&model.Child{}, id).Error
}
