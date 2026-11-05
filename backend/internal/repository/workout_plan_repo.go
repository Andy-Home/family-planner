package repository

import (
	"family-planner/backend/internal/model"

	"gorm.io/gorm"
)

type WorkoutPlanRepo struct{ db *gorm.DB }

func NewWorkoutPlanRepo(db *gorm.DB) *WorkoutPlanRepo {
	return &WorkoutPlanRepo{db: db}
}

func (r *WorkoutPlanRepo) Create(plan *model.WorkoutPlan) error {
	return r.db.Create(plan).Error
}

func (r *WorkoutPlanRepo) FindByID(familyID, id uint) (*model.WorkoutPlan, error) {
	var plan model.WorkoutPlan
	err := r.db.Preload("Items", "deleted_at IS NULL").
		Where("family_id = ?", familyID).First(&plan, id).Error
	return &plan, err
}

func (r *WorkoutPlanRepo) FindByUser(familyID, userID uint, includeInactive bool) ([]model.WorkoutPlan, error) {
	var list []model.WorkoutPlan
	q := r.db.Preload("Items", "deleted_at IS NULL").Where("family_id = ?", familyID)
	if userID > 0 {
		q = q.Where("user_id = ?", userID)
	}
	if !includeInactive {
		q = q.Where("active = ?", true)
	}
	err := q.Order("created_at DESC").Find(&list).Error
	return list, err
}

func (r *WorkoutPlanRepo) Update(plan *model.WorkoutPlan) error {
	return r.db.Save(plan).Error
}

func (r *WorkoutPlanRepo) SoftDelete(familyID, id uint) error {
	return r.db.Where("family_id = ?", familyID).Delete(&model.WorkoutPlan{}, id).Error
}

// ============ PlanItem ============

func (r *WorkoutPlanRepo) CreateItem(item *model.WorkoutPlanItem) error {
	return r.db.Create(item).Error
}

func (r *WorkoutPlanRepo) UpdateItem(item *model.WorkoutPlanItem) error {
	return r.db.Save(item).Error
}

func (r *WorkoutPlanRepo) SoftDeleteItem(familyID, itemID uint) error {
	return r.db.Where("family_id = ?", familyID).Delete(&model.WorkoutPlanItem{}, itemID).Error
}

func (r *WorkoutPlanRepo) FindItemsByPlan(planID uint) ([]model.WorkoutPlanItem, error) {
	var list []model.WorkoutPlanItem
	err := r.db.Where("plan_id = ?", planID).Order("sort_order ASC, id ASC").Find(&list).Error
	return list, err
}

func (r *WorkoutPlanRepo) SoftDeleteItemsNotIn(familyID, planID uint, keepIDs []uint) error {
	q := r.db.Where("family_id = ? AND plan_id = ?", familyID, planID)
	if len(keepIDs) > 0 {
		q = q.Where("id NOT IN ?", keepIDs)
	}
	return q.Delete(&model.WorkoutPlanItem{}).Error
}

func (r *WorkoutPlanRepo) UpdateItemSortOrder(itemID uint, sortOrder int) error {
	return r.db.Model(&model.WorkoutPlanItem{}).Where("id = ?", itemID).
		Update("sort_order", sortOrder).Error
}

func (r *WorkoutPlanRepo) FindItemByID(familyID, itemID uint) (*model.WorkoutPlanItem, error) {
	var item model.WorkoutPlanItem
	err := r.db.Where("family_id = ?", familyID).First(&item, itemID).Error
	return &item, err
}

func (r *WorkoutPlanRepo) BatchUpdateItems(items []*model.WorkoutPlanItem) error {
	if len(items) == 0 {
		return nil
	}
	return r.db.Save(items).Error
}
