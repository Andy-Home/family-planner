package service

import (
	"testing"

	"family-planner/backend/internal/model"
	courseservice "family-planner/backend/internal/modules/course/service"
	rewardservice "family-planner/backend/internal/modules/reward/service"
	"family-planner/backend/internal/modules/todo/dto"
	"family-planner/backend/internal/testutil"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// setupTodoService 组装一个完整的 TodoService 测试环境：
//   - FakeTodoRepo：内存版待办存储
//   - FakePointRepo：记录积分发放日志
//   - FakeFragmentRepo：记录碎片发放日志
//   - FakeUserRepo：预置 ID=2 的孩子用户
//
// 返回的多个 Fake 引用用于在测试中断言"副作用是否发生"。
func setupTodoService() (
	*TodoService,
	*testutil.FakeTodoRepo,
	*testutil.FakeTodoItemRepo,
	*testutil.FakePointRepo,
	*testutil.FakeFragmentRepo,
) {
	todoRepo := testutil.NewFakeTodoRepo()
	itemRepo := testutil.NewFakeTodoItemRepo()
	userRepo := testutil.NewFakeUserRepo()

	// 预置家庭 1 里的孩子 ID=2（承担人前置条件）
	u := &model.User{FamilyID: 1, DisplayName: "孩子"}
	u.ID = 2
	userRepo.Users[2] = u

	pointRepo := &testutil.FakePointRepo{}
	settingsRepo := &testutil.FakeFamilySettingsRepo{}
	pointSvc := rewardservice.NewPointService(pointRepo, settingsRepo)

	fragRepo := &testutil.FakeFragmentRepo{}
	fragSvc := rewardservice.NewFragmentService(fragRepo)

	pendingRepo := &testutil.FakePendingConsumptionRepo{}
	pendingSvc := courseservice.NewPendingConsumptionService(pendingRepo, nil, nil, nil)
	workoutRepo := &testutil.FakeWorkoutRepo{}
	planRepo := testutil.NewFakeWorkoutPlanRepo()

	svc := NewTodoService(
		todoRepo, userRepo, pointSvc, fragSvc, pendingSvc, itemRepo, workoutRepo, planRepo, nil,
	)
	return svc, todoRepo, itemRepo, pointRepo, fragRepo
}

// TestTodoService_CompleteTodo_WithPoints 验证完成待办会发放积分：
//   - 每条待办只发一次积分（幂等）
//   - 积分归属人 = 待办承担人
//   - 积分数量 = PointsPerCompletion
//
// 这是奖励体系的最基础一环，一旦断链孩子就收不到积分。
func TestTodoService_CompleteTodo_WithPoints(t *testing.T) {
	svc, todoRepo, _, pointRepo, _ := setupTodoService()

	// 准备：一条 5 积分的待办，承担人是 ID=2
	todo := &model.Todo{
		FamilyID:            1,
		AssigneeID:          2,
		CreatorID:           1,
		Title:               "做家务",
		PointsPerCompletion: 5,
	}
	_ = todoRepo.CreateTodo(todo, nil)

	// 执行：完成
	err := svc.CompleteTodo(1, 2, todo.ID, dto.CompleteTodoReq{})
	require.NoError(t, err)

	// 断言：状态变更 + 积分发放
	updated, _ := todoRepo.FindTodoByID(1, todo.ID)
	assert.True(t, updated.Completed)

	require.Len(t, pointRepo.Logs, 1, "完成时应发放 1 条积分流水")
	assert.Equal(t, 5, pointRepo.Logs[0].Points, "积分数量 = PointsPerCompletion")
	assert.Equal(t, uint(2), pointRepo.Logs[0].ChildUserID, "积分归承担人")
	assert.Equal(t, todo.ID, pointRepo.Logs[0].TodoID)
}

// TestTodoService_CompleteTodo_WithFragments 验证完成带模板的待办会按模板下配置的
// 碎片规则发放碎片（每个规则一条流水）。
// 业务规则：碎片奖励由"模板→规则"链路驱动，与积分独立。
func TestTodoService_CompleteTodo_WithFragments(t *testing.T) {
	svc, todoRepo, _, _, fragRepo := setupTodoService()

	// 准备：模板 88 下配置 2 条碎片规则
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

	// 执行
	err := svc.CompleteTodo(1, 2, todo.ID, dto.CompleteTodoReq{})
	require.NoError(t, err)

	// 断言：2 条规则 → 2 条流水
	require.Len(t, fragRepo.Logs, 2, "每个碎片规则应生成一条流水")
	assert.Equal(t, uint(1), fragRepo.Logs[0].FragmentTypeID)
	assert.Equal(t, 2, fragRepo.Logs[0].Amount)
	assert.Equal(t, uint(2), fragRepo.Logs[1].FragmentTypeID)
	assert.Equal(t, 1, fragRepo.Logs[1].Amount)
}

// TestTodoService_UncompleteTodo_RevokesPointsAndFragments 验证"取消完成"的补偿逻辑：
// 积分和碎片都必须被撤销（清理对应流水），否则用户可以通过反复勾选完成来刷奖励。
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

	// 1) 先完成——应发放奖励
	_ = svc.CompleteTodo(1, 2, todo.ID, dto.CompleteTodoReq{})
	assert.Len(t, pointRepo.Logs, 1, "完成后应有 1 条积分流水")
	assert.Len(t, fragRepo.Logs, 1, "完成后应有 1 条碎片流水")

	// 2) 再取消完成——应全部撤销
	err := svc.UncompleteTodo(1, 2, todo.ID)
	require.NoError(t, err)

	updated, _ := todoRepo.FindTodoByID(1, todo.ID)
	assert.False(t, updated.Completed, "状态应回退为未完成")
	assert.Empty(t, pointRepo.Logs, "取消完成后积分流水应全部清理")
	assert.Empty(t, fragRepo.Logs, "取消完成后碎片流水应全部清理")
}

// TestTodoService_CreateTodo_Defaults 验证创建待办时的兜底规则：
//   - PointsPerCompletion <= 0 时兜底为 1（不能出现 0 或负数积分）
//   - CategoryID 为 0 时自动归入家庭默认分类
func TestTodoService_CreateTodo_Defaults(t *testing.T) {
	svc, _, _, _, _ := setupTodoService()

	// 准备：故意传非法值
	req := dto.CreateTodoReq{
		Title:               "测试默认值",
		AssigneeID:          2,
		PointsPerCompletion: -5, // 应被纠正为 1
		CategoryID:          0,  // 应走 EnsureDefaultCategory
	}

	// 执行
	todo, err := svc.CreateTodo(1, 1, req)
	require.NoError(t, err)

	// 断言
	assert.Equal(t, 1, todo.PointsPerCompletion, "负数积分应兜底为 1")
	assert.Equal(t, uint(99), todo.CategoryID, "无分类时应归入默认分类（Fake 返回 ID=99）")
}
