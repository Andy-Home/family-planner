package auth

import (
	"family-planner/backend/internal/config"
	"family-planner/backend/internal/modules/auth/handler"
	"family-planner/backend/internal/modules/auth/repository"
	"family-planner/backend/internal/modules/auth/service"

	"gorm.io/gorm"
)

type AuthModule struct {
	UserRepo    *repository.UserRepo
	FamilyRepo  *repository.FamilyRepo
	SettingRepo *repository.FamilySettingsRepo

	UserService *service.UserService
	AuthService *service.AuthService

	UserHandler *handler.UserHandler
	AuthHandler *handler.AuthHandler
}

func (auth *AuthModule) InitRepo(db *gorm.DB) {
	auth.UserRepo = repository.NewUserRepo(db)
	auth.FamilyRepo = repository.NewFamilyRepo(db)
	auth.SettingRepo = repository.NewFamilySettingsRepo(db)
}

func (auth *AuthModule) InitService(cfg *config.Config) {
	auth.UserService = service.NewUserService(auth.UserRepo)
	auth.AuthService = service.NewAuthService(auth.UserRepo, auth.FamilyRepo,
		auth.SettingRepo, cfg.JWTSecret)
}

func (auth *AuthModule) InitHandler() {
	auth.UserHandler = handler.NewUserHandler(auth.UserService)
	auth.AuthHandler = handler.NewAuthHandler(auth.AuthService)
}
