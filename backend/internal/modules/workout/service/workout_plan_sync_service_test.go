package service

import (
	"strings"
	"testing"

	"family-planner/backend/internal/model"
	"family-planner/backend/internal/testutil"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGenerateForPlan_WarmupAndFormalSets(t *testing.T) {
	planRepo := testutil.NewFakeWorkoutPlanRepo()
	todoRepo := testutil.NewFakeTodoRepo()
	itemRepo := testutil.NewFakeTodoItemRepo()
	workoutRepo := &testutil.FakeWorkoutRepo{}

	svc := NewWorkoutPlanSyncService(planRepo, todoRepo, itemRepo, workoutRepo)

	// 准备一个计划：包含【双侧动作：俯卧撑 5级 2组】和【单侧动作：深蹲 7级 2组】
	plan := &model.WorkoutPlan{FamilyID: 1, UserID: 1, Name: "综合日", Active: true}
	require.NoError(t, planRepo.Create(plan))

	require.NoError(t, planRepo.CreateItem(&model.WorkoutPlanItem{
		PlanID: plan.ID, FamilyID: 1, ExerciseName: "俯卧撑",
		Level: 5, Sets: 2, Reps: 10, Unit: "reps",
	}))
	require.NoError(t, planRepo.CreateItem(&model.WorkoutPlanItem{
		PlanID: plan.ID, FamilyID: 1, ExerciseName: "深蹲",
		Level: 7, Sets: 2, Reps: 10, Unit: "reps",
	}))

	loadedPlan, _ := planRepo.FindByID(1, plan.ID)
	require.Len(t, loadedPlan.Items, 2)

	// 执行生成
	require.NoError(t, svc.generateForPlan(loadedPlan, "2023-10-01"))

	// 获取生成的待办
	var generatedTodo *model.Todo
	for _, t1 := range todoRepo.Todos {
		if t1.SourcePlanID == plan.ID {
			generatedTodo = t1
			break
		}
	}
	require.NotNil(t, generatedTodo)

	items := itemRepo.Items[generatedTodo.ID]

	// 断言总数：
	// 俯卧撑 5级：热身(4)+热身(3) + 正式(5) 2组 = 4 个条目
	// 深蹲 7级：热身(6)+热身(5) + 正式(7)左 2组 + 正式(7)右 2组 = 6 个条目
	// 总计 10 个条目
	assert.Len(t, items, 10, "应生成 10 个子任务条目")

	// 提取深蹲的数据进行精细化断言
	var squats []model.TodoItem
	for _, item := range items {
		if strings.Contains(item.Title, "深蹲") {
			squats = append(squats, item)
		}
	}

	// 深蹲应生成：热身(无左右) 2个 + 正式(左) 2个 + 正式(右) 2个 = 6 个
	assert.Len(t, squats, 6)

	// 按等级和左右分类统计
	warmup5Count := 0
	warmup6Count := 0
	leftSets := 0
	rightSets := 0

	for _, s := range squats {
		// 热身组（不带左右）
		if !strings.Contains(s.Title, "左") && !strings.Contains(s.Title, "右") {
			if strings.Contains(s.Title, "等级5") {
				warmup5Count++
				assert.Contains(t, s.Title, "10个", "热身组不应带有组数")
			}
			if strings.Contains(s.Title, "等级6") {
				warmup6Count++
			}
		}

		// 正式组（带左右，各 2 条）
		if strings.Contains(s.Title, "左") {
			leftSets++
		}
		if strings.Contains(s.Title, "右") {
			rightSets++
		}
	}

	assert.Equal(t, 1, warmup5Count, "应生成 1 条 5 级热身")
	assert.Equal(t, 1, warmup6Count, "应生成 1 条 6 级热身")
	assert.Equal(t, 2, leftSets, "深蹲左侧应生成 2 条正式组")
	assert.Equal(t, 2, rightSets, "深蹲右侧应生成 2 条正式组")
}
