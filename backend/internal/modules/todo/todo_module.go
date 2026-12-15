package todo

import (
	"family-planner/backend/internal/modules/todo/handler"
	"family-planner/backend/internal/modules/todo/repository"
	"family-planner/backend/internal/modules/todo/service"
	"family-planner/backend/internal/shared/contract"

	"gorm.io/gorm"
)

type TodoModule struct {
	TodoRepo     *repository.TodoRepo
	TodoItemRepo *repository.TodoItemRepo

	TodoService *service.TodoService

	TodoHandler *handler.TodoHandler
}

func (todo *TodoModule) InitRepo(db *gorm.DB) {
	todo.TodoRepo = repository.NewTodoRepo(db)
	todo.TodoItemRepo = repository.NewTodoItemRepo(db)
}

func (todo *TodoModule) InitService(
	userRepo contract.UserRepository,
	pointService service.PointAwarder,
	fragmentService service.FragmentAwarder,
	pendingService service.PendingConsumptionManager,
	workoutRepo contract.WorkoutRepository,
	planRepo contract.WorkoutPlanRepository,
	petExpAwarder service.PetExpAwarder,
) {
	todo.TodoService = service.NewTodoService(todo.TodoRepo,
		userRepo, pointService,
		fragmentService, pendingService,
		todo.TodoItemRepo, workoutRepo, planRepo,
		petExpAwarder)
}

func (todo *TodoModule) InitHandler(uploadDir string) {
	todo.TodoHandler = handler.NewTodoHandler(todo.TodoService, uploadDir)
}
