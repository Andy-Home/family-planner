package service

import (
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"

	"family-planner/backend/internal/model"
	workout "family-planner/backend/internal/modules/workout/domain"
	"family-planner/backend/internal/shared/contract"
	"family-planner/backend/internal/util"
)

// ErrTodoAlreadyExists 表示该计划在该日期已生成过待办
var ErrTodoAlreadyExists = errors.New("该日期的待办已存在")

type WorkoutPlanSyncService struct {
	planRepo    contract.WorkoutPlanRepository
	todoRepo    contract.TodoRepository
	itemRepo    contract.TodoItemRepository
	workoutRepo contract.WorkoutRepository

	familyLocksMu sync.RWMutex
	familyLocks   map[uint]*sync.Mutex
}

func NewWorkoutPlanSyncService(
	planRepo contract.WorkoutPlanRepository,
	todoRepo contract.TodoRepository,
	itemRepo contract.TodoItemRepository,
	workoutRepo contract.WorkoutRepository,
) *WorkoutPlanSyncService {
	return &WorkoutPlanSyncService{
		planRepo:    planRepo,
		todoRepo:    todoRepo,
		itemRepo:    itemRepo,
		workoutRepo: workoutRepo,
		familyLocks: make(map[uint]*sync.Mutex),
	}
}

func (s *WorkoutPlanSyncService) getFamilyLock(familyID uint) *sync.Mutex {
	// 快路径：读锁
	s.familyLocksMu.RLock()
	lock, ok := s.familyLocks[familyID]
	s.familyLocksMu.RUnlock()
	if ok {
		return lock
	}

	// 慢路径：写锁 + 双重检查
	s.familyLocksMu.Lock()
	defer s.familyLocksMu.Unlock()

	// 双重检查（可能其他 goroutine 已经创建）
	if lock, ok := s.familyLocks[familyID]; ok {
		return lock
	}
	lock = &sync.Mutex{}
	s.familyLocks[familyID] = lock
	return lock
}

// ============================================================
// 对外方法
// ============================================================

// SyncTodos 供定时任务调用，处理所有有效计划
func (s *WorkoutPlanSyncService) SyncTodos(familyID uint) ([]string, []string) {
	lock := s.getFamilyLock(familyID)
	lock.Lock()
	defer lock.Unlock()

	plans, _ := s.planRepo.FindByUser(familyID, 0, false)

	today := time.Now().Format("2006-01-02")
	var success []string
	var failed []string

	for i := range plans {
		plan := &plans[i]
		if !s.shouldGenerateToday(plan, time.Now()) {
			continue
		}

		err := s.generateForPlan(plan, today)
		if err != nil {
			if errors.Is(err, ErrTodoAlreadyExists) {
				continue // 已生成过，跳过
			}
			failed = append(failed, fmt.Sprintf("%s: %v", plan.Name, err))
		} else {
			success = append(success, plan.Name)
		}
	}
	return success, failed
}

// Enqueue 手动排入今天或明天
func (s *WorkoutPlanSyncService) Enqueue(familyID, planID uint, dateStr string) error {
	plan, err := s.planRepo.FindByID(familyID, planID)
	if err != nil {
		return err
	}

	targetDate := time.Now()
	if dateStr == "tomorrow" {
		targetDate = targetDate.AddDate(0, 0, 1)
	}
	date := targetDate.Format("2006-01-02")

	err = s.generateForPlan(plan, date)
	if err != nil {
		if errors.Is(err, ErrTodoAlreadyExists) {
			return fmt.Errorf("该日期的待办已存在，无需重复生成")
		}
		return err
	}
	return nil
}

// RegenerateToday 重新生成今天
func (s *WorkoutPlanSyncService) RegenerateToday(familyID, planID uint) error {
	plan, err := s.planRepo.FindByID(familyID, planID)
	if err != nil {
		return err
	}

	today := time.Now().Format("2006-01-02")

	// 删掉今天未完成的待办（保留已完成的作为历史）
	_ = s.todoRepo.DeleteUncompletedBySource(familyID, planID)

	// 用 WithoutCheck 直接生成（因为已经删了未完成的）
	return s.generateForPlanWithoutCheck(plan, today)
}

// ============================================================
// 生成逻辑
// ============================================================

