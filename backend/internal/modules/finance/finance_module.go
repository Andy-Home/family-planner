package finance

import (
	"family-planner/backend/internal/modules/finance/handler"
	"family-planner/backend/internal/modules/finance/repository"
	"family-planner/backend/internal/modules/finance/service"

	"gorm.io/gorm"
)

type FinanceModule struct {
	FinanceRepo *repository.FinanceRepo

	FinanceService *service.FinanceService

	FinanceHandler *handler.FinanceHandler
}

func (f *FinanceModule) InitRepo(db *gorm.DB) {
	f.FinanceRepo = repository.NewFinanceRepo(db)
}

func (f *FinanceModule) InitService() {
	f.FinanceService = service.NewFinanceService(f.FinanceRepo)
}

func (f *FinanceModule) InitHandler() {
	f.FinanceHandler = handler.NewFinanceHandler(f.FinanceService)
}
