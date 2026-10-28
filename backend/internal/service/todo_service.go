package service

import (
	"encoding/json"
	"errors"
	"fmt"

	"family-planner/backend/internal/dto"
	"family-planner/backend/internal/model"
	"family-planner/backend/internal/service/contract"
	"family-planner/backend/internal/util"
)

type TodoService struct {
	repo            contract.TodoRepository
	userRepo        contract.UserRepository
	pointService    *PointService
	fragmentService *FragmentService
	pendingService  *PendingConsumptionService
	itemRepo        contract.TodoItemRepository
	workoutRepo     contract.WorkoutRepository
}

func NewTodoService(
	repo contract.TodoRepository,
	userRepo contract.UserRepository,
	pointService *PointService,
	fragmentService *FragmentService,
	pendingService *PendingConsumptionService,
	itemRepo contract.TodoItemRepository,
	workoutRepo contract.WorkoutRepository,
) *TodoService {
	return &TodoService{
		repo:            repo,
		userRepo:        userRepo,
		pointService:    pointService,
		fragmentService: fragmentService,
		pendingService:  pendingService,
		itemRepo:        itemRepo,
		workoutRepo:     workoutRepo,
	}
}

type TodoFilter = contract.TodoFilter

// ============ TODO ============

func (s *TodoService) CreateTodo(familyID, creatorID uint, req dto.CreateTodoReq) (*model.Todo, error) {
	// 校验承担人
	assignee, err := s.userRepo.FindByID(req.AssigneeID)
	if err != nil || assignee.FamilyID != familyID {
		return nil, errors.New("承担人无效")
	}

	// 分类处理
	categoryID := req.CategoryID
	if categoryID == 0 {
		defCat, err := s.repo.EnsureDefaultCategory(familyID)
		if err != nil {
			return nil, err
		}
		categoryID = defCat.ID
	}

	// 积分
	points := req.PointsPerCompletion
	if points <= 0 {
		points = 1
	}

	todo := &model.Todo{
		FamilyID:            familyID,
		CreatorID:           creatorID,
		AssigneeID:          req.AssigneeID,
		Title:               req.Title,
		Description:         req.Description,
		CategoryID:          categoryID,
		Priority:            req.Priority,
		DueDate:             req.DueDate,
		Completed:           false,
		PointsPerCompletion: points,
		IsCourseTask:        req.IsCourseTask,
		LinkedCourseID:      req.LinkedCourseID,
		DefaultNote:         req.DefaultNote,
		TodoType:            req.TodoType,
	}

	if err := s.repo.CreateTodo(todo, req.TagIDs); err != nil {
		return nil, err
	}

	var items []model.TodoItem
	if req.TodoType == "workout" {
		// 锻炼类型：前端传了哪些动作名，后端自动生成
		var exercises []string
		for _, it := range req.Items {
			exercises = append(exercises, it.Title)
		}
		items, _ = s.buildWorkoutItems(familyID, req.AssigneeID, exercises)
	} else {
		// 普通类型：直接用前端传的文本子任务
		for i, it := range req.Items {
			items = append(items, model.TodoItem{Title: it.Title, Metadata: it.Metadata, SortOrder: i})
		}
	}

	if len(items) > 0 {
		for i := range items {
			items[i].TodoID = todo.ID
		}
		_ = s.itemRepo.CreateBatch(items)
	}

	return s.repo.FindTodoByID(familyID, todo.ID)
}

func (s *TodoService) ListTodos(familyID, currentUserID uint, f TodoFilter) ([]model.Todo, error) {
	return s.repo.ListTodos(familyID, currentUserID, f)
}

func (s *TodoService) GetTodo(familyID, currentUserID, id uint) (*model.Todo, error) {
	todo, err := s.repo.FindTodoByID(familyID, id)
	if err != nil {
		return nil, errors.New("待办不存在")
	}
	if todo.CreatorID != currentUserID && todo.AssigneeID != currentUserID {
		return nil, errors.New("无权访问该待办")
	}
	if todo.TemplateID > 0 {
		if tpl, err := s.repo.FindTemplateByID(familyID, todo.TemplateID); err == nil {
			todo.Template = tpl
		}
	}
	// 加载子任务
	if items, err := s.itemRepo.ListByTodoID(id); err == nil {
		todo.Items = items
	}
	return todo, nil
}