// shouldGenerateToday 判断指定的计划在给定的日期是否应该生成待办
func (s *WorkoutPlanSyncService) shouldGenerateToday(plan *model.WorkoutPlan, today time.Time) bool {
	// 1. 如果计划已停用，绝不生成
	if !plan.Active {
		return false
	}

	freq := plan.Frequency
	if freq == "" {
		return false
	}

	// 2. 统一把 today 和 created_at 归零到当天的 00:00:00，消除时分秒误差
	y, m, d := today.Date()
	todayMidnight := time.Date(y, m, d, 0, 0, 0, 0, today.Location())

	cy, cm, cd := plan.CreatedAt.Date()
	createdMidnight := time.Date(cy, cm, cd, 0, 0, 0, 0, plan.CreatedAt.Location())

	// 如果计划是未来创建的（防御性处理），不生成
	if todayMidnight.Before(createdMidnight) {
		return false
	}

	// 3. 判断具体的频率
	switch {
	case freq == "daily":
		return true

	case strings.HasPrefix(freq, "every:"):
		// 格式：every:N
		nStr := strings.TrimPrefix(freq, "every:")
		n, err := strconv.Atoi(nStr)
		if err != nil || n <= 0 {
			return false
		}

		// 计算相差的天数
		daysDiff := int(todayMidnight.Sub(createdMidnight).Hours() / 24)

		// 因为锚点是创建时间，如果差值是 N 的整数倍，则生成
		// 如果希望创建当天就生成，就是 diff % N == 0（因为今天和今天相差 0，0%N=0）
		return daysDiff%n == 0

	case strings.HasPrefix(freq, "weekly:"):
		// 格式：weekly:1,3,5 (1=周一, 7=周日)
		daysStr := strings.TrimPrefix(freq, "weekly:")
		if daysStr == "" {
			return false
		}

		// 获取今天的 ISO 星期（1-7）
		todayISO := getISOWeekday(todayMidnight)

		// 解析配置的星期列表
		targetDays := strings.Split(daysStr, ",")
		for _, dayStr := range targetDays {
			dayInt, err := strconv.Atoi(strings.TrimSpace(dayStr))
			if err == nil && dayInt == todayISO {
				return true
			}
		}
		return false
	}

	return false
}

// getISOWeekday 将 Go 的 time.Weekday 转换为 ISO 标准（周一=1，周日=7）
func getISOWeekday(t time.Time) int {
	wd := int(t.Weekday())
	if wd == 0 { // Go 中 Sunday 是 0
		return 7
	}
	return wd
}

// generateForPlan 带重复检查的生成（供 SyncTodos / Enqueue 用）
func (s *WorkoutPlanSyncService) generateForPlan(plan *model.WorkoutPlan, date string) error {
	exists, err := s.todoRepo.ExistsBySource(plan.FamilyID, plan.ID, date)
	if err != nil {
		return fmt.Errorf("检查重复失败: %w", err)
	}
	if exists {
		return ErrTodoAlreadyExists
	}

	return s.buildTodoAndItems(plan, date)
}

// generateForPlanWithoutCheck 不带重复检查的生成（供 RegenerateToday 用）
func (s *WorkoutPlanSyncService) generateForPlanWithoutCheck(plan *model.WorkoutPlan, date string) error {
	return s.buildTodoAndItems(plan, date)
}

// buildTodoAndItems 核心生成逻辑：创建 Todo + 批量创建 TodoItem
func (s *WorkoutPlanSyncService) buildTodoAndItems(plan *model.WorkoutPlan, date string) error {
	todo := &model.Todo{
		FamilyID:            plan.FamilyID,
		CreatorID:           plan.UserID,
		AssigneeID:          plan.UserID,
		Title:               plan.Name,
		TodoType:            "workout",
		CategoryID:          plan.CategoryID,
		Priority:            plan.Priority,
		PointsPerCompletion: 1,
		SourcePlanID:        plan.ID,
		SourcePlanDate:      date,
	}

	t, err := util.ParseDateTimeOrNow(date + " 12:00:00")
	if err != nil {
		return fmt.Errorf("解析日期失败: %w", err)
	}
	todo.DueDate = &t

	if err := s.todoRepo.CreateTodo(todo, nil); err != nil {
		return fmt.Errorf("创建待办失败: %w", err)
	}

	// 生成子任务
	var items []model.TodoItem
	order := 0

	for _, planItem := range plan.Items {
		generatedSets := workout.BuildSetsForExercise(
			planItem.ExerciseName,
			planItem.Level,
			planItem.Sets,
			planItem.Reps,
			planItem.Unit,
		)

		for _, gs := range generatedSets {
			items = append(items, s.buildItemFromSet(todo.ID, planItem.ExerciseName, gs, order))
			order++
		}
	}

	if len(items) > 0 {
		if err := s.itemRepo.CreateBatch(items); err != nil {
			// TodoItem 创建失败 → 回滚 Todo
			_ = s.todoRepo.DeleteTodo(plan.FamilyID, todo.ID)
			return fmt.Errorf("创建子任务失败: %w", err)
		}
	}

	return nil
}

// buildItemFromSet 把 GeneratedSet 转换为 TodoItem
func (s *WorkoutPlanSyncService) buildItemFromSet(todoID uint, exerciseName string, gs workout.GeneratedSet, order int) model.TodoItem {
	meta := map[string]interface{}{
		"type":     "workout",
		"exercise": exerciseName,
		"level":    gs.Level,
		"sets":     gs.Sets,
		"reps":     gs.Reps,
		"unit":     gs.Unit,
		"modifier": gs.Modifier,
		"isWarmup": gs.IsWarmup,
	}
	metaJSON, _ := json.Marshal(meta)

	modLabel := ""
	switch gs.Modifier {
	case "left":
		modLabel = " (左)"
	case "right":
		modLabel = " (右)"
	}

	unitLabel := "个"
	if gs.Unit == "seconds" {
		unitLabel = "秒"
	}

	// 标题格式：动作名 等级X · 次数单位(侧)
	title := fmt.Sprintf("%s 等级%d · %d%s%s", exerciseName, gs.Level, gs.Reps, unitLabel, modLabel)
	if gs.IsWarmup {
		title = fmt.Sprintf("🔥 %s", title)
	}

	return model.TodoItem{
		TodoID:    todoID,
		Title:     title,
		Metadata:  string(metaJSON),
		SortOrder: order,
	}
}
