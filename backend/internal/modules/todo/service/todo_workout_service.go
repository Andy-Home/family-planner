package service

import (
	"encoding/json"
	"strings"

	"family-planner/backend/internal/model"
	"family-planner/backend/internal/modules/todo/dto"
	workout "family-planner/backend/internal/modules/workout/domain"
	"family-planner/backend/internal/util"

	"gorm.io/gorm"
)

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

	plan, err := s.planRepo.FindByID(todo.FamilyID, todo.SourcePlanID)
	if err != nil {
		return nil, err
	}

	// 1. 把计划基线解析为： [动作名-侧别] -> {Sets, Reps, PlanItemID, Level}
	type BaselineData struct {
		PlanItemID uint
		Level      int
		Sets       int
		Reps       int
	}
	baselineMap := make(map[string]*BaselineData)

	for i := range plan.Items {
		item := &plan.Items[i]
		if workout.IsUnilateral(item.ExerciseName, item.Level) {
			// 单侧动作，基线拆分为左和右
			baselineMap[item.ExerciseName+"-left"] = &BaselineData{item.ID, item.Level, item.Sets, item.Reps}
			baselineMap[item.ExerciseName+"-right"] = &BaselineData{item.ID, item.Level, item.Sets, item.Reps}
		} else {
			// 双侧动作
			baselineMap[item.ExerciseName+"-"] = &BaselineData{item.ID, item.Level, item.Sets, item.Reps}
		}
	}

	// 2. 统计实际执行的数据： [动作名-侧别] -> {Sets, Reps}
	type ActualData struct {
		Sets int
		Reps int
	}
	actualMap := make(map[string]*ActualData)

	for _, item := range items {
		var meta map[string]interface{}
		_ = json.Unmarshal([]byte(item.Metadata), &meta)

		if isWarmup, _ := meta["isWarmup"].(bool); isWarmup {
			continue
		}

		exercise, _ := meta["exercise"].(string)
		modifier, _ := meta["modifier"].(string)
		setsF, _ := meta["sets"].(float64)
		repsF, _ := meta["reps"].(float64)

		key := exercise + "-" + modifier
		if _, exists := actualMap[key]; !exists {
			actualMap[key] = &ActualData{0, int(repsF)}
		}
		actualMap[key].Sets += int(setsF)
		actualMap[key].Reps = int(repsF) // 记录最后一次的 Reps
	}

	// 3. 对比差异
	for key, actual := range actualMap {
		baseline, exists := baselineMap[key]
		if !exists {
			continue
		}

		// 只有组数或次数不同才算差异
		if actual.Sets != baseline.Sets || actual.Reps != baseline.Reps {
			// 提取用于展示的动作名和侧别
			exName := strings.Split(key, "-")[0]
			mod := strings.Split(key, "-")[1]

			displayName := exName
			if mod == "left" {
				displayName += " (左)"
			}
			if mod == "right" {
				displayName += " (右)"
			}

			diffs = append(diffs, dto.PlanItemDiff{
				PlanItemID:   baseline.PlanItemID,
				ExerciseName: displayName, // 展示时带左右标识
				Level:        baseline.Level,
				OldSets:      baseline.Sets,
				NewSets:      actual.Sets,
				OldReps:      baseline.Reps,
				NewReps:      actual.Reps,
			})
		}
	}

	return diffs, nil
}
