package app

import (
	"context"
	"log/slog"
	"time"

	"family-planner/backend/internal/app/scheduler"
	"family-planner/backend/internal/config"

	"github.com/robfig/cron/v3"
	"gorm.io/gorm"
)

type App struct {
	DB        *gorm.DB
	Container *Container
	Cron      *cron.Cron
}

// New 创建应用（初始化容器 + 路由 + 定时任务）
func New(db *gorm.DB, cfg *config.Config, uploadDir string) *App {
	container := Init(db, cfg, uploadDir)

	//开始调度任务
	c := scheduler.StartAll(scheduler.Deps{
		PetRepo:            container.Pet.PetRepo,
		WorkoutPlanSyncSvc: container.Workout.PlanSyncService,
		FamilyIDLister:     container.Auth.FamilyRepo,
	})

	return &App{
		DB:        db,
		Container: container,
		Cron:      c,
	}
}

// Shutdown 优雅关闭
func (a *App) Shutdown(ctx context.Context) {
	if a.Cron != nil {
		stopCtx := a.Cron.Stop()
		select {
		case <-stopCtx.Done():
			slog.Info("⏰ 定时任务已停止")
		case <-time.After(5 * time.Second):
			slog.Warn("⏰ 定时任务停止超时")
		}
	}
	slog.Info("👋 应用已关闭")
}
