package repository

import (
	"family-planner/backend/internal/model"

	"gorm.io/gorm"
)

type WorkoutRepo struct {
	db *gorm.DB
}

func NewWorkoutRepo(db *gorm.DB) *WorkoutRepo {
	return &WorkoutRepo{db: db}
}

// CreateSession 创建会话（含所有 sets）
func (r *WorkoutRepo) CreateSession(session *model.WorkoutSession) error {
	return r.db.Create(session).Error
}

// FindSessionsByDateRange 按日期范围查询会话
func (r *WorkoutRepo) FindSessionsByDateRange(start, end string) ([]model.WorkoutSession, error) {
	var sessions []model.WorkoutSession
	err := r.db.Preload("Sets").
		Where("date >= ? AND date < DATE_ADD(?, INTERVAL 1 DAY)", start, end).
		Order("date DESC").
		Find(&sessions).Error
	return sessions, err
}

// FindSessionByID 查询单个会话
func (r *WorkoutRepo) FindSessionByID(id uint) (*model.WorkoutSession, error) {
	var session model.WorkoutSession
	err := r.db.Preload("Sets").First(&session, id).Error
	return &session, err
}

// DeleteSession 软删除会话
func (r *WorkoutRepo) DeleteSession(id uint) error {
	// 先删除关联 sets
	if err := r.db.Where("session_id = ?", id).Delete(&model.WorkoutSet{}).Error; err != nil {
		return err
	}
	return r.db.Delete(&model.WorkoutSession{}, id).Error
}

// UpdateSession 更新会话
func (r *WorkoutRepo) UpdateSession(session *model.WorkoutSession) error {
	// 先删除旧的 sets
	if err := r.db.Where("session_id = ?", session.ID).Delete(&model.WorkoutSet{}).Error; err != nil {
		return err
	}
	// 重新创建 sets
	for i := range session.Sets {
		session.Sets[i].ID = 0
		session.Sets[i].SessionID = session.ID
	}
	return r.db.Save(session).Error
}

// GetTrend 获取单动作的趋势数据
func (r *WorkoutRepo) GetTrend(exerciseName string) ([]map[string]interface{}, error) {
	var results []map[string]interface{}
	err := r.db.Table("workout_sets").
		Select(`workout_sessions.date as date,
                workout_sets.level as level,
                workout_sets.sets as sets,
                workout_sets.reps as reps,
                workout_sets.modifier as modifier`).
		Joins("JOIN workout_sessions ON workout_sessions.id = workout_sets.session_id").
		Where("workout_sets.exercise_name = ? AND workout_sets.deleted_at IS NULL", exerciseName).
		Order("workout_sessions.date ASC").
		Find(&results).Error
	return results, err
}

// GetMaxLevels 返回每个动作的历史最高等级
func (r *WorkoutRepo) GetMaxLevels() (map[string]int, error) {
	type Result struct {
		ExerciseName string
		MaxLevel     int
	}
	var results []Result
	err := r.db.Table("workout_sets").
		Select("exercise_name, MAX(level) as max_level").
		Where("deleted_at IS NULL").
		Group("exercise_name").
		Scan(&results).Error
	if err != nil {
		return nil, err
	}
	m := make(map[string]int)
	for _, r := range results {
		m[r.ExerciseName] = r.MaxLevel
	}
	return m, nil
}
