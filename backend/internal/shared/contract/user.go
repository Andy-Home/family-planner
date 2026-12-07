package contract

import "family-planner/backend/internal/model"

type UserRepository interface {
	Create(u *model.User) error
	FindByUsername(username string) (*model.User, error)
	FindByID(id uint) (*model.User, error)
	FindByFamily(familyID uint, roleFilter string) ([]model.User, error)
	Update(u *model.User) error
	Delete(id uint) error
}
