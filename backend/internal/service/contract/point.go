package contract

import "family-planner/backend/internal/model"

type PointRepository interface {
	CreateLog(log *model.RewardPointLog) error
	GetBalance(familyID, childUserID uint) (int, error)
	ListLogs(familyID, childUserID uint, limit int) ([]model.RewardPointLog, error)
	HasLogForTodo(todoID uint) (bool, error)
	DeleteLogsForTodo(todoID uint) error
}
