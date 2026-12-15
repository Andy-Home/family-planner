package workout

import (
	"family-planner/backend/internal/modules/workout/handler"
	"family-planner/backend/internal/modules/workout/repository"
	"family-planner/backend/internal/modules/workout/service"
	"family-planner/backend/internal/shared/contract"

	"gorm.io/gorm"
)

type WorkoutModule struct {
	WorkoutRepo     *repository.WorkoutRepo
	WorkoutPlanRepo *repository.WorkoutPlanRepo

	WorkoutService     *service.WorkoutService
	WorkoutPlanService *service.WorkoutPlanService
	PlanSyncService    *service.WorkoutPlanSyncService

	WorkoutHandler     *handler.WorkoutHandler
	WorkoutPlanHandler *handler.WorkoutPlanHandler
}

func (w *WorkoutModule) InitRepo(db *gorm.DB) {
	w.WorkoutRepo = repository.NewWorkoutRepo(db)
	w.WorkoutPlanRepo = repository.NewWorkoutPlanRepo(db)
}

func (w *WorkoutModule) InitService(
	todoRepo contract.TodoRepository,
	itemRepo contract.TodoItemRepository,
) {
	w.WorkoutService = service.NewWorkoutService(w.WorkoutRepo)
	w.WorkoutPlanService = service.NewWorkoutPlanService(w.WorkoutPlanRepo, todoRepo)
	w.PlanSyncService = service.NewWorkoutPlanSyncService(w.WorkoutPlanRepo, todoRepo, itemRepo, w.WorkoutRepo)

}

func (w *WorkoutModule) InitHandler() {
	w.WorkoutHandler = handler.NewWorkoutHandler(w.WorkoutService)
	w.WorkoutPlanHandler = handler.NewWorkoutPlanHandler(w.WorkoutPlanService, w.PlanSyncService)
}
