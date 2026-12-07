package service

import (
	"encoding/json"
	"testing"

	"family-planner/backend/internal/model"
	"family-planner/backend/internal/testutil"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCalcWorkoutDiff_Unilateral(t *testing.T) {
	planRepo := testutil.NewFakeWorkoutPlanRepo()
	svc := &TodoService{planRepo: planRepo}

	// 1. 准备基线：深蹲 7 级，2组 10次（左右自动拆分）
	plan := &model.WorkoutPlan{FamilyID: 1, Name: "深蹲日"}
	require.NoError(t, planRepo.Create(plan))
	item := &model.WorkoutPlanItem{PlanID: plan.ID, FamilyID: 1, ExerciseName: "深蹲", Level: 7, Sets: 2, Reps: 10}
	require.NoError(t, planRepo.CreateItem(item))

	todo := &model.Todo{FamilyID: 1, SourcePlanID: plan.ID, TodoType: "workout"}

	// 2. 准备子任务：左边做了 3 组 12 次，右边做了 2 组 10 次（即右侧和基线完全一致）
	var items []model.TodoItem

	// 左 3 组
	for i := 0; i < 3; i++ {
		meta, _ := json.Marshal(map[string]interface{}{"exercise": "深蹲", "sets": 1, "reps": 12, "modifier": "left", "isWarmup": false})
		items = append(items, model.TodoItem{Metadata: string(meta)})
	}
	// 右 2 组
	for i := 0; i < 2; i++ {
		meta, _ := json.Marshal(map[string]interface{}{"exercise": "深蹲", "sets": 1, "reps": 10, "modifier": "right", "isWarmup": false})
		items = append(items, model.TodoItem{Metadata: string(meta)})
	}
	// 加两个热身组，确认不会干扰比对
	metaW, _ := json.Marshal(map[string]interface{}{"exercise": "深蹲", "sets": 1, "reps": 10, "isWarmup": true})
	items = append(items, model.TodoItem{Metadata: string(metaW)})

	// 3. 执行比对
	diffs, err := svc.calcWorkoutDiff(todo, items)
	require.NoError(t, err)

	// 4. 断言：应该只有左侧发生了差异（2组10 -> 3组12），右侧完全一致，不应报差异
	require.Len(t, diffs, 1, "应该只检测出 1 条差异（左侧）")

	diff := diffs[0]
	assert.Contains(t, diff.ExerciseName, "左", "差异项应该标明是左侧")
	assert.Equal(t, 2, diff.OldSets)
	assert.Equal(t, 3, diff.NewSets)
	assert.Equal(t, 10, diff.OldReps)
	assert.Equal(t, 12, diff.NewReps)
}
