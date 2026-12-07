package service

import (
	"errors"
	"fmt"

	"family-planner/backend/internal/model"
	"family-planner/backend/internal/modules/workout/dto"
	"family-planner/backend/internal/shared/contract"
)

type WorkoutPlanService struct {
	repo     contract.WorkoutPlanRepository
	todoRepo contract.TodoRepository // 用于删除未完成待办
}

func NewWorkoutPlanService(repo contract.WorkoutPlanRepository, todoRepo contract.TodoRepository) *WorkoutPlanService {
	return &WorkoutPlanService{repo: repo, todoRepo: todoRepo}
}

// Create 创建计划，同时批量插入动作
func (s *WorkoutPlanService) Create(familyID, userID uint, req dto.CreateWorkoutPlanReq) (*model.WorkoutPlan, error) {
	plan := &model.WorkoutPlan{
		FamilyID:   familyID,
		UserID:     userID,
		Name:       req.Name,
		Frequency:  req.Frequency,
		CategoryID: req.CategoryID,
		Priority:   req.Priority,
		Active:     true,
	}

	// 事务里创建 plan + items
	// 注意：这里需要 repo 提供事务能力。为了简化，暂时不做事务，分两步走
	if err := s.repo.Create(plan); err != nil {
		return nil, err
	}

	for i, itemReq := range req.Items {
		item := &model.WorkoutPlanItem{
			PlanID:       plan.ID,
			FamilyID:     familyID,
			ExerciseName: itemReq.ExerciseName,
			Level:        itemReq.Level,
			Sets:         itemReq.Sets,
			Reps:         itemReq.Reps,
			Unit:         itemReq.Unit,
			Modifier:     itemReq.Modifier,
			SortOrder:    i,
		}
		if err := s.repo.CreateItem(item); err != nil {
			return nil, err
		}
		plan.Items = append(plan.Items, *item)
	}

	return plan, nil
}

func (s *WorkoutPlanService) List(familyID, userID uint, includeInactive bool) ([]model.WorkoutPlan, error) {
	return s.repo.FindByUser(familyID, userID, includeInactive)
}

func (s *WorkoutPlanService) Get(familyID, id uint) (*model.WorkoutPlan, error) {
	return s.repo.FindByID(familyID, id)
}

// Update 差量更新动作 + 删除未完成待办
func (s *WorkoutPlanService) Update(familyID, id uint, req dto.UpdateWorkoutPlanReq) error {
	plan, err := s.repo.FindByID(familyID, id)
	if err != nil {
		return errors.New("计划不存在")
	}

	// 更新基础字段
	plan.Name = req.Name
	plan.Frequency = req.Frequency
	plan.CategoryID = req.CategoryID
	plan.Priority = req.Priority
	plan.Active = req.Active
	if err := s.repo.Update(plan); err != nil {
		return err
	}

	// 差量更新动作
	keepIDs := make([]uint, 0)
	for i, itemReq := range req.Items {
		if itemReq.ID > 0 {
			// 更新已有
			item, err := s.findItem(familyID, id, itemReq.ID)
			if err != nil {
				return fmt.Errorf("动作 %d 不存在", itemReq.ID)
			}
			item.ExerciseName = itemReq.ExerciseName
			item.Level = itemReq.Level
			item.Sets = itemReq.Sets
			item.Reps = itemReq.Reps
			item.Unit = itemReq.Unit
			item.Modifier = itemReq.Modifier
			item.SortOrder = i
			if err := s.repo.UpdateItem(item); err != nil {
				return err
			}
			keepIDs = append(keepIDs, item.ID)
		} else {
			// 新增
			newItem := &model.WorkoutPlanItem{
				PlanID:       id,
				FamilyID:     familyID,
				ExerciseName: itemReq.ExerciseName,
				Level:        itemReq.Level,
				Sets:         itemReq.Sets,
				Reps:         itemReq.Reps,
				Unit:         itemReq.Unit,
				Modifier:     itemReq.Modifier,
				SortOrder:    i,
			}
			if err := s.repo.CreateItem(newItem); err != nil {
				return err
			}
			keepIDs = append(keepIDs, newItem.ID)
		}
	}

	// 软删不在新列表里的动作
	if err := s.repo.SoftDeleteItemsNotIn(familyID, id, keepIDs); err != nil {
		return err
	}

	// 删除该计划下所有未完成待办（硬删）
	if err := s.deleteUncompletedTodos(familyID, id); err != nil {
		return err
	}

	return nil
}

// 辅助：查找计划下的动作
func (s *WorkoutPlanService) findItem(_, planID, itemID uint) (*model.WorkoutPlanItem, error) {
	items, err := s.repo.FindItemsByPlan(planID)
	if err != nil {
		return nil, err
	}
	for _, it := range items {
		if it.ID == itemID {
			return &it, nil
		}
	}
	return nil, errors.New("not found")
}

// deleteUncompletedTodos 删除该计划下所有未完成待办（硬删）
func (s *WorkoutPlanService) deleteUncompletedTodos(familyID, planID uint) error {
	// 用 TodoRepository 的方法去删。
	// 这里可能需要新增一个方法，或者直接用 todoRepo.GetDB() 做
	// 为了简化，暂时用原生 SQL（如果 contract 里没有提供）
	if db := s.todoRepo.GetDB(); db != nil {
		return db.Where("family_id = ? AND source_plan_id = ? AND completed = ? AND abandoned = ?",
			familyID, planID, false, false).Delete(&model.Todo{}).Error
	}
	return nil
}

func (s *WorkoutPlanService) Delete(familyID, id uint) error {
	// 先删未完成待办
	if err := s.deleteUncompletedTodos(familyID, id); err != nil {
		return err
	}
	// 软删计划
	return s.repo.SoftDelete(familyID, id)
}
