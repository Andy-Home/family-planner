package service

import (
	"errors"

	"family-planner/backend/internal/model"
	workout "family-planner/backend/internal/modules/workout/domain"
	"family-planner/backend/internal/modules/workout/dto"
	"family-planner/backend/internal/shared/contract"
	"family-planner/backend/internal/util"
)

type WorkoutService struct{ repo contract.WorkoutRepository }

func NewWorkoutService(repo contract.WorkoutRepository) *WorkoutService {
	return &WorkoutService{repo: repo}
}

func (s *WorkoutService) CreateSession(familyID, userID uint, req dto.CreateWorkoutReq) (*model.WorkoutSession, error) {
	date, err := util.ParseDate(req.Date)
	if err != nil {
		return nil, errors.New("日期格式错误")
	}

	session := &model.WorkoutSession{
		FamilyID: familyID,
		UserID:   userID,
		Date:     date,
		Note:     req.Note,
	}

	for _, setReq := range req.Sets {
		session.Sets = append(session.Sets, model.WorkoutSet{
			ExerciseName: setReq.ExerciseName,
			Level:        setReq.Level,
			Sets:         setReq.Sets,
			Reps:         setReq.Reps,
			Unit:         setReq.Unit,
			Modifier:     setReq.Modifier,
			OriginalText: setReq.OriginalText,
		})
	}

	if err := s.repo.CreateSession(session); err != nil {
		return nil, err
	}
	return session, nil
}

func (s *WorkoutService) GetSessions(familyID, userID uint, readAll bool, start, end string) ([]model.WorkoutSession, error) {
	if readAll {
		return s.repo.FindByFamily(familyID, start, end)
	}
	return s.repo.FindByUser(familyID, userID, start, end)
}

func (s *WorkoutService) GetSession(familyID, id uint) (*model.WorkoutSession, error) {
	return s.repo.FindSessionByID(familyID, id)
}

func (s *WorkoutService) DeleteSession(familyID, id uint) error {
	return s.repo.DeleteSession(familyID, id)
}

func (s *WorkoutService) UpdateSession(familyID, id uint, req dto.UpdateWorkoutReq) error {
	// 查出原记录并校验归属
	oldSession, err := s.repo.FindSessionByID(familyID, id)
	if err != nil {
		return errors.New("记录不存在")
	}

	date, err := util.ParseDate(req.Date)
	if err != nil {
		return errors.New("日期格式错误")
	}

	// 覆盖更新字段
	oldSession.Date = date
	oldSession.Note = req.Note
	oldSession.Sets = nil // 清空旧的 Sets，下面重新插入
	for _, setReq := range req.Sets {
		oldSession.Sets = append(oldSession.Sets, model.WorkoutSet{
			ExerciseName: setReq.ExerciseName,
			Level:        setReq.Level,
			Sets:         setReq.Sets,
			Reps:         setReq.Reps,
			Unit:         setReq.Unit,
			Modifier:     setReq.Modifier,
			OriginalText: setReq.OriginalText,
		})
	}

	return s.repo.UpdateSession(oldSession)
}

func (s *WorkoutService) GetTrend(familyID, userID uint, readAll bool, exerciseName string) ([]dto.TrendPoint, error) {
	raw, err := s.repo.GetTrend(familyID, userID, readAll, exerciseName)
	if err != nil {
		return nil, err
	}
	byDate := make(map[string]*dto.TrendPoint)
	for _, r := range raw {
		date := formatDate(r["date"])
		if _, ok := byDate[date]; !ok {
			byDate[date] = &dto.TrendPoint{Date: date}
		}
		point := byDate[date]
		level := toInt(r["level"])
		sets := toInt(r["sets"])
		reps := toInt(r["reps"])
		unit := toStr(r["unit"])
		modifier := toStr(r["modifier"])
		point.TotalScore += workout.CalculateScore(level, sets, reps, unit, modifier)
		point.TotalReps += sets * reps
		if level > point.MaxLevel {
			point.MaxLevel = level
		}
	}
	result := make([]dto.TrendPoint, 0, len(byDate))
	for _, p := range byDate {
		result = append(result, *p)
	}
	sortByDate(result)
	return result, nil
}

func (s *WorkoutService) GetMaxLevels(familyID, userID uint, readAll bool) (map[string]int, error) {
	return s.repo.GetMaxLevels(familyID, userID, readAll)
}

// GetLastSets 获取上次该动作的组数记录
func (s *WorkoutService) GetLastSets(familyID, userID uint, exerciseName string) ([]model.WorkoutSet, error) {
	return s.repo.FindLastSetsByExercise(familyID, userID, exerciseName)
}

// ============ 辅助函数 ============

func formatDate(d interface{}) string {
	switch v := d.(type) {
	case string:
		if len(v) >= 10 {
			return v[:10]
		}
		return v
	case interface{ Format(string) string }:
		return v.Format("2006-01-02")
	}
	return ""
}

func toInt(v interface{}) int {
	switch n := v.(type) {
	case int64:
		return int(n)
	case int:
		return n
	case float64:
		return int(n)
	}
	return 0
}

func toStr(v interface{}) string {
	if s, ok := v.(string); ok {
		return s
	}
	if b, ok := v.([]byte); ok {
		return string(b)
	}
	return ""
}

func sortByDate(points []dto.TrendPoint) {
	for i := 1; i < len(points); i++ {
		for j := i; j > 0 && points[j-1].Date > points[j].Date; j-- {
			points[j-1], points[j] = points[j], points[j-1]
		}
	}
}
