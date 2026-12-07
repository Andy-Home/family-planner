package contract

import "family-planner/backend/internal/model"

type WorkoutRepository interface {
	CreateSession(session *model.WorkoutSession) error
	FindByUser(familyID, userID uint, start, end string) ([]model.WorkoutSession, error)
	FindByFamily(familyID uint, start, end string) ([]model.WorkoutSession, error)
	FindSessionByID(familyID, id uint) (*model.WorkoutSession, error)
	DeleteSession(familyID, id uint) error
	UpdateSession(session *model.WorkoutSession) error
	GetTrend(familyID, userID uint, readAll bool, exerciseName string) ([]map[string]interface{}, error)
	GetMaxLevels(familyID, userID uint, readAll bool) (map[string]int, error)
	FindLastSetsByExercise(familyID, userID uint, exerciseName string) ([]model.WorkoutSet, error)
}

// 追加 WorkoutPlanRepository
type WorkoutPlanRepository interface {
	Create(plan *model.WorkoutPlan) error
	FindByID(familyID, id uint) (*model.WorkoutPlan, error)
	FindByUser(familyID, userID uint, includeInactive bool) ([]model.WorkoutPlan, error)
	Update(plan *model.WorkoutPlan) error
	SoftDelete(familyID, id uint) error

	// PlanItem 操作
	CreateItem(item *model.WorkoutPlanItem) error
	UpdateItem(item *model.WorkoutPlanItem) error
	SoftDeleteItem(familyID, itemID uint) error
	FindItemsByPlan(planID uint) ([]model.WorkoutPlanItem, error)
	// 差量更新时，软删掉不在新列表里的动作
	SoftDeleteItemsNotIn(familyID, planID uint, keepIDs []uint) error
	// 更新排序
	UpdateItemSortOrder(itemID uint, sortOrder int) error
	FindItemByID(familyID, itemID uint) (*model.WorkoutPlanItem, error)
	BatchUpdateItems(items []*model.WorkoutPlanItem) error
}