func (s *TodoService) UpdateTodo(familyID, currentUserID, id uint, req dto.UpdateTodoReq) error {
	todo, err := s.repo.FindTodoByID(familyID, id)
	if err != nil {
		return errors.New("待办不存在")
	}
	if todo.CreatorID != currentUserID && todo.AssigneeID != currentUserID {
		return errors.New("无权编辑该待办")
	}

	// 承担人校验
	if req.AssigneeID != nil {
		assignee, err := s.userRepo.FindByID(*req.AssigneeID)
		if err != nil || assignee.FamilyID != familyID {
			return errors.New("承担人无效")
		}
	}

	// 反射转 map
	fields := util.StructToUpdateMap(req)

	// 删除只属于 TodoTemplate 的字段（todos 表没有这些列）
	delete(fields, "repeat_type")
	delete(fields, "repeat_interval")
	delete(fields, "repeat_days_of_week")
	delete(fields, "repeat_days_of_month")

	// 特殊逻辑 1：CategoryID = 0 归并到默认分类
	if req.CategoryID != nil && *req.CategoryID == 0 {
		defCat, err := s.repo.EnsureDefaultCategory(familyID)
		if err != nil {
			return err
		}
		fields["category_id"] = defCat.ID
	}

	// 特殊逻辑 2：取消课程待办时清空关联字段
	if req.IsCourseTask != nil && !*req.IsCourseTask {
		fields["linked_course_id"] = 0
		fields["default_note"] = ""
	}

	// 更新主表
	if err := s.repo.UpdateFields(id, fields); err != nil {
		return err
	}

	// 更新标签
	if req.TagIDs != nil {
		if err := s.repo.ReplaceTags(id, req.TagIDs); err != nil {
			return err
		}
	}

	//处理子任务的更新
	if req.Items != nil {
		// 1. 删掉旧的所有子任务
		_ = s.itemRepo.DeleteByTodoID(id)

		// 2. 重新生成子任务
		var newItems []model.TodoItem
		if req.TodoType == "workout" {
			// 如果前端传的是动作名，调用生成逻辑
			var exercises []string
			for _, it := range req.Items {
				exercises = append(exercises, it.Title)
			}
			newItems, _ = s.buildWorkoutItems(familyID, todo.AssigneeID, exercises)
		} else {
			// 普通待办直接保存
			for i, it := range req.Items {
				newItems = append(newItems, model.TodoItem{
					Title:     it.Title,
					Metadata:  it.Metadata,
					SortOrder: i,
				})
			}
		}

		// 3. 批量写入
		if len(newItems) > 0 {
			for i := range newItems {
				newItems[i].TodoID = id
			}
			_ = s.itemRepo.CreateBatch(newItems)
		}
	}

	// 同步到模板
	if todo.TemplateID > 0 {
		if err := s.syncToTemplateByReflect(familyID, todo.TemplateID, req); err != nil {
			fmt.Printf("[WARN] 同步模板失败 template=%d: %v\n", todo.TemplateID, err)
		}
	}
	return nil
}

func (s *TodoService) syncToTemplateByReflect(familyID, templateID uint, req dto.UpdateTodoReq) error {
	tpl, err := s.repo.FindTemplateByID(familyID, templateID)
	if err != nil {
		return err
	}

	fields := util.StructToUpdateMap(req)

	// 不同步到模板
	delete(fields, "due_date")

	// 特殊逻辑：取消课程待办
	if req.IsCourseTask != nil && !*req.IsCourseTask {
		fields["linked_course_id"] = 0
		fields["default_note"] = ""
	}

	// 标签 JSON
	if req.TagIDs != nil {
		if len(req.TagIDs) > 0 {
			b, _ := json.Marshal(req.TagIDs)
			fields["tag_ids_json"] = string(b)
		} else {
			fields["tag_ids_json"] = ""
		}
	}

	return s.repo.UpdateTemplateFields(tpl.ID, fields)
}

func (s *TodoService) DeleteTodo(familyID, currentUserID, id uint) error {
	todo, err := s.repo.FindTodoByID(familyID, id)
	if err != nil {
		return errors.New("待办不存在")
	}
	if todo.CreatorID != currentUserID && todo.AssigneeID != currentUserID {
		return errors.New("无权删除该待办")
	}
	if todo.TemplateID > 0 && !todo.Completed {
		remaining, err := s.repo.HasPendingInstance(familyID, todo.TemplateID, todo.ID)
		if err == nil && !remaining {
			_ = s.repo.DeleteTemplate(familyID, todo.TemplateID)
		}
	}
	return s.repo.DeleteTodo(familyID, id)
}

