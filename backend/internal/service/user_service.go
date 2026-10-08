package service

import (
	"encoding/json"
	"errors"

	"family-planner/backend/internal/model"
	"family-planner/backend/internal/repository"

	"golang.org/x/crypto/bcrypt"
)

type UserService struct{ repo *repository.UserRepo }

func NewUserService(repo *repository.UserRepo) *UserService { return &UserService{repo: repo} }

type CreateUserReq struct {
	Username    string
	Password    string
	DisplayName string
	Role        string
	Permissions []string
}

func (s *UserService) CreateInFamily(familyID uint, req CreateUserReq) (*model.User, error) {
	if existing, _ := s.repo.FindByUsername(req.Username); existing != nil && existing.ID > 0 {
		return nil, errors.New("用户名已存在")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	var permStr string
	if len(req.Permissions) > 0 {
		b, _ := json.Marshal(req.Permissions)
		permStr = string(b)
	}
	user := &model.User{
		FamilyID:     familyID,
		Username:     req.Username,
		PasswordHash: string(hash),
		DisplayName:  req.DisplayName,
		Role:         req.Role,
		Permissions:  permStr,
	}
	if err := s.repo.Create(user); err != nil {
		return nil, err
	}
	return user, nil
}

func (s *UserService) ListFamilyUsers(familyID uint, roleFilter string) ([]model.User, error) {
	return s.repo.FindByFamily(familyID, roleFilter)
}

type UpdateUserReq struct {
	DisplayName *string
	Role        *string
	Permissions *[]string
	Password    *string
}

func (s *UserService) UpdateInFamily(familyID, userID uint, req UpdateUserReq) error {
	user, err := s.repo.FindByID(userID)
	if err != nil {
		return err
	}
	if user.FamilyID != familyID {
		return errors.New("无权访问该用户")
	}
	if req.DisplayName != nil {
		user.DisplayName = *req.DisplayName
	}
	if req.Role != nil {
		user.Role = *req.Role
	}
	if req.Permissions != nil {
		if len(*req.Permissions) == 0 {
			user.Permissions = ""
		} else {
			b, _ := json.Marshal(*req.Permissions)
			user.Permissions = string(b)
		}
	}
	if req.Password != nil && *req.Password != "" {
		hash, err := bcrypt.GenerateFromPassword([]byte(*req.Password), bcrypt.DefaultCost)
		if err != nil {
			return err
		}
		user.PasswordHash = string(hash)
	}
	return s.repo.Update(user)
}

func (s *UserService) DeleteInFamily(familyID, userID, currentUserID uint) error {
	if userID == currentUserID {
		return errors.New("不能删除自己")
	}
	user, err := s.repo.FindByID(userID)
	if err != nil {
		return err
	}
	if user.FamilyID != familyID {
		return errors.New("无权访问该用户")
	}
	return s.repo.Delete(userID)
}
