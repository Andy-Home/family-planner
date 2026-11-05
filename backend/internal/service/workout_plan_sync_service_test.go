package service

import (
	"testing"

	"family-planner/backend/internal/model"
	"family-planner/backend/internal/testutil"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGenerateForPlan_WarmupLogic(t *testing.T) {
	planRepo := testutil.NewFakeWorkoutPlanRepo()
	todoRepo := testutil.NewFakeTodoRepo()
	itemRepo := testutil.NewFakeTodoItemRepo()
	workoutRepo := &testutil.FakeWorkoutRepo{}

	svc := NewWorkoutPlanSyncService(planRepo, todoRepo, itemRepo, workoutRepo)

	plan := &model.WorkoutPlan{
		FamilyID: 1,
		UserID:   1,
		Name:     "推类日",
		Active:   true,
	}
	require.NoError(t, planRepo.Create(plan))

	item := &model.WorkoutPlanItem{
		PlanID:       plan.ID,
		FamilyID:     1,
		ExerciseName: "俯卧撑",
		Level:        5,
		Sets:         2,
		Reps:         10,
		Unit:         "reps",
	}
	require.NoError(t, planRepo.CreateItem(item))

	loadedPlan, err := planRepo.FindByID(1, plan.ID)
	require.NoError(t, err)
	require.Len(t, loadedPlan.Items, 1, "计划里应该有 1 个动作")

	date := "2023-10-01"
	require.NoError(t, svc.generateForPlan(loadedPlan, date))

	var generatedTodo *model.Todo
	for _, t1 := range todoRepo.Todos {
		if t1.SourcePlanID == plan.ID && t1.SourcePlanDate == date {
			generatedTodo = t1
			break
		}
	}
	require.NotNil(t, generatedTodo, "应该生成了一个待办")

	items := itemRepo.Items[generatedTodo.ID]
	assert.Len(t, items, 3, "5 级动作应生成 3 个子任务")
	assert.Contains(t, items[0].Title, "🔥")
	assert.Contains(t, items[1].Title, "🔥")
	assert.NotContains(t, items[2].Title, "🔥")
}
