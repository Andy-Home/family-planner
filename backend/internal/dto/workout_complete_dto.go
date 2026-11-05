package dto

// PlanItemDiff 计划项差异
type PlanItemDiff struct {
	PlanItemID   uint   `json:"PlanItemID"`
	ExerciseName string `json:"ExerciseName"`
	Level        int    `json:"Level"`
	OldSets      int    `json:"OldSets"`
	NewSets      int    `json:"NewSets"`
	OldReps      int    `json:"OldReps"`
	NewReps      int    `json:"NewReps"`
}

// CompletePreviewResp 完成预览响应
type CompletePreviewResp struct {
	NeedConfirm bool           `json:"NeedConfirm"`
	Diff        []PlanItemDiff `json:"Diff"`
}

// CompleteTodoReq 完成请求（通用）
type CompleteTodoReq struct {
	// 仅 workout 待办有效：勾选上浮的 PlanItem ID 列表
	UpdatePlanItemIDs []uint `json:"UpdatePlanItemIDs"`
}

// ToggleItemResp 勾选子任务响应
type ToggleItemResp struct {
	Completed   bool           `json:"Completed"`
	NeedConfirm bool           `json:"NeedConfirm"`
	Diff        []PlanItemDiff `json:"Diff"`
}
