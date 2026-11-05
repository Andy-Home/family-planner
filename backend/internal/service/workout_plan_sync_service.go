package service

import (
	"encoding/json"
	"fmt"
	"time"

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
		// 1. 热身组生成
		if planItem.Level >= 2 {
			items = append(items, s.buildItem(plan.UserID, todo.ID, planItem, planItem.Level-1, true, order))
			order++
		}
		if planItem.Level >= 3 {
			items = append(items, s.buildItem(plan.UserID, todo.ID, planItem, planItem.Level-2, true, order))
			order++
		}

		// 2. 正式组生成
		items = append(items, s.buildItem(plan.UserID, todo.ID, planItem, planItem.Level, false, order))
		order++
	}

	return s.itemRepo.CreateBatch(items)
}

// buildItem 辅助构建子任务
func (s *WorkoutPlanSyncService) buildItem(userID, todoID uint, planItem model.WorkoutPlanItem, level int, isWarmup bool, order int) model.TodoItem {
	reps := planItem.Reps
	unit := planItem.Unit

	// 如果热身，查最近一次记录
	if isWarmup {
		lastSets, _ := s.workoutRepo.FindLastSetsByExercise(planItem.FamilyID, userID, planItem.ExerciseName)
		for _, ls := range lastSets {
			if ls.Level == level {
				reps = ls.Reps
				unit = ls.Unit
				break
			}
		}
	}

	meta := map[string]interface{}{
		"type":     "workout",
		"exercise": planItem.ExerciseName,
		"level":    level,
		"sets":     planItem.Sets,
		"reps":     reps,
		"unit":     unit,
		"modifier": planItem.Modifier,
		"isWarmup": isWarmup,
	}
	metaJSON, _ := json.Marshal(meta)

	modLabel := ""
	switch planItem.Modifier {
	case "left":
		modLabel = " 左"
	case "right":
		modLabel = " 右"
	}

	title := fmt.Sprintf("%s (%d) %d组×%d", planItem.ExerciseName, level, planItem.Sets, reps)
	if isWarmup {
		title = fmt.Sprintf("🔥 %s", title)
	}

	return model.TodoItem{
		TodoID:    todoID,
		Title:     title + modLabel,
		Metadata:  string(metaJSON),
		SortOrder: order,
	}
}
