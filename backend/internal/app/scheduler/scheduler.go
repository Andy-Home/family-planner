package scheduler

import (
	petrepo "family-planner/backend/internal/modules/pet/repository"

	"github.com/robfig/cron/v3"
)

// Deps 定时任务依赖（显式声明，不从 db 推导）
type Deps struct {
	// Pet 模块
	PetRepo *petrepo.PetRepo

	// Workout 模块
	WorkoutPlanSyncSvc WorkoutPlanSyncer

	// Auth 模块（查家庭列表）
	FamilyIDLister FamilyIDLister
}

// StartAll 启动所有定时任务
func StartAll(deps Deps) *cron.Cron {
	c := cron.New()

	startPetScheduler(c, deps.PetRepo)
	startWorkoutPlanScheduler(c, deps.WorkoutPlanSyncSvc, deps.FamilyIDLister)

	c.Start()
	return c
}
