package dto

// ============ 请求 ============

type CreateWorkoutPlanReq struct {
	Name       string              `json:"Name" binding:"required"`
	Frequency  string              `json:"Frequency" binding:"required"`
	CategoryID uint                `json:"CategoryID"`
	Priority   int                 `json:"Priority"`
	Items      []CreatePlanItemReq `json:"Items" binding:"required,min=1,dive"`
}

type CreatePlanItemReq struct {
	ExerciseName string `json:"ExerciseName" binding:"required"`
	Level        int    `json:"Level" binding:"required,min=1,max=10"`
	Sets         int    `json:"Sets" binding:"required,min=1"`
	Reps         int    `json:"Reps" binding:"required,min=1"`
	Unit         string `json:"Unit" binding:"required,oneof=reps seconds"`
	Modifier     string `json:"Modifier" binding:"omitempty,oneof='' left right"`
}

type UpdateWorkoutPlanReq struct {
	Name       string              `json:"Name" binding:"required"`
	Frequency  string              `json:"Frequency" binding:"required"`
	CategoryID uint                `json:"CategoryID"`
	Priority   int                 `json:"Priority"`
	Active     bool                `json:"Active"`
	Items      []UpdatePlanItemReq `json:"Items" binding:"required,min=1,dive"`
}

type UpdatePlanItemReq struct {
	ID           uint   `json:"ID"` // 0 表示新增
	ExerciseName string `json:"ExerciseName" binding:"required"`
	Level        int    `json:"Level" binding:"required,min=1,max=10"`
	Sets         int    `json:"Sets" binding:"required,min=1"`
	Reps         int    `json:"Reps" binding:"required,min=1"`
	Unit         string `json:"Unit" binding:"required,oneof=reps seconds"`
	Modifier     string `json:"Modifier" binding:"omitempty,oneof='' left right"`
}

type ReorderPlanItemsReq struct {
	ItemIDs []uint `json:"ItemIDs" binding:"required,min=1"`
}

type EnqueuePlanReq struct {
	Date string `json:"Date" binding:"required,oneof=today tomorrow"`
}

// ============ 响应 ============

type WorkoutPlanResp struct {
	ID         uint                  `json:"ID"`
	UserID     uint                  `json:"UserID"`
	Name       string                `json:"Name"`
	Frequency  string                `json:"Frequency"`
	Active     bool                  `json:"Active"`
	CategoryID uint                  `json:"CategoryID"`
	Priority   int                   `json:"Priority"`
	Items      []WorkoutPlanItemResp `json:"Items"`
	CreatedAt  string                `json:"CreatedAt"`
}

type WorkoutPlanItemResp struct {
	ID           uint   `json:"ID"`
	ExerciseName string `json:"ExerciseName"`
	Level        int    `json:"Level"`
	Sets         int    `json:"Sets"`
	Reps         int    `json:"Reps"`
	Unit         string `json:"Unit"`
	Modifier     string `json:"Modifier"`
	SortOrder    int    `json:"SortOrder"`
}
