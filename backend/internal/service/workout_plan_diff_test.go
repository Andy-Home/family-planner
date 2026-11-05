package service

import (
	"encoding/json"
	"testing"

	"family-planner/backend/internal/model"
	"family-planner/backend/internal/testutil"

	"github.com/stretchr/testify/assert"
)

func TestCalcWorkoutDiff(t *testing.T) {
	planRepo := testutil.NewFakeWorkoutPlanRepo()
	svc := &TodoService{planRepo: planRepo}

	// 1. 准备计划基线
	plan := &model.WorkoutPlan{FamilyID: 1, Name: "推类日"}
	_ = planRepo.Create(plan)
	item := &model.WorkoutPlanItem{PlanID: plan.ID, FamilyID: 1, ExerciseName: "俯卧撑", Level: 5, Sets: 2, Reps: 10}
	_ = planRepo.CreateItem(item)

	// 2. 准备实际执行的待办
	todo := &model.Todo{FamilyID: 1, SourcePlanID: plan.ID, TodoType: "workout"}

	// 3. 模拟子任务：修改了组数为 3，次数为 12
	meta, _ := json.Marshal(map[string]interface{}{
		"exercise": "俯卧撑",
		"sets":     3,
		"reps":     12,
		"isWarmup": false,
	})
	items := []model.TodoItem{
		{Metadata: string(meta)},
	}

	// 4. 执行差异计算
	diffs, err := svc.calcWorkoutDiff(todo, items)
	assert.NoError(t, err)

	// 5. 断言差异
	assert.Len(t, diffs, 1)
	assert.Equal(t, 3, diffs[0].NewSets)
	assert.Equal(t, 12, diffs[0].NewReps)
}
