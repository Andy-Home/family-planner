package contract

import "family-planner/backend/internal/model"

type PendingConsumptionRepository interface {
	Create(p *model.PendingConsumption) error
	FindByID(familyID, id uint) (*model.PendingConsumption, error)
	FindByTodoID(todoID uint) (*model.PendingConsumption, error)
	ListPending(familyID uint) ([]model.PendingConsumption, error)
	ListByStatus(familyID uint, status string) ([]model.PendingConsumption, error)
	Update(p *model.PendingConsumption) error
	DeleteByTodoID(todoID uint) error
	CountPending(familyID uint) (int64, error)
}
