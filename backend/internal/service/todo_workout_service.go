package service

import (
	"encoding/json"
	"fmt"

	"family-planner/backend/internal/domain/workout"
	"family-planner/backend/internal/model"
	"family-planner/backend/internal/util"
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
func (s *TodoService) generateWorkoutRecord(familyID uint, todo *model.Todo) error {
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
		level := int(levelF)
		setsCountF, ok := meta["sets"].(float64)
		if !ok {
			continue
		}
		setsCount := int(setsCountF)
		repsF, ok := meta["reps"].(float64)
		if !ok {
			continue
		}
		reps := int(repsF)
		unit, _ := meta["unit"].(string)
		modifier, _ := meta["modifier"].(string)
		exercise, _ := meta["exercise"].(string)

		sets = append(sets, model.WorkoutSet{
			ExerciseName: exercise, Level: level, Sets: setsCount,
			Reps: reps, Unit: unit, Modifier: modifier,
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
		FamilyID: familyID,
		UserID:   todo.AssigneeID,
		Date:     date,
		Note:     "待办自动生成: " + todo.Title,
		Sets:     sets,
	}
	if err := s.workoutRepo.CreateSession(session); err != nil {
		return err
	}

	return s.repo.GetDB().Model(todo).Update("workout_session_id", session.ID).Error
}
