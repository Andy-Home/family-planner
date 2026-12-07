package repository

import (
	"family-planner/backend/internal/model"

	"gorm.io/gorm"
)

type UserRepo struct{ db *gorm.DB }

func NewUserRepo(db *gorm.DB) *UserRepo { return &UserRepo{db: db} }

func (r *UserRepo) Create(u *model.User) error { return r.db.Create(u).Error }

func (r *UserRepo) FindByUsername(username string) (*model.User, error) {
	var u model.User
	err := r.db.Where("username = ?", username).First(&u).Error
	return &u, err
}

func (r *UserRepo) FindByID(id uint) (*model.User, error) {
	var u model.User
	err := r.db.First(&u, id).Error
	return &u, err
}

func (r *UserRepo) FindByFamily(familyID uint, roleFilter string) ([]model.User, error) {
	var users []model.User
	q := r.db.Where("family_id = ?", familyID)
	if roleFilter != "" {
		q = q.Where("role = ?", roleFilter)
	}
	err := q.Order("id ASC").Find(&users).Error
	return users, err
}

func (r *UserRepo) Update(u *model.User) error { return r.db.Save(u).Error }

func (r *UserRepo) Delete(id uint) error { return r.db.Delete(&model.User{}, id).Error }
