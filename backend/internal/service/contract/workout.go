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
