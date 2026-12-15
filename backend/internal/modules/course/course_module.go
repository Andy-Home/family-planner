package course

import (
	"family-planner/backend/internal/modules/course/handler"
	"family-planner/backend/internal/modules/course/repository"
	"family-planner/backend/internal/modules/course/service"
	"family-planner/backend/internal/shared/contract"

	"gorm.io/gorm"
)

type CourseModule struct {
	CourseRepo  *repository.CourseRepo
	PendingRepo *repository.PendingConsumptionRepo

	CourseService  *service.CourseService
	PendingService *service.PendingConsumptionService

	CourseHandler  *handler.CourseHandler
	PendingHandler *handler.PendingConsumptionHandler
}

func (c *CourseModule) InitRepo(db *gorm.DB) {
	c.CourseRepo = repository.NewCourseRepo(db)
	c.PendingRepo = repository.NewPendingConsumptionRepo(db)
}

func (c *CourseModule) InitService(
	userRepo contract.UserRepository,
	todoRepo contract.TodoRepository,
) {
	c.CourseService = service.NewCourseService(c.CourseRepo, userRepo)
	c.PendingService = service.NewPendingConsumptionService(c.PendingRepo, c.CourseRepo,
		todoRepo, userRepo)
}

func (c *CourseModule) InitHandler() {
	c.CourseHandler = handler.NewCourseHandler(c.CourseService)
	c.PendingHandler = handler.NewPendingConsumptionHandler(c.PendingService)
}
