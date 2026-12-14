package testutil

import "family-planner/backend/internal/model"

type FakeWorkoutRepo struct{}

func NewFakeWorkoutRepo() *FakeWorkoutRepo {
	return &FakeWorkoutRepo{}
}

func (f *FakeWorkoutRepo) CreateSession(session *model.WorkoutSession) error { return nil }
func (f *FakeWorkoutRepo) FindByUser(familyID, userID uint, start, end string) ([]model.WorkoutSession, error) {
	return nil, nil
}
func (f *FakeWorkoutRepo) FindByFamily(familyID uint, start, end string) ([]model.WorkoutSession, error) {
	return nil, nil
}
func (f *FakeWorkoutRepo) FindSessionByID(familyID, id uint) (*model.WorkoutSession, error) {
	return nil, nil
}
func (f *FakeWorkoutRepo) DeleteSession(familyID, id uint) error             { return nil }
func (f *FakeWorkoutRepo) UpdateSession(session *model.WorkoutSession) error { return nil }
func (f *FakeWorkoutRepo) GetTrend(familyID, userID uint, readAll bool, exerciseName string) ([]map[string]interface{}, error) {
	return nil, nil
}
func (f *FakeWorkoutRepo) GetMaxLevels(familyID, userID uint, readAll bool) (map[string]int, error) {
	return nil, nil
}
func (f *FakeWorkoutRepo) FindLastSetsByExercise(familyID, userID uint, exerciseName string) ([]model.WorkoutSet, error) {
	return nil, nil
}
