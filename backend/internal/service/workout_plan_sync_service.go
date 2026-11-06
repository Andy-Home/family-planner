package service

import (
	"encoding/json"
	"fmt"
	"time"

	"family-planner/backend/internal/domain/workout"
	"family-planner/backend/internal/model"
	"family-planner/backend/internal/service/contract"
	"family-planner/backend/internal/util"
)

type WorkoutPlanSyncService struct {
	planRepo    contract.WorkoutPlanRepository
	todoRepo    contract.TodoRepository
	itemRepo    contract.TodoItemRepository
	workoutRepo contract.WorkoutRepository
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
	}
}

// SyncTodos 供定时任务调用，处理所有有效计划
func (s *WorkoutPlanSyncService) SyncTodos(familyID uint) ([]string, []string) {
	plans, _ := s.planRepo.FindByUser(familyID, 0, false)

	today := time.Now().Format("2006-01-02")
	var success []string
	var failed []string

	for i := range plans {
		plan := &plans[i] // ⬅️ 修复：取地址，因为 shouldGenerateToday 接收指针
		if !s.shouldGenerateToday(plan, time.Now()) {
			continue
		}
		err := s.generateForPlan(plan, today)
		if err != nil {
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

	exists, _ := s.todoRepo.ExistsBySource(familyID, planID, date)
	if exists {
		return fmt.Errorf("该日期的待办已存在，无需重复生成")
	}

	return s.generateForPlan(plan, date)
}

// RegenerateToday 重新生成今天
func (s *WorkoutPlanSyncService) RegenerateToday(familyID, planID uint) error {
	plan, err := s.planRepo.FindByID(familyID, planID)
	if err != nil {
		return err
	}

	today := time.Now().Format("2006-01-02")

	exists, _ := s.todoRepo.ExistsBySource(familyID, planID, today)
	if exists {
		// 这里简化：只要存在，就当作误操作，先删除未完成的，再重建
		_ = s.todoRepo.DeleteUncompletedBySource(familyID, planID)
	}

	return s.generateForPlan(plan, today)
}

// shouldGenerateToday 判断今天是否应该生成（基于频率）
func (s *WorkoutPlanSyncService) shouldGenerateToday(_ *model.WorkoutPlan, _ time.Time) bool {
	// 简化版：如果你希望每天生成，直接返回 true。
	// 如果实现了 every:N 等频率逻辑，在这里判断即可。
	return true
}

// generateForPlan 核心生成逻辑
func (s *WorkoutPlanSyncService) generateForPlan(plan *model.WorkoutPlan, date string) error {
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

	// ⬅️ 修复：ParseDateTimeOrNow 返回两个值
	t, err := util.ParseDateTimeOrNow(date + " 12:00:00")
	if err != nil {
		return err
	}
	todo.DueDate = &t

	if err := s.todoRepo.CreateTodo(todo, nil); err != nil {
		return err
	}

	var items []model.TodoItem
	order := 0

	for _, planItem := range plan.Items {
		// ⬇️ 调用抽离出的公共逻辑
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

	return s.itemRepo.CreateBatch(items)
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
