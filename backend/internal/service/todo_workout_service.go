package service

import (
	"encoding/json"
	"fmt"

	"family-planner/backend/internal/domain/workout"
	"family-planner/backend/internal/dto"
	"family-planner/backend/internal/model"
	"family-planner/backend/internal/util"

	"gorm.io/gorm"
)

// buildWorkoutItems 根据动作列表和历史最高等级，生成子任务列表
func (s *TodoService) buildWorkoutItems(familyID, assigneeID uint, exercises []string) ([]model.TodoItem, error) {
	// 查历史最高等级（作为兜底）
	maxLevels, _ := s.workoutRepo.GetMaxLevels(familyID, assigneeID, false)

	var items []model.TodoItem
	sortOrder := 0

	for _, exerciseName := range exercises {
		// ★ 核心：先尝试获取上一次训练记录
		lastSets, err := s.workoutRepo.FindLastSetsByExercise(familyID, assigneeID, exerciseName)

		if err == nil && len(lastSets) > 0 {
			// 如果查到了上一次的记录，直接沿用
			for _, set := range lastSets {
				items = append(items, createWorkoutItemFromSet(exerciseName, set, sortOrder))
				sortOrder++
			}
			continue // 处理下一个动作
		}

		// ============ 兜底逻辑：如果没有历史记录，按算法生成 ============
		maxLevel := maxLevels[exerciseName]
		if maxLevel == 0 {
			maxLevel = 1
		}

		// 生成热身组 (N-2, N-1)
		levels := []int{maxLevel - 2, maxLevel - 1}
		for _, lv := range levels {
			if lv < 1 {
				continue
			}
			std, units := workout.GetMediumStandard(exerciseName, lv)
			if workout.IsUnilateral(exerciseName, lv) {
				items = append(items, createWorkoutItem(exerciseName, lv, 1, std, units, "left", sortOrder))
				items = append(items, createWorkoutItem(exerciseName, lv, 1, std, units, "right", sortOrder+1))
				sortOrder += 2
			} else {
				items = append(items, createWorkoutItem(exerciseName, lv, 1, std, units, "", sortOrder))
				sortOrder++
			}
		}

		// 生成正式组 (最高等级)
		std, units := workout.GetMediumStandard(exerciseName, maxLevel)
		if workout.IsUnilateral(exerciseName, maxLevel) {
			items = append(items, createWorkoutItem(exerciseName, maxLevel, 1, std, units, "left", sortOrder))
			items = append(items, createWorkoutItem(exerciseName, maxLevel, 1, std, units, "right", sortOrder+1))
			sortOrder += 2
		} else {
			items = append(items, createWorkoutItem(exerciseName, maxLevel, 1, std, units, "", sortOrder))
			sortOrder++
		}
	}

	return items, nil
}

// ★ 新增辅助函数：把上一次的 WorkoutSet 转换为 TodoItem
func createWorkoutItemFromSet(exerciseName string, set model.WorkoutSet, order int) model.TodoItem {
	meta := map[string]interface{}{
		"type":     "workout",
		"exercise": exerciseName,
		"level":    set.Level,
		"sets":     set.Sets,
		"reps":     set.Reps,
		"unit":     set.Unit,
		"modifier": set.Modifier,
	}
	metaJSON, _ := json.Marshal(meta)

	var modLabel string
	switch set.Modifier {
	case "left":
		modLabel = " 左"
	case "right":
		modLabel = " 右"
	}

	title := fmt.Sprintf("%s (%d) %d组×%d%s", exerciseName, set.Level, set.Sets, set.Reps, modLabel)

	return model.TodoItem{
		Title:     title,
		Metadata:  string(metaJSON),
		SortOrder: order,
	}
}

func createWorkoutItem(ex string, level, sets, reps int, unit, modifier string, order int) model.TodoItem {
	meta := map[string]interface{}{
		"type":     "workout",
		"exercise": ex,
		"level":    level,
		"sets":     sets,
		"reps":     reps,
		"unit":     unit,
		"modifier": modifier,
	}
	metaJSON, _ := json.Marshal(meta)

	title := fmt.Sprintf("%s (%d) %d组×%d", ex, level, sets, reps)
	if modifier == "left" {
		title += " 左"
	}
	if modifier == "right" {
		title += " 右"
	}

	return model.TodoItem{
		Title:     title,
		Metadata:  string(metaJSON),
		SortOrder: order,
	}
}

