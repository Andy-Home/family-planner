package repository

import (
    "family-planner/backend/internal/model"
    "gorm.io/gorm"
)

type ChildRepo struct {
    db *gorm.DB
}

func NewChildRepo(db *gorm.DB) *ChildRepo {
    return &ChildRepo{db: db}
}

func (r *ChildRepo) Create(child *model.Child) error {
    return r.db.Create(child).Error
}

func (r *ChildRepo) FindAll() ([]model.Child, error) {
    var children []model.Child
    err := r.db.Order("name ASC").Find(&children).Error
    return children, err
}

func (r *ChildRepo) FindByID(id uint) (*model.Child, error) {
    var child model.Child
    err := r.db.First(&child, id).Error
    return &child, err
}

func (r *ChildRepo) FindByName(name string) (*model.Child, error) {
    var child model.Child
    err := r.db.Where("name = ?", name).First(&child).Error
    return &child, err
}

func (r *ChildRepo) Delete(id uint) error {
    return r.db.Delete(&model.Child{}, id).Error
}