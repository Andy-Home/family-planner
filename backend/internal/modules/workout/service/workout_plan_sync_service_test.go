package service

import (
	"strings"
	"sync"
	"testing"
	"time"

	"family-planner/backend/internal/model"
	"family-planner/backend/internal/testutil"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ============================================================
// 辅助：构造测试环境
// ============================================================

func setupSyncTest(t *testing.T) (
	*WorkoutPlanSyncService,
	*testutil.FakeWorkoutPlanRepo,
	*testutil.FakeTodoRepo,
	*testutil.FakeTodoItemRepo,
) {
	t.Helper()
	planRepo := testutil.NewFakeWorkoutPlanRepo()
	todoRepo := testutil.NewFakeTodoRepo()
	itemRepo := testutil.NewFakeTodoItemRepo()
	workoutRepo := testutil.NewFakeWorkoutRepo() // 用你已有的

	svc := NewWorkoutPlanSyncService(planRepo, todoRepo, itemRepo, workoutRepo)
	return svc, planRepo, todoRepo, itemRepo
}

// 创建一个“今天应该生成”的计划
func createDailyPlan(t *testing.T, planRepo *testutil.FakeWorkoutPlanRepo, familyID, userID uint, name string) *model.WorkoutPlan {
	t.Helper()
	plan := &model.WorkoutPlan{
		FamilyID:   familyID,
		UserID:     userID,
		Name:       name,
		Frequency:  "daily",
		Active:     true,
		CategoryID: 1,
		Priority:   2,
	}
	if err := planRepo.Create(plan); err != nil {
		t.Fatalf("创建计划失败: %v", err)
	}
	plan.CreatedAt = time.Now().AddDate(0, 0, -1)

	_ = planRepo.CreateItem(&model.WorkoutPlanItem{
		PlanID:       plan.ID,
		ExerciseName: "深蹲",
		Level:        1,
		Sets:         3,
		Reps:         10,
		Unit:         "reps",
	})

	// ⭐ 重新查一遍，让 FindByID 挂载 Items
	reloaded, err := planRepo.FindByID(familyID, plan.ID)
	if err != nil {
		t.Fatalf("重新查询计划失败: %v", err)
	}
	return reloaded
}

// ============================================================
// 1. SyncTodos 基本功能
// ============================================================

func TestSyncTodos_GeneratesOnce(t *testing.T) {
	svc, planRepo, todoRepo, _ := setupSyncTest(t)

	familyID := uint(1)
	plan := createDailyPlan(t, planRepo, familyID, 10, "每日锻炼")
	today := time.Now().Format("2006-01-02")

	// 第 1 次：应该生成
	success, failed := svc.SyncTodos(familyID)
	if len(success) != 1 || success[0] != "每日锻炼" {
		t.Fatalf("第 1 次应成功 1 个，实际 success=%v failed=%v", success, failed)
	}
	if len(failed) != 0 {
		t.Fatalf("第 1 次不应失败，failed=%v", failed)
	}
	if count := todoRepo.CountBySource(familyID, plan.ID, today); count != 1 {
		t.Fatalf("第 1 次应生成 1 个，实际 %d", count)
	}

	// 第 2 次：应该跳过
	success2, failed2 := svc.SyncTodos(familyID)
	if len(success2) != 0 {
		t.Fatalf("第 2 次不应成功，success=%v", success2)
	}
	if len(failed2) != 0 {
		t.Fatalf("第 2 次不应失败，failed=%v", failed2)
	}
	if count := todoRepo.CountBySource(familyID, plan.ID, today); count != 1 {
		t.Fatalf("第 2 次不应新增，实际 %d", count)
	}

	// 第 3 次：仍然跳过
	svc.SyncTodos(familyID)
	if count := todoRepo.CountBySource(familyID, plan.ID, today); count != 1 {
		t.Fatalf("第 3 次不应新增，实际 %d", count)
	}
}

func TestSyncTodos_MultiplePlans(t *testing.T) {
	svc, planRepo, todoRepo, _ := setupSyncTest(t)
	familyID := uint(1)

	plan1 := createDailyPlan(t, planRepo, familyID, 10, "晨练")
	plan2 := createDailyPlan(t, planRepo, familyID, 10, "夜跑")

	success, failed := svc.SyncTodos(familyID)
	if len(failed) != 0 {
		t.Fatalf("不应失败，failed=%v", failed)
	}
	if len(success) != 2 {
		t.Fatalf("应成功 2 个，实际 %v", success)
	}

	today := time.Now().Format("2006-01-02")
	if count := todoRepo.CountBySource(familyID, plan1.ID, today); count != 1 {
		t.Fatalf("晨练应生成 1 个，实际 %d", count)
	}
	if count := todoRepo.CountBySource(familyID, plan2.ID, today); count != 1 {
		t.Fatalf("夜跑应生成 1 个，实际 %d", count)
	}
}

func TestSyncTodos_InactivePlanSkipped(t *testing.T) {
	svc, planRepo, todoRepo, _ := setupSyncTest(t)
	familyID := uint(1)

	plan := createDailyPlan(t, planRepo, familyID, 10, "已停用")
	plan.Active = false

	success, failed := svc.SyncTodos(familyID)
	if len(success) != 0 || len(failed) != 0 {
		t.Fatalf("停用计划不应处理，success=%v failed=%v", success, failed)
	}

	today := time.Now().Format("2006-01-02")
	if count := todoRepo.CountBySource(familyID, plan.ID, today); count != 0 {
		t.Fatalf("停用计划不应生成，实际 %d", count)
	}
}

func TestSyncTodos_NoPlans(t *testing.T) {
	svc, _, _, _ := setupSyncTest(t)
	success, failed := svc.SyncTodos(999)
	if len(success) != 0 || len(failed) != 0 {
		t.Fatalf("无计划时不应有结果，success=%v failed=%v", success, failed)
	}
}

// ============================================================
// 2. Enqueue
// ============================================================

func TestEnqueue_TodayAndTomorrow(t *testing.T) {
	svc, planRepo, todoRepo, _ := setupSyncTest(t)
	familyID := uint(1)
	plan := createDailyPlan(t, planRepo, familyID, 10, "健身")

	today := time.Now().Format("2006-01-02")
	tomorrow := time.Now().AddDate(0, 0, 1).Format("2006-01-02")

	// 排入今天
	if err := svc.Enqueue(familyID, plan.ID, "today"); err != nil {
		t.Fatalf("Enqueue today 失败: %v", err)
	}
	if count := todoRepo.CountBySource(familyID, plan.ID, today); count != 1 {
		t.Fatalf("今天应生成 1 个，实际 %d", count)
	}

	// 排入明天
	if err := svc.Enqueue(familyID, plan.ID, "tomorrow"); err != nil {
		t.Fatalf("Enqueue tomorrow 失败: %v", err)
	}
	if count := todoRepo.CountBySource(familyID, plan.ID, tomorrow); count != 1 {
		t.Fatalf("明天应生成 1 个，实际 %d", count)
	}

	// 再次排入今天：应报错
	err := svc.Enqueue(familyID, plan.ID, "today")
	if err == nil {
		t.Fatal("重复排入今天应报错")
	}
	if !contains(err.Error(), "已存在") {
		t.Fatalf("错误信息应包含 '已存在'，实际: %v", err)
	}
}

func TestEnqueue_PlanNotFound(t *testing.T) {
	svc, _, _, _ := setupSyncTest(t)
	if err := svc.Enqueue(1, 999, "today"); err == nil {
		t.Fatal("计划不存在时应报错")
	}
}

// ============================================================
// 3. RegenerateToday
// ============================================================

func TestRegenerateToday(t *testing.T) {
	svc, planRepo, todoRepo, _ := setupSyncTest(t)
	familyID := uint(1)
	plan := createDailyPlan(t, planRepo, familyID, 10, "健身")

	today := time.Now().Format("2006-01-02")

	// 先生成
	svc.SyncTodos(familyID)
	firstTodos := todoRepo.FindBySource(familyID, plan.ID, today)
	if len(firstTodos) != 1 {
		t.Fatalf("首次应生成 1 个，实际 %d", len(firstTodos))
	}
	firstID := firstTodos[0].ID

	// 重新生成
	if err := svc.RegenerateToday(familyID, plan.ID); err != nil {
		t.Fatalf("RegenerateToday 失败: %v", err)
	}

	// 应该还是 1 个，但 ID 不同（证明是重建）
	newTodos := todoRepo.FindBySource(familyID, plan.ID, today)
	if len(newTodos) != 1 {
		t.Fatalf("重新生成后应为 1 个，实际 %d", len(newTodos))
	}
	if newTodos[0].ID == firstID {
		t.Fatalf("重新生成后 ID 应不同（旧 %d 新 %d）", firstID, newTodos[0].ID)
	}
}

func TestRegenerateToday_KeepsCompleted(t *testing.T) {
	svc, planRepo, todoRepo, _ := setupSyncTest(t)
	familyID := uint(1)
	plan := createDailyPlan(t, planRepo, familyID, 10, "健身")

	today := time.Now().Format("2006-01-02")

	// 先生成
	svc.SyncTodos(familyID)
	firstTodos := todoRepo.FindBySource(familyID, plan.ID, today)
	firstTodos[0].Completed = true // 标记完成

	// 重新生成
	if err := svc.RegenerateToday(familyID, plan.ID); err != nil {
		t.Fatalf("RegenerateToday 失败: %v", err)
	}

	// 应该有 2 个：1 个已完成（保留）+ 1 个新的未完成
	allTodos := todoRepo.FindBySource(familyID, plan.ID, today)
	if len(allTodos) != 2 {
		t.Fatalf("应保留已完成 + 新增未完成 = 2 个，实际 %d", len(allTodos))
	}

	// 统计完成/未完成
	completed := 0
	uncompleted := 0
	for _, t := range allTodos {
		if t.Completed {
			completed++
		} else {
			uncompleted++
		}
	}
	if completed != 1 {
		t.Fatalf("已完成应保留 1 个，实际 %d", completed)
	}
	if uncompleted != 1 {
		t.Fatalf("未完成应新增 1 个，实际 %d", uncompleted)
	}
}

// ============================================================
// 4. 并发安全
// ============================================================

func TestSyncTodos_ConcurrentSafety(t *testing.T) {
	svc, planRepo, todoRepo, _ := setupSyncTest(t)
	familyID := uint(1)
	plan := createDailyPlan(t, planRepo, familyID, 10, "健身")
	today := time.Now().Format("2006-01-02")

	// 并发 20 次
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			svc.SyncTodos(familyID)
		}()
	}
	wg.Wait()

	// 应该只生成 1 个
	if count := todoRepo.CountBySource(familyID, plan.ID, today); count != 1 {
		t.Fatalf("并发 20 次应只生成 1 个，实际 %d", count)
	}
}

func TestSyncTodos_ConcurrentDifferentFamilies(t *testing.T) {
	svc, planRepo, todoRepo, _ := setupSyncTest(t)

	// 创建 5 个家庭，每个 1 个计划
	plans := make([]*model.WorkoutPlan, 5)
	for i := 0; i < 5; i++ {
		familyID := uint(i + 1)
		plans[i] = createDailyPlan(t, planRepo, familyID, 10, "健身"+string(rune('A'+i)))
	}

	var wg sync.WaitGroup
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func(fid uint) {
			defer wg.Done()
			svc.SyncTodos(fid)
		}(uint(i + 1))
	}
	wg.Wait()

	today := time.Now().Format("2006-01-02")
	for i, plan := range plans {
		familyID := uint(i + 1)
		if count := todoRepo.CountBySource(familyID, plan.ID, today); count != 1 {
			t.Fatalf("家庭 %d 应生成 1 个，实际 %d", familyID, count)
		}
	}
}

// ============================================================
// 5. shouldGenerateToday 频率测试
// ============================================================

func TestShouldGenerateToday_Daily(t *testing.T) {
	svc := &WorkoutPlanSyncService{}
	plan := &model.WorkoutPlan{
		Active:    true,
		Frequency: "daily",
	}
	plan.CreatedAt = time.Now().AddDate(0, 0, -7)

	if !svc.shouldGenerateToday(plan, time.Now()) {
		t.Fatal("daily 应每天生成")
	}
}

func TestShouldGenerateToday_EveryN(t *testing.T) {
	svc := &WorkoutPlanSyncService{}
	now := time.Now()

	// 每 3 天：创建当天（diff=0）应生成
	plan := &model.WorkoutPlan{
		Active:    true,
		Frequency: "every:3",
	}
	plan.CreatedAt = now
	if !svc.shouldGenerateToday(plan, now) {
		t.Fatal("every:3 创建当天应生成（diff=0）")
	}

	// 昨天创建（diff=1）不应生成
	plan.CreatedAt = now.AddDate(0, 0, -1)
	if svc.shouldGenerateToday(plan, now) {
		t.Fatal("every:3 第 1 天不应生成")
	}

	// 3 天前创建（diff=3）应生成
	plan.CreatedAt = now.AddDate(0, 0, -3)
	if !svc.shouldGenerateToday(plan, now) {
		t.Fatal("every:3 第 3 天应生成")
	}
}

func TestShouldGenerateToday_Weekly(t *testing.T) {
	svc := &WorkoutPlanSyncService{}
	now := time.Now()

	todayISO := getISOWeekday(now)
	otherISO := todayISO%7 + 1

	// 包含今天
	plan := &model.WorkoutPlan{
		Active:    true,
		Frequency: "weekly:" + itoa(todayISO),
	}
	plan.CreatedAt = now.AddDate(0, 0, -7)
	if !svc.shouldGenerateToday(plan, now) {
		t.Fatalf("weekly:%d 应生成", todayISO)
	}

	// 不包含今天
	plan.Frequency = "weekly:" + itoa(otherISO)
	if svc.shouldGenerateToday(plan, now) {
		t.Fatalf("weekly:%d 不应生成", otherISO)
	}

	// 全星期
	plan.Frequency = "weekly:1,2,3,4,5,6,7"
	if !svc.shouldGenerateToday(plan, now) {
		t.Fatal("weekly:1,2,3,4,5,6,7 应每天生成")
	}
}