// 提取子任务中的锻炼数据生成运动记录
func (s *TodoService) generateWorkoutRecordTx(tx *gorm.DB, familyID uint, todo *model.Todo, sourceType string, sourceID uint) error {
	// tx 为 nil 时，退化为非事务模式（用于单元测试）
	if tx == nil {
		tx = s.repo.GetDB()
		if tx == nil {
			// 测试环境，跳过记录生成
			return nil
		}
	}

	items, err := s.itemRepo.ListByTodoID(todo.ID)
	if err != nil || len(items) == 0 {
		return nil
	}

	var sets []model.WorkoutSet
	for _, item := range items {
		if item.Metadata == "" {
			continue
		}
		var meta map[string]interface{}
		if err := json.Unmarshal([]byte(item.Metadata), &meta); err != nil {
			continue
		}
		if meta["type"] != "workout" {
			continue
		}

		levelF, ok := meta["level"].(float64)
		if !ok {
			continue
		}
		setsF, ok := meta["sets"].(float64)
		if !ok {
			continue
		}
		repsF, ok := meta["reps"].(float64)
		if !ok {
			continue
		}
		level := int(levelF)
		setsCount := int(setsF)
		reps := int(repsF)
		unit, _ := meta["unit"].(string)
		modifier, _ := meta["modifier"].(string)
		exercise, _ := meta["exercise"].(string)
		isWarmup, _ := meta["isWarmup"].(bool)

		sets = append(sets, model.WorkoutSet{
			ExerciseName: exercise, Level: level, Sets: setsCount,
			Reps: reps, Unit: unit, Modifier: modifier, IsWarmup: isWarmup,
		})
	}

	if len(sets) == 0 {
		return nil
	}

	date := util.Now()
	if todo.CompletedAt != nil {
		date = *todo.CompletedAt
	}

	session := &model.WorkoutSession{
		FamilyID:   familyID,
		UserID:     todo.AssigneeID,
		Date:       date,
		Note:       "待办自动生成: " + todo.Title,
		SourceType: sourceType,
		SourceID:   sourceID,
		Sets:       sets,
	}
	if err := tx.Create(session).Error; err != nil {
		return err
	}

	return tx.Model(todo).Update("workout_session_id", session.ID).Error
}

// GetWorkoutCompletePreview 获取完成差异预览（供用户直接点“完成”按钮时调用）
func (s *TodoService) GetWorkoutCompletePreview(familyID, todoID uint) (*dto.CompletePreviewResp, error) {
	todo, err := s.repo.FindTodoByID(familyID, todoID)
	if err != nil {
		return nil, err
	}
	if todo.TodoType != "workout" || todo.SourcePlanID == 0 {
		// 不是计划生成的待办，无需比对差异
		return &dto.CompletePreviewResp{NeedConfirm: false}, nil
	}

	// 加载子任务
	items, err := s.itemRepo.ListByTodoID(todoID)
	if err != nil {
		return nil, err
	}

	// 计算差异
	diffs, err := s.calcWorkoutDiff(todo, items)
	if err != nil {
		return nil, err
	}

	return &dto.CompletePreviewResp{
		NeedConfirm: len(diffs) > 0,
		Diff:        diffs,
	}, nil
}

// calcWorkoutDiff 核心差异算法
func (s *TodoService) calcWorkoutDiff(todo *model.Todo, items []model.TodoItem) ([]dto.PlanItemDiff, error) {
	var diffs []dto.PlanItemDiff

	// 1. 查询计划原配置
	plan, err := s.planRepo.FindByID(todo.FamilyID, todo.SourcePlanID)
	if err != nil {
		return nil, err
	}

	// 建立动作映射：ActionName -> PlanItem
	planItemMap := make(map[string]*model.WorkoutPlanItem)
	for i := range plan.Items {
		planItemMap[plan.Items[i].ExerciseName] = &plan.Items[i]
	}

	// 2. 遍历子任务，只对比正式组（IsWarmup == false）
	for _, item := range items {
		var meta map[string]interface{}
		_ = json.Unmarshal([]byte(item.Metadata), &meta)

		// 跳过热身组
		if isWarmup, _ := meta["isWarmup"].(bool); isWarmup {
			continue
		}

		exercise, _ := meta["exercise"].(string)
		setsF, ok := meta["sets"].(float64)
		if !ok {
			continue
		}
		repsF, ok := meta["reps"].(float64)
		if !ok {
			continue
		}
		sets := int(setsF)
		reps := int(repsF)

		planItem, exists := planItemMap[exercise]
		if !exists {
			continue // 动作已被删除，忽略
		}

		if sets != planItem.Sets || reps != planItem.Reps {
			diffs = append(diffs, dto.PlanItemDiff{
				PlanItemID:   planItem.ID,
				ExerciseName: exercise,
				Level:        planItem.Level,
				OldSets:      planItem.Sets,
				NewSets:      sets,
				OldReps:      planItem.Reps,
				NewReps:      reps,
			})
		}
	}

	return diffs, nil
}
