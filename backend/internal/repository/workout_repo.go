package repository

import (
	"errors"

	"family-planner/backend/internal/model"

	"gorm.io/gorm"
)

type WorkoutRepo struct{ db *gorm.DB }

func NewWorkoutRepo(db *gorm.DB) *WorkoutRepo { return &WorkoutRepo{db: db} }

func (r *WorkoutRepo) CreateSession(session *model.WorkoutSession) error {
	return r.db.Create(session).Error
}

// FindByUser 查询某用户自己的会话
func (r *WorkoutRepo) FindByUser(familyID, userID uint, start, end string) ([]model.WorkoutSession, error) {
	var sessions []model.WorkoutSession
	err := r.db.Preload("Sets").
		Where("family_id = ? AND user_id = ? AND date >= ? AND date < DATE_ADD(?, INTERVAL 1 DAY)",
			familyID, userID, start, end).
		Order("date DESC").
		Find(&sessions).Error
	return sessions, err
}

// FindByFamily 查询整个家庭的会话（admin）
func (r *WorkoutRepo) FindByFamily(familyID uint, start, end string) ([]model.WorkoutSession, error) {
	var sessions []model.WorkoutSession
	err := r.db.Preload("Sets").
		Where("family_id = ? AND date >= ? AND date < DATE_ADD(?, INTERVAL 1 DAY)",
			familyID, start, end).
		Order("date DESC").
		Find(&sessions).Error
	return sessions, err
}

// FindSessionByID 查询单个会话（带 familyID 校验）
func (r *WorkoutRepo) FindSessionByID(familyID, id uint) (*model.WorkoutSession, error) {
	var session model.WorkoutSession
	err := r.db.Preload("Sets").
		Where("family_id = ?", familyID).
		First(&session, id).Error
	return &session, err
}

// DeleteSession 删除会话（带 familyID 校验）
func (r *WorkoutRepo) DeleteSession(familyID, id uint) error {
	if err := r.db.Where("session_id = ?", id).Delete(&model.WorkoutSet{}).Error; err != nil {
		return err
	}
	return r.db.Where("family_id = ?", familyID).Delete(&model.WorkoutSession{}, id).Error
}

// UpdateSession 更新会话
func (r *WorkoutRepo) UpdateSession(session *model.WorkoutSession) error {
	if err := r.db.Where("session_id = ?", session.ID).Delete(&model.WorkoutSet{}).Error; err != nil {
		return err
	}
	for i := range session.Sets {
		session.Sets[i].ID = 0
		session.Sets[i].SessionID = session.ID
	}
	return r.db.Save(session).Error
}

// GetTrend 趋势查询（按 familyID + userID 过滤）
func (r *WorkoutRepo) GetTrend(familyID, userID uint, readAll bool, exerciseName string) ([]map[string]interface{}, error) {
	var results []map[string]interface{}
	q := r.db.Table("workout_sets").
		Select(`workout_sessions.date as date,
                workout_sets.level as level,
                workout_sets.sets as sets,
                workout_sets.reps as reps,
                workout_sets.unit as unit,
                workout_sets.modifier as modifier`).
		Joins("JOIN workout_sessions ON workout_sessions.id = workout_sets.session_id").
		Where("workout_sets.exercise_name = ? AND workout_sets.deleted_at IS NULL", exerciseName).
		Where("workout_sessions.family_id = ?", familyID)

	if !readAll {
		q = q.Where("workout_sessions.user_id = ?", userID)
	}
	err := q.Order("workout_sessions.date ASC").Find(&results).Error
	return results, err
}

// GetMaxLevels 历史最高等级
func (r *WorkoutRepo) GetMaxLevels(familyID, userID uint, readAll bool) (map[string]int, error) {
	type Result struct {
		ExerciseName string
		MaxLevel     int
	}
	var results []Result
	q := r.db.Table("workout_sets").
		Select("workout_sets.exercise_name, MAX(workout_sets.level) as max_level").
		Joins("JOIN workout_sessions ON workout_sessions.id = workout_sets.session_id").
		Where("workout_sets.deleted_at IS NULL AND workout_sessions.family_id = ?", familyID)

	if !readAll {
		q = q.Where("workout_sessions.user_id = ?", userID)
	}
	err := q.Group("workout_sets.exercise_name").Scan(&results).Error
	if err != nil {
		return nil, err
	}
	m := make(map[string]int)
	for _, r := range results {
		m[r.ExerciseName] = r.MaxLevel
	}
	return m, nil
}

// FindLastSetsByExercise 查询某用户某动作最近一次的 Set 列表
func (r *WorkoutRepo) FindLastSetsByExercise(familyID, userID uint, exerciseName string) ([]model.WorkoutSet, error) {
	// 1. 找到最近包含该动作的 session
	var lastSession model.WorkoutSession
	err := r.db.Joins("JOIN workout_sets ON workout_sets.session_id = workout_sessions.id").
		Where("workout_sessions.family_id = ? AND workout_sessions.user_id = ? AND workout_sets.exercise_name = ? AND workout_sets.deleted_at IS NULL",
			familyID, userID, exerciseName).
		Order("workout_sessions.date DESC").
		First(&lastSession).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil // 没有历史记录，返回空
		}
		return nil, err
	}

	// 2. 取出该 session 下该动作的所有 set
	var sets []model.WorkoutSet
	err = r.db.Where("session_id = ? AND exercise_name = ? AND deleted_at IS NULL", lastSession.ID, exerciseName).
		Order("id ASC").
		Find(&sets).Error
	return sets, err
}
