package repository

import (
	"family-planner/backend/internal/model"

	"gorm.io/gorm"
)

type PendingConsumptionRepo struct{ db *gorm.DB }

func NewPendingConsumptionRepo(db *gorm.DB) *PendingConsumptionRepo {
	return &PendingConsumptionRepo{db: db}
}

func (r *PendingConsumptionRepo) Create(p *model.PendingConsumption) error {
	return r.db.Create(p).Error
}

func (r *PendingConsumptionRepo) FindByID(familyID, id uint) (*model.PendingConsumption, error) {
	var p model.PendingConsumption
	err := r.db.Where("family_id = ?", familyID).First(&p, id).Error
	return &p, err
}

func (r *PendingConsumptionRepo) FindByTodoID(todoID uint) (*model.PendingConsumption, error) {
	var p model.PendingConsumption
	err := r.db.Where("todo_id = ?", todoID).
		Order("id DESC").First(&p).Error
	return &p, err
}

func (r *PendingConsumptionRepo) ListPending(familyID uint) ([]model.PendingConsumption, error) {
	var list []model.PendingConsumption
	err := r.db.Where("family_id = ? AND status = ?", familyID, "pending").
		Order("created_at DESC").Find(&list).Error
	return list, err
}

func (r *PendingConsumptionRepo) ListByStatus(familyID uint, status string) ([]model.PendingConsumption, error) {
	var list []model.PendingConsumption
	q := r.db.Where("family_id = ?", familyID)
	if status != "" && status != "all" {
		q = q.Where("status = ?", status)
	}
	err := q.Order("created_at DESC").Find(&list).Error
	return list, err
}

func (r *PendingConsumptionRepo) Update(p *model.PendingConsumption) error {
	return r.db.Save(p).Error
}

func (r *PendingConsumptionRepo) DeleteByTodoID(todoID uint) error {
	return r.db.Where("todo_id = ?", todoID).Delete(&model.PendingConsumption{}).Error
}

func (r *PendingConsumptionRepo) CountPending(familyID uint) (int64, error) {
	var count int64
	err := r.db.Model(&model.PendingConsumption{}).
		Where("family_id = ? AND status = ?", familyID, "pending").
		Count(&count).Error
	return count, err
}
