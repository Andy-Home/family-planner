package repository

import (
	"family-planner/backend/internal/model"

	"gorm.io/gorm"
)

type PointRepo struct{ db *gorm.DB }

func NewPointRepo(db *gorm.DB) *PointRepo { return &PointRepo{db: db} }

// CreateLog 创建积分流水
func (r *PointRepo) CreateLog(log *model.RewardPointLog) error {
	return r.db.Create(log).Error
}

// GetBalance 获取某孩子的总积分
func (r *PointRepo) GetBalance(familyID, childUserID uint) (int, error) {
	var total int
	err := r.db.Model(&model.RewardPointLog{}).
		Where("family_id = ? AND child_user_id = ?", familyID, childUserID).
		Select("COALESCE(SUM(points), 0)").
		Scan(&total).Error
	return total, err
}

// ListLogs 查询积分流水
func (r *PointRepo) ListLogs(familyID, childUserID uint, limit int) ([]model.RewardPointLog, error) {
	var logs []model.RewardPointLog
	q := r.db.Where("family_id = ? AND child_user_id = ?", familyID, childUserID).
		Order("created_at DESC")
	if limit > 0 {
		q = q.Limit(limit)
	}
	err := q.Find(&logs).Error
	return logs, err
}

// HasLogForTodo 检查该待办是否已发过积分
func (r *PointRepo) HasLogForTodo(todoID uint) (bool, error) {
	var count int64
	err := r.db.Model(&model.RewardPointLog{}).
		Where("todo_id = ?", todoID).Count(&count).Error
	return count > 0, err
}

// DeleteLogsForTodo 删除某待办的所有积分流水
func (r *PointRepo) DeleteLogsForTodo(todoID uint) error {
	return r.db.Where("todo_id = ?", todoID).Delete(&model.RewardPointLog{}).Error
}
