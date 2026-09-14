package service

import (
	"family-planner/backend/internal/model"
	"family-planner/backend/internal/repository"
	"family-planner/backend/internal/util"
)

type WorkoutService struct {
	repo *repository.WorkoutRepo
}

func NewWorkoutService(repo *repository.WorkoutRepo) *WorkoutService {
	return &WorkoutService{repo: repo}
}

func (s *WorkoutService) CreateSession(session *model.WorkoutSession) error {
	return s.repo.CreateSession(session)
}

func (s *WorkoutService) GetSessions(start, end string) ([]model.WorkoutSession, error) {
	return s.repo.FindSessionsByDateRange(start, end)
}

func (s *WorkoutService) GetSession(id uint) (*model.WorkoutSession, error) {
	return s.repo.FindSessionByID(id)
}

func (s *WorkoutService) DeleteSession(id uint) error {
	return s.repo.DeleteSession(id)
}

func (s *WorkoutService) UpdateSession(session *model.WorkoutSession) error {
	return s.repo.UpdateSession(session)
}

// TrendPoint 趋势数据点
type TrendPoint struct {
	Date         string  `json:"Date"`
	TotalScore   float64 `json:"TotalScore"`
	TotalReps    int     `json:"TotalReps"`
	MaxLevel     int     `json:"MaxLevel"`
}

// GetTrend 获取单动作趋势
func (s *WorkoutService) GetTrend(exerciseName string) ([]TrendPoint, error) {
	raw, err := s.repo.GetTrend(exerciseName)
	if err != nil {
		return nil, err
	}

	// 按日期聚合
	byDate := make(map[string]*TrendPoint)
	for _, r := range raw {
		date := ""
		if d, ok := r["date"]; ok {
			date = formatDate(d)
		}
		if _, exists := byDate[date]; !exists {
			byDate[date] = &TrendPoint{Date: date}
		}
		point := byDate[date]

		level := toInt(r["level"])
		sets := toInt(r["sets"])
		reps := toInt(r["reps"])
		unit := toStr(r["unit"])
		modifier := toStr(r["modifier"])

		point.TotalScore += util.CalculateScore(level, sets, reps, unit, modifier)
		point.TotalReps += sets * reps
		if level > point.MaxLevel {
			point.MaxLevel = level
		}
	}

	// 转成有序切片
	result := make([]TrendPoint, 0, len(byDate))
	for _, p := range byDate {
		result = append(result, *p)
	}
	// 按日期排序
	sortByDate(result)
	return result, nil
}

// GetMaxLevels 获取各动作的历史最高等级
func (s *WorkoutService) GetMaxLevels() (map[string]int, error) {
	return s.repo.GetMaxLevels()
}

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

func sortByDate(points []TrendPoint) {
	for i := 1; i < len(points); i++ {
		for j := i; j > 0 && points[j-1].Date > points[j].Date; j-- {
			points[j-1], points[j] = points[j], points[j-1]
		}
	}
}