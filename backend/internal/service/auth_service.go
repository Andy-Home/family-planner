package service

import (
	"encoding/json"
	"errors"
	"time"

	"family-planner/backend/internal/model"
	"family-planner/backend/internal/repository"
	"family-planner/backend/internal/util"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type AuthService struct {
	userRepo     *repository.UserRepo
	familyRepo   *repository.FamilyRepo
	settingsRepo *repository.FamilySettingsRepo
	jwtSecret    string
}

func NewAuthService(ur *repository.UserRepo, fr *repository.FamilyRepo, sr *repository.FamilySettingsRepo, secret string) *AuthService {
	return &AuthService{userRepo: ur, familyRepo: fr, settingsRepo: sr, jwtSecret: secret}
}

type RegisterReq struct {
	FamilyName  string
	Username    string
	Password    string
	DisplayName string
}

func (s *AuthService) Register(req RegisterReq) (*model.User, string, error) {
	if existing, _ := s.userRepo.FindByUsername(req.Username); existing != nil && existing.ID > 0 {
		return nil, "", errors.New("用户名已存在")
	}
	family := &model.Family{Name: req.FamilyName}
	if err := s.familyRepo.Create(family); err != nil {
		return nil, "", err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, "", err
	}
	user := &model.User{
		FamilyID:     family.ID,
		Username:     req.Username,
		PasswordHash: string(hash),
		DisplayName:  req.DisplayName,
		Role:         util.RoleAdmin,
	}
	if err := s.userRepo.Create(user); err != nil {
		return nil, "", err
	}
	// 初始化家庭设置
	if _, err = s.settingsRepo.Ensure(family.ID); err != nil {
		return nil, "", err
	}

	token, err := util.GenerateToken(s.jwtSecret, user.ID, user.FamilyID, user.Role, 7*24*time.Hour)
	if err != nil {
		return nil, "", err
	}
	return user, token, nil
}

func (s *AuthService) Login(username, password string) (*model.User, string, error) {
	user, err := s.userRepo.FindByUsername(username)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, "", errors.New("用户名或密码错误")
		}
		return nil, "", err
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return nil, "", errors.New("用户名或密码错误")
	}
	token, err := util.GenerateToken(s.jwtSecret, user.ID, user.FamilyID, user.Role, 7*24*time.Hour)
	if err != nil {
		return nil, "", err
	}
	return user, token, nil
}

func (s *AuthService) GetUser(id uint) (*model.User, error) {
	return s.userRepo.FindByID(id)
}

func (s *AuthService) GetUserPermissions(user *model.User) []string {
	var override []string
	if user.Permissions != "" {
		_ = json.Unmarshal([]byte(user.Permissions), &override)
	}
	perms := util.ResolvePermissions(user.Role, override)
	list := make([]string, 0, len(perms))
	for p := range perms {
		list = append(list, p)
	}
	return list
}