func TestShouldGenerateToday_Inactive(t *testing.T) {
	svc := &WorkoutPlanSyncService{}
	plan := &model.WorkoutPlan{
		Active:    false,
		Frequency: "daily",
	}
	plan.CreatedAt = time.Now().AddDate(0, 0, -1)
	if svc.shouldGenerateToday(plan, time.Now()) {
		t.Fatal("停用计划不应生成")
	}
}

func TestShouldGenerateToday_EmptyFrequency(t *testing.T) {
	svc := &WorkoutPlanSyncService{}
	plan := &model.WorkoutPlan{
		Active:    true,
		Frequency: "",
	}
	plan.CreatedAt = time.Now().AddDate(0, 0, -1)
	if svc.shouldGenerateToday(plan, time.Now()) {
		t.Fatal("空频率不应生成")
	}
}

func TestShouldGenerateToday_FutureCreation(t *testing.T) {
	svc := &WorkoutPlanSyncService{}
	plan := &model.WorkoutPlan{
		Active:    true,
		Frequency: "daily",
	}
	plan.CreatedAt = time.Now().AddDate(0, 0, 1) // 明天创建
	if svc.shouldGenerateToday(plan, time.Now()) {
		t.Fatal("未来创建的计划不应在今天生成")
	}
}

// ============================================================
// 6. buildTodoAndItems 细节
// ============================================================

func TestBuildTodoAndItems_CreatesTodoAndItems(t *testing.T) {
	svc, planRepo, todoRepo, itemRepo := setupSyncTest(t)
	familyID := uint(1)
	plan := createDailyPlan(t, planRepo, familyID, 10, "深蹲训练")

	today := time.Now().Format("2006-01-02")

	if err := svc.buildTodoAndItems(plan, today); err != nil {
		t.Fatalf("buildTodoAndItems 失败: %v", err)
	}

	// 验证 Todo
	todos := todoRepo.FindBySource(familyID, plan.ID, today)
	if len(todos) != 1 {
		t.Fatalf("应创建 1 个 Todo，实际 %d", len(todos))
	}
	todo := todos[0]
	if todo.Title != "深蹲训练" {
		t.Fatalf("Title 应为 '深蹲训练'，实际 %s", todo.Title)
	}
	if todo.TodoType != "workout" {
		t.Fatalf("TodoType 应为 'workout'，实际 %s", todo.TodoType)
	}
	if todo.SourcePlanID != plan.ID {
		t.Fatalf("SourcePlanID 应为 %d，实际 %d", plan.ID, todo.SourcePlanID)
	}
	if todo.SourcePlanDate != today {
		t.Fatalf("SourcePlanDate 应为 %s，实际 %s", today, todo.SourcePlanDate)
	}

	// 验证 Items（深蹲 3 组 × 10 个，可能生成多个 TodoItem）
	items := itemRepo.Items[todo.ID]
	if len(items) == 0 {
		t.Fatal("应至少创建 1 个 TodoItem")
	}
	for _, item := range items {
		if item.TodoID != todo.ID {
			t.Fatalf("TodoItem.TodoID 应为 %d，实际 %d", todo.ID, item.TodoID)
		}
	}
}

// ============================================================
// 工具函数
// ============================================================

func contains(s, substr string) bool {
	for i := 0; i+len(substr) <= len(s); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var digits []byte
	for n > 0 {
		digits = append([]byte{byte('0' + n%10)}, digits...)
		n /= 10
	}
	return string(digits)
}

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
