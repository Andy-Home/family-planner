package service

import (
	"testing"

	"family-planner/backend/internal/dto"
	"family-planner/backend/internal/model"
	"family-planner/backend/internal/testutil" // ⬅️ 新增

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// 辅助函数：组装包含各种 Fake 的 TodoService
func setupTodoService() (
	*TodoService,
	*testutil.FakeTodoRepo, // ⬅️ 改
	*testutil.FakeTodoItemRepo, // ⬅️ 改
	*testutil.FakePointRepo, // ⬅️ 改
	*testutil.FakeFragmentRepo, // ⬅️ 改
) {
	todoRepo := testutil.NewFakeTodoRepo()
	itemRepo := testutil.NewFakeTodoItemRepo()
	userRepo := testutil.NewFakeUserRepo() // ⬅️ 改用 NewFakeUserRepo

	// 注入种子用户
	u := &model.User{FamilyID: 1, DisplayName: "孩子"}
	u.ID = 2
	userRepo.Users[2] = u

	workoutRepo := &testutil.FakeWorkoutRepo{}

	pointRepo := &testutil.FakePointRepo{}
	settingsRepo := &testutil.FakeFamilySettingsRepo{}
	pointSvc := NewPointService(pointRepo, settingsRepo)

	fragRepo := &testutil.FakeFragmentRepo{}
	fragSvc := NewFragmentService(fragRepo)

	pendingRepo := &testutil.FakePendingConsumptionRepo{}
	pendingSvc := NewPendingConsumptionService(pendingRepo, nil, nil, nil)

	svc := NewTodoService(
		todoRepo, userRepo, pointSvc, fragSvc, pendingSvc, itemRepo, workoutRepo,
	)
	return svc, todoRepo, itemRepo, pointRepo, fragRepo
}

func TestTodoService_CompleteTodo_WithPoints(t *testing.T) {
	svc, todoRepo, _, pointRepo, _ := setupTodoService()

	// 准备一个带积分的待办
	todo := &model.Todo{
		FamilyID:            1,
		AssigneeID:          2,
		CreatorID:           1,
		Title:               "做家务",
		PointsPerCompletion: 5,
	}
	_ = todoRepo.CreateTodo(todo, nil)

	// 执行完成
	err := svc.CompleteTodo(1, 2, todo.ID, true)
	require.NoError(t, err)

	// 1. 验证 Todo 状态
	updated, _ := todoRepo.FindTodoByID(1, todo.ID)
	assert.True(t, updated.Completed)

	// 2. 验证积分是否发放
	assert.Len(t, pointRepo.Logs, 1)
	assert.Equal(t, 5, pointRepo.Logs[0].Points)
	assert.Equal(t, uint(2), pointRepo.Logs[0].ChildUserID)
	assert.Equal(t, todo.ID, pointRepo.Logs[0].TodoID)
	assert.Equal(t, "做家务", pointRepo.Logs[0].Title)
}

func TestTodoService_CompleteTodo_WithFragments(t *testing.T) {
	svc, todoRepo, _, _, fragRepo := setupTodoService()

	// 准备模板、碎片规则、以及属于该模板的待办
	tplID := uint(88)
	fragRepo.Rules = []model.FragmentRule{
		{TodoTemplateID: tplID, FragmentTypeID: 1, AmountPerCompletion: 2},
		{TodoTemplateID: tplID, FragmentTypeID: 2, AmountPerCompletion: 1},
	}

	todo := &model.Todo{
		FamilyID:   1,
		AssigneeID: 2,
		TemplateID: tplID,
		Title:      "背诵课文",
	}
	_ = todoRepo.CreateTodo(todo, nil)

	// 执行完成
	err := svc.CompleteTodo(1, 2, todo.ID, true)
	require.NoError(t, err)

	// 验证碎片发放（2条规则应发2条日志）
	assert.Len(t, fragRepo.Logs, 2)
	assert.Equal(t, uint(1), fragRepo.Logs[0].FragmentTypeID)
	assert.Equal(t, 2, fragRepo.Logs[0].Amount)
	assert.Equal(t, uint(2), fragRepo.Logs[1].FragmentTypeID)
	assert.Equal(t, 1, fragRepo.Logs[1].Amount)
}

func TestTodoService_UncompleteTodo_RevokesPointsAndFragments(t *testing.T) {
	svc, todoRepo, _, pointRepo, fragRepo := setupTodoService()

	tplID := uint(88)
	fragRepo.Rules = []model.FragmentRule{
		{TodoTemplateID: tplID, FragmentTypeID: 1, AmountPerCompletion: 1},
	}
	todo := &model.Todo{
		FamilyID:            1,
		AssigneeID:          2,
		TemplateID:          tplID,
		PointsPerCompletion: 10,
	}
	_ = todoRepo.CreateTodo(todo, nil)

	// 1. 先完成（发放）
	_ = svc.CompleteTodo(1, 2, todo.ID, true)
	assert.Len(t, pointRepo.Logs, 1)
	assert.Len(t, fragRepo.Logs, 1)

	// 2. 再取消完成（撤销）
	err := svc.CompleteTodo(1, 2, todo.ID, false)
	require.NoError(t, err)

	updated, _ := todoRepo.FindTodoByID(1, todo.ID)
	assert.False(t, updated.Completed)

	// 积分和碎片都应被清空
	assert.Empty(t, pointRepo.Logs)
	assert.Empty(t, fragRepo.Logs)
}

func TestTodoService_CreateTodo_Defaults(t *testing.T) {
	svc, _, _, _, _ := setupTodoService()

	// 故意传 0 优先级、负数积分
	req := dto.CreateTodoReq{
		Title:               "测试默认值",
		AssigneeID:          2,
		PointsPerCompletion: -5, // 应该被纠正为 1
		CategoryID:          0,  // 应该走 EnsureDefaultCategory
	}

	todo, err := svc.CreateTodo(1, 1, req)
	require.NoError(t, err)

	assert.Equal(t, 1, todo.PointsPerCompletion) // 修正负数
	assert.Equal(t, uint(99), todo.CategoryID)   // Fake 里 EnsureDefaultCategory 返回 99
}
