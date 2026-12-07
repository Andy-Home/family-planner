package dto

// TrendPoint 训练趋势数据点
type TrendPoint struct {
	Date       string  `json:"Date"`
	TotalScore float64 `json:"TotalScore"`
	TotalReps  int     `json:"TotalReps"`
	MaxLevel   int     `json:"MaxLevel"`
}

// WorkoutSetReq 训练组请求体
type WorkoutSetReq struct {
	ExerciseName string `json:"ExerciseName" binding:"required"`
	Level        int    `json:"Level"`
	Sets         int    `json:"Sets"`
	Reps         int    `json:"Reps"`
	Unit         string `json:"Unit"`
	Modifier     string `json:"Modifier"`
	OriginalText string `json:"OriginalText"`
}

// CreateWorkoutReq 创建训练记录请求
type CreateWorkoutReq struct {
	Date string          `json:"Date" binding:"required"` // 前端传 YYYY-MM-DD
	Note string          `json:"Note"`
	Sets []WorkoutSetReq `json:"Sets" binding:"required"`
}

// UpdateWorkoutReq 更新训练记录请求
type UpdateWorkoutReq struct {
	Date string          `json:"Date" binding:"required"`
	Note string          `json:"Note"`
	Sets []WorkoutSetReq `json:"Sets" binding:"required"`
}