func (s *TodoService) CompleteTodo(familyID, currentUserID, id uint, completed bool) error {
	todo, err := s.repo.FindTodoByID(familyID, id)
	if err != nil {
		return errors.New("待办不存在")
	}
	if todo.CreatorID != currentUserID && todo.AssigneeID != currentUserID {
		return errors.New("无权操作该待办")
	}

	if completed {
		_ = s.repo.AbandonTodo(familyID, id, false)
	}

	if err := s.itemRepo.ToggleAllByTodoID(id, completed); err != nil {
		return err
	}

	wasCompleted := todo.Completed

	if err := s.repo.CompleteTodo(familyID, id, completed); err != nil {
		return err
	}

	if completed && !wasCompleted {
		// 积分
		if !todo.PointsAwarded {
			_ = s.pointService.AwardPoints(familyID, todo)
			_ = s.fragmentService.AwardFragmentsForCompletion(familyID, todo)
			_ = s.repo.MarkPointsAwarded(id)
		}

		// 课程待办 → 待确认记录
		if todo.IsCourseTask && todo.LinkedCourseID > 0 {
			if err := s.pendingService.Create(familyID, currentUserID, todo); err != nil {
				fmt.Printf("[WARN] 创建待确认失败: %v\n", err)
			}
		}

		// 生成下一个
		if todo.TemplateID > 0 && !todo.Abandoned {
			_ = s.generateNextFromTemplate(familyID, todo)
		}

		// 如果是锻炼待办，生成运动记录
		if todo.TodoType == "workout" {
			_ = s.generateWorkoutRecord(familyID, todo)
		}
	}

	if !completed && wasCompleted {
		_ = s.pointService.RevokePoints(familyID, todo)
		_ = s.fragmentService.RevokeFragments(familyID, todo)
		_ = s.repo.ResetPointsAwarded(id)
		if todo.IsCourseTask {
			_ = s.pendingService.DeleteByTodo(todo.ID)
		}
	}

	return nil
}

func (s *TodoService) AbandonTodo(familyID, currentUserID, id uint, abandoned bool) error {
	todo, err := s.repo.FindTodoByID(familyID, id)
	if err != nil {
		return errors.New("待办不存在")
	}
	if todo.CreatorID != currentUserID && todo.AssigneeID != currentUserID {
		return errors.New("无权操作该待办")
	}

	// 状态没有变化则直接返回
	if todo.Abandoned == abandoned {
		return nil
	}

	// 更新状态
	if err := s.repo.AbandonTodo(familyID, id, abandoned); err != nil {
		return err
	}

	// ★ 修复：如果是“标记未上课/放弃”，且属于重复任务，需要推进任务链
	if abandoned && todo.TemplateID > 0 {
		// 触发下一个任务的生成
		_ = s.generateNextFromTemplate(familyID, todo)
	}

	return nil
}

func (s *TodoService) ToggleItem(familyID, userID, todoID, itemID uint) error {
	// 校验主待办归属
	todo, err := s.repo.FindTodoByID(familyID, todoID)
	if err != nil {
		return err
	}

	// 切换子任务
	item, err := s.itemRepo.FindByID(itemID)
	if err != nil || item.TodoID != todoID {
		return errors.New("子任务不存在")
	}

	newStatus := !item.Completed
	if err := s.itemRepo.ToggleComplete(itemID, newStatus); err != nil {
		return err
	}

	// ★ 联动逻辑：检查是否全部完成
	if newStatus {
		allDone, _ := s.itemRepo.CheckAllCompleted(todoID)
		if allDone && !todo.Completed {
			// 自动触发主待办完成
			// 复用 CompleteTodo 逻辑，注意要防止无限递归（这里传 true）
			return s.CompleteTodo(familyID, userID, todoID, true)
		}
	} else {
		// 如果取消了一个子任务，且主待办是已完成的，需要把主待办回退
		if todo.Completed {
			return s.CompleteTodo(familyID, userID, todoID, false)
		}
	}
	return nil
}

func (s *TodoService) UpdateItem(familyID, userID, todoID, itemID uint, title, metadata string) error {
	// 校验归属
	_, err := s.repo.FindTodoByID(familyID, todoID)
	if err != nil {
		return errors.New("待办不存在")
	}

	item, err := s.itemRepo.FindByID(itemID)
	if err != nil || item.TodoID != todoID {
		return errors.New("子任务不存在")
	}

	if title != "" {
		item.Title = title
	}
	if metadata != "" {
		item.Metadata = metadata
	}

	return s.itemRepo.Update(item)
}
