package service

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"
	"time"

	"family-planner/backend/internal/model"
	"family-planner/backend/internal/repository"
	"family-planner/backend/internal/util"
)

type TodoService struct {
	repo            *repository.TodoRepo
	userRepo        *repository.UserRepo
	pointService    *PointService
	fragmentService *FragmentService
	pendingService  *PendingConsumptionService
	itemRepo        *repository.TodoItemRepo
	workoutRepo     *repository.WorkoutRepo
}

func NewTodoService(
	repo *repository.TodoRepo,
	userRepo *repository.UserRepo,
	pointService *PointService,
	fragmentService *FragmentService,
	pendingService *PendingConsumptionService,
	itemRepo *repository.TodoItemRepo,
	workoutRepo *repository.WorkoutRepo,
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

// ============ DTO ============

type CategoryReq struct {
	Name      string `json:"Name" binding:"required"`
	Color     string `json:"Color"`
	Icon      string `json:"Icon"`
	SortOrder int    `json:"SortOrder"`
}

type TagReq struct {
	Name  string `json:"Name" binding:"required"`
	Color string `json:"Color"`
}

type ItemReq struct {
	Title    string `json:"Title" binding:"required"`
	Metadata string `json:"Metadata"`
}

type CreateTodoReq struct {
	Title               string     `json:"Title" binding:"required"`
	Description         string     `json:"Description"`
	CategoryID          uint       `json:"CategoryID"`
	Priority            int        `json:"Priority"`
	DueDate             *time.Time `json:"DueDate"`
	AssigneeID          uint       `json:"AssigneeID" binding:"required"`
	TagIDs              []uint     `json:"TagIDs"`
	PointsPerCompletion int        `json:"PointsPerCompletion"`
	IsCourseTask        bool       `json:"IsCourseTask"`
	LinkedCourseID      uint       `json:"LinkedCourseID"`
	DefaultNote         string     `json:"DefaultNote"`
	TodoType            string     `json:"TodoType"` // normal / workout
	Items               []ItemReq  `json:"Items"`    // 普通任务可传自定义子任务
}

type UpdateTodoReq struct {
	Title               *string    `json:"Title"`
	Description         *string    `json:"Description"`
	CategoryID          *uint      `json:"CategoryID"`
	Priority            *int       `json:"Priority"`
	DueDate             *time.Time `json:"DueDate"`
	AssigneeID          *uint      `json:"AssigneeID"`
	TagIDs              []uint     `json:"TagIDs"`
	RepeatType          *string    `json:"RepeatType"`
	RepeatInterval      *int       `json:"RepeatInterval"`
	RepeatDaysOfWeek    *string    `json:"RepeatDaysOfWeek"`
	RepeatDaysOfMonth   *string    `json:"RepeatDaysOfMonth"`
	PointsPerCompletion *int       `json:"PointsPerCompletion"`
	IsCourseTask        *bool      `json:"IsCourseTask"`
	LinkedCourseID      *uint      `json:"LinkedCourseID"`
	DefaultNote         *string    `json:"DefaultNote"`
	TodoType            string     `json:"TodoType"`
	Items               []ItemReq  `json:"Items"` // 新增：前端传来的子任务列表
}

type CreateTemplateReq struct {
	Title               string     `json:"Title" binding:"required"`
	Description         string     `json:"Description"`
	CategoryID          uint       `json:"CategoryID"`
	Priority            int        `json:"Priority"`
	AssigneeID          uint       `json:"AssigneeID" binding:"required"`
	TagIDs              []uint     `json:"TagIDs"`
	RepeatType          string     `json:"RepeatType" binding:"required"`
	RepeatInterval      int        `json:"RepeatInterval"`
	RepeatDaysOfWeek    string     `json:"RepeatDaysOfWeek"`
	RepeatDaysOfMonth   string     `json:"RepeatDaysOfMonth"`
	StartDate           *time.Time `json:"StartDate"`
	PointsPerCompletion int        `json:"PointsPerCompletion"`
	IsCourseTask        bool       `json:"IsCourseTask"`
	LinkedCourseID      uint       `json:"LinkedCourseID"`
	DefaultNote         string     `json:"DefaultNote"`
	TodoType            string     `json:"TodoType"`  // normal / workout
	Exercises           []string   `json:"Exercises"` // 锻炼模板用：只传动作名
}

type UpdateTemplateReq struct {
	Title               *string `json:"Title"`
	Description         *string `json:"Description"`
	CategoryID          *uint   `json:"CategoryID"`
	Priority            *int    `json:"Priority"`
	AssigneeID          *uint   `json:"AssigneeID"`
	TagIDs              []uint  `json:"TagIDs"`
	RepeatType          *string `json:"RepeatType"`
	RepeatInterval      *int    `json:"RepeatInterval"`
	RepeatDaysOfWeek    *string `json:"RepeatDaysOfWeek"`
	RepeatDaysOfMonth   *string `json:"RepeatDaysOfMonth"`
	Active              *bool   `json:"Active"`
	PointsPerCompletion *int    `json:"PointsPerCompletion"`
	IsCourseTask        *bool   `json:"IsCourseTask"`
	LinkedCourseID      *uint   `json:"LinkedCourseID"`
	DefaultNote         *string `json:"DefaultNote"`
}

type TodoFilter = repository.TodoFilter

// ============ 分类 ============

func (s *TodoService) CreateCategory(familyID uint, req CategoryReq) (*model.TodoCategory, error) {
	cat := &model.TodoCategory{
		FamilyID:  familyID,
		Name:      req.Name,
		Color:     req.Color,
		Icon:      req.Icon,
		SortOrder: req.SortOrder,
	}
	if err := s.repo.CreateCategory(cat); err != nil {
		return nil, err
	}
	return cat, nil
}

func (s *TodoService) ListCategories(familyID uint) ([]model.TodoCategory, error) {
	return s.repo.ListCategories(familyID)
}

func (s *TodoService) UpdateCategory(familyID, id uint, req CategoryReq) error {
	cat, err := s.repo.FindCategoryByID(familyID, id)
	if err != nil {
		return errors.New("分类不存在")
	}
	cat.Name = req.Name
	cat.Color = req.Color
	cat.Icon = req.Icon
	cat.SortOrder = req.SortOrder
	return s.repo.UpdateCategory(cat)
}

func (s *TodoService) DeleteCategory(familyID, id uint) error {
	cat, err := s.repo.FindCategoryByID(familyID, id)
	if err != nil {
		return errors.New("分类不存在")
	}
	if cat.IsDefault {
		return errors.New("默认分类不能删除")
	}
	return s.repo.DeleteCategory(familyID, id)
}

// ============ 标签 ============

func (s *TodoService) CreateTag(familyID uint, name, color string) (*model.TodoTag, error) {
	tag := &model.TodoTag{FamilyID: familyID, Name: name, Color: color}
	if err := s.repo.CreateTag(tag); err != nil {
		return nil, err
	}
	return tag, nil
}

func (s *TodoService) UpdateTag(familyID, id uint, name, color string) (*model.TodoTag, error) {
	tag, err := s.repo.FindTagByID(familyID, id)
	if err != nil {
		return nil, errors.New("标签不存在")
	}
	tag.Name = name
	tag.Color = color
	if err := s.repo.UpdateTag(tag); err != nil {
		return nil, err
	}
	return tag, nil
}

func (s *TodoService) ListTags(familyID uint) ([]model.TodoTag, error) {
	return s.repo.ListTags(familyID)
}

func (s *TodoService) DeleteTag(familyID, id uint) error {
	return s.repo.DeleteTag(familyID, id)
}

// ============ TODO ============

func (s *TodoService) CreateTodo(familyID, creatorID uint, req CreateTodoReq) (*model.Todo, error) {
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

func (s *TodoService) UpdateTodo(familyID, currentUserID, id uint, req UpdateTodoReq) error {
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

func (s *TodoService) syncToTemplateByReflect(familyID, templateID uint, req UpdateTodoReq) error {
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

// ============ 模板 ============

func (s *TodoService) CreateTemplate(familyID, creatorID uint, req CreateTemplateReq) (*model.TodoTemplate, *model.Todo, error) {
	assignee, err := s.userRepo.FindByID(req.AssigneeID)
	if err != nil || assignee.FamilyID != familyID {
		return nil, nil, errors.New("承担人无效")
	}

	categoryID := req.CategoryID
	if categoryID == 0 {
		defCat, err := s.repo.EnsureDefaultCategory(familyID)
		if err != nil {
			return nil, nil, err
		}
		categoryID = defCat.ID
	}

	var tagJSON string
	if len(req.TagIDs) > 0 {
		b, _ := json.Marshal(req.TagIDs)
		tagJSON = string(b)
	}

	points := req.PointsPerCompletion
	if points <= 0 {
		points = 1
	}

	var itemTemplateJSON string
	if req.TodoType == "workout" && len(req.Exercises) > 0 {
		b, _ := json.Marshal(req.Exercises)
		itemTemplateJSON = string(b)
	}

	tpl := &model.TodoTemplate{
		FamilyID:            familyID,
		CreatorID:           creatorID,
		AssigneeID:          req.AssigneeID,
		Title:               req.Title,
		Description:         req.Description,
		CategoryID:          categoryID,
		Priority:            req.Priority,
		RepeatType:          req.RepeatType,
		RepeatInterval:      req.RepeatInterval,
		RepeatDaysOfWeek:    req.RepeatDaysOfWeek,
		RepeatDaysOfMonth:   req.RepeatDaysOfMonth,
		TagIDsJSON:          tagJSON,
		Active:              true,
		PointsPerCompletion: points,
		IsCourseTask:        req.IsCourseTask,
		LinkedCourseID:      req.LinkedCourseID,
		DefaultNote:         req.DefaultNote,
		TodoType:            req.TodoType,
		ItemTemplate:        itemTemplateJSON,
	}
	if err := s.repo.CreateTemplate(tpl); err != nil {
		return nil, nil, err
	}

	// 生成第一个实例
	firstDue := req.StartDate
	if firstDue == nil {
		now := util.Now()
		firstDue = &now
	}
	if req.RepeatType != "" && req.RepeatType != "none" {
		if adjusted := calculateFirstDueDate(*firstDue, req.RepeatType, req.RepeatInterval, req.RepeatDaysOfWeek, req.RepeatDaysOfMonth); adjusted != nil {
			firstDue = adjusted
		}
	}

	todo := &model.Todo{
		FamilyID:            familyID,
		TemplateID:          tpl.ID,
		CreatorID:           creatorID,
		AssigneeID:          req.AssigneeID,
		Title:               req.Title,
		Description:         req.Description,
		CategoryID:          categoryID,
		Priority:            req.Priority,
		DueDate:             firstDue,
		Completed:           false,
		PointsPerCompletion: points,
		IsCourseTask:        req.IsCourseTask,
		LinkedCourseID:      req.LinkedCourseID,
		DefaultNote:         req.DefaultNote,
		TodoType:            req.TodoType,
	}
	if err := s.repo.CreateTodo(todo, req.TagIDs); err != nil {
		return nil, nil, err
	}

	// 生成实例的子任务
	var items []model.TodoItem
	if req.TodoType == "workout" {
		items, _ = s.buildWorkoutItems(familyID, req.AssigneeID, req.Exercises)
	} else {
		// 普通重复任务通常没有子任务，除非后续扩展
	}

	if len(items) > 0 {
		for i := range items {
			items[i].TodoID = todo.ID
		}
		_ = s.itemRepo.CreateBatch(items)
	}

	created, _ := s.repo.FindTodoByID(familyID, todo.ID)
	return tpl, created, nil
}

func (s *TodoService) ListTemplates(familyID uint) ([]model.TodoTemplate, error) {
	return s.repo.ListTemplates(familyID)
}

func (s *TodoService) UpdateTemplate(familyID, id uint, req UpdateTemplateReq) error {
	tpl, err := s.repo.FindTemplateByID(familyID, id)
	if err != nil {
		return errors.New("模板不存在")
	}
	if req.AssigneeID != nil {
		assignee, err := s.userRepo.FindByID(*req.AssigneeID)
		if err != nil || assignee.FamilyID != familyID {
			return errors.New("承担人无效")
		}
	}

	fields := util.StructToUpdateMap(req)

	if req.CategoryID != nil && *req.CategoryID == 0 {
		defCat, err := s.repo.EnsureDefaultCategory(familyID)
		if err != nil {
			return err
		}
		fields["category_id"] = defCat.ID
	}
	if req.IsCourseTask != nil && !*req.IsCourseTask {
		fields["linked_course_id"] = 0
		fields["default_note"] = ""
	}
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

func (s *TodoService) DeleteTemplate(familyID, id uint) error {
	return s.repo.DeleteTemplate(familyID, id)
}

// ============ 内部 ============

// ============ 内部核心：根据动作生成锻炼项 ============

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
			std, units := util.GetMediumStandard(exerciseName, lv)
			if util.IsUnilateral(exerciseName, lv) {
				items = append(items, createWorkoutItem(exerciseName, lv, 1, std, units, "left", sortOrder))
				items = append(items, createWorkoutItem(exerciseName, lv, 1, std, units, "right", sortOrder+1))
				sortOrder += 2
			} else {
				items = append(items, createWorkoutItem(exerciseName, lv, 1, std, units, "", sortOrder))
				sortOrder++
			}
		}

		// 生成正式组 (最高等级)
		std, units := util.GetMediumStandard(exerciseName, maxLevel)
		if util.IsUnilateral(exerciseName, maxLevel) {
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

		level := int(meta["level"].(float64))
		setsCount := int(meta["sets"].(float64))
		reps := int(meta["reps"].(float64))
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

func (s *TodoService) generateNextFromTemplate(familyID uint, currentTodo *model.Todo) error {
	tpl, err := s.repo.FindTemplateByID(familyID, currentTodo.TemplateID)
	if err != nil || !tpl.Active {
		return nil
	}

	hasPending, _ := s.repo.HasPendingInstance(familyID, currentTodo.TemplateID, currentTodo.ID)
	if hasPending {
		return nil
	}

	nextDue := calculateNextDueDate(currentTodo.DueDate, tpl.RepeatType, tpl.RepeatInterval, tpl.RepeatDaysOfWeek, tpl.RepeatDaysOfMonth)
	if nextDue == nil {
		return nil
	}

	var tagIDs []uint
	if tpl.TagIDsJSON != "" {
		_ = json.Unmarshal([]byte(tpl.TagIDsJSON), &tagIDs)
	}

	newTodo := &model.Todo{
		FamilyID:            familyID,
		TemplateID:          tpl.ID,
		CreatorID:           tpl.CreatorID,
		AssigneeID:          tpl.AssigneeID,
		Title:               tpl.Title,
		Description:         tpl.Description,
		CategoryID:          tpl.CategoryID,
		Priority:            tpl.Priority,
		DueDate:             nextDue,
		Completed:           false,
		PointsPerCompletion: tpl.PointsPerCompletion,
		IsCourseTask:        tpl.IsCourseTask,
		LinkedCourseID:      tpl.LinkedCourseID,
		DefaultNote:         tpl.DefaultNote,
		TodoType:            tpl.TodoType,
	}
	if err := s.repo.CreateTodo(newTodo, tagIDs); err != nil {
		return err
	}

	// 如果是锻炼模板，解析动作并重新生成
	if tpl.TodoType == "workout" && tpl.ItemTemplate != "" {
		var exercises []string
		if err := json.Unmarshal([]byte(tpl.ItemTemplate), &exercises); err == nil {
			// 重新根据此时的最高等级生成
			items, _ := s.buildWorkoutItems(familyID, tpl.AssigneeID, exercises)
			if len(items) > 0 {
				for i := range items {
					items[i].TodoID = newTodo.ID
				}
				_ = s.itemRepo.CreateBatch(items)
			}
		}
	}

	return nil
}

func calculateNextDueDate(current *time.Time, repeatType string, interval int, daysOfWeek, daysOfMonth string) *time.Time {
	base := util.Now()
	if current != nil {
		base = *current
	}
	switch repeatType {
	case "daily":
		next := base.AddDate(0, 0, 1)
		return &next
	case "weekly":
		days := parseDaysSet(daysOfWeek)
		if len(days) == 0 {
			next := base.AddDate(0, 0, 7)
			return &next
		}
		next := base.AddDate(0, 0, 1)
		for i := 0; i < 14; i++ {
			if days[int(next.Weekday())] {
				return &next
			}
			next = next.AddDate(0, 0, 1)
		}
		return nil
	case "monthly":
		days := parseDaysSet(daysOfMonth)
		if len(days) == 0 {
			next := base.AddDate(0, 1, 0)
			return &next
		}
		next := base.AddDate(0, 0, 1)
		for i := 0; i < 62; i++ {
			if days[next.Day()] {
				return &next
			}
			next = next.AddDate(0, 0, 1)
		}
		return nil
	case "weekday":
		next := base.AddDate(0, 0, 1)
		for next.Weekday() == time.Saturday || next.Weekday() == time.Sunday {
			next = next.AddDate(0, 0, 1)
		}
		return &next
	case "custom":
		if interval <= 0 {
			interval = 1
		}
		next := base.AddDate(0, 0, interval)
		return &next
	}
	return nil
}

func calculateFirstDueDate(start time.Time, repeatType string, interval int, daysOfWeek, daysOfMonth string) *time.Time {
	prev := start.AddDate(0, 0, -1)
	return calculateNextDueDate(&prev, repeatType, interval, daysOfWeek, daysOfMonth)
}

func parseDaysSet(s string) map[int]bool {
	result := make(map[int]bool)
	if s == "" {
		return result
	}
	for _, p := range strings.Split(s, ",") {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		if n, err := fmt.Sscanf(p, "%d", new(int)); err == nil && n == 1 {
			var v int
			fmt.Sscanf(p, "%d", &v)
			result[v] = true
		}
	}
	return result
}

// ============ 附件 ============

const (
	maxAttachmentSize     = 10 * 1024 * 1024
	maxAttachmentsPerTodo = 5
)

var allowedMimeTypes = map[string]bool{
	"image/jpeg":      true,
	"image/png":       true,
	"image/gif":       true,
	"image/webp":      true,
	"application/pdf": true,
}

type AttachmentResult struct {
	ID       uint   `json:"ID"`
	FileName string `json:"FileName"`
	FileSize int64  `json:"FileSize"`
	MimeType string `json:"MimeType"`
}

func (s *TodoService) UploadAttachment(familyID, currentUserID, todoID uint, fileHeader *multipart.FileHeader, uploadDir string) (*AttachmentResult, error) {
	todo, err := s.repo.FindTodoByID(familyID, todoID)
	if err != nil {
		return nil, errors.New("待办不存在")
	}
	if todo.CreatorID != currentUserID && todo.AssigneeID != currentUserID {
		return nil, errors.New("无权操作该待办")
	}
	count, err := s.repo.CountAttachments(todoID)
	if err != nil {
		return nil, err
	}
	if count >= maxAttachmentsPerTodo {
		return nil, fmt.Errorf("每个待办最多 %d 个附件", maxAttachmentsPerTodo)
	}
	if fileHeader.Size > maxAttachmentSize {
		return nil, errors.New("文件大小不能超过 10MB")
	}
	contentType := fileHeader.Header.Get("Content-Type")
	if !allowedMimeTypes[contentType] {
		return nil, errors.New("不支持的文件类型")
	}

	src, err := fileHeader.Open()
	if err != nil {
		return nil, err
	}
	defer src.Close()

	now := util.Now()
	relativeDir := filepath.Join(
		fmt.Sprintf("family_%d", familyID),
		fmt.Sprintf("todo_%d_%02d", now.Year(), now.Month()),
	)
	ext := strings.ToLower(filepath.Ext(fileHeader.Filename))
	uniqueName := fmt.Sprintf("%d_%d%s", now.UnixNano(), currentUserID, ext)
	relativePath := filepath.Join(relativeDir, uniqueName)
	absPath := filepath.Join(uploadDir, relativePath)

	if err := os.MkdirAll(filepath.Dir(absPath), 0755); err != nil {
		return nil, err
	}
	dst, err := os.Create(absPath)
	if err != nil {
		return nil, err
	}
	defer dst.Close()
	if _, err := io.Copy(dst, src); err != nil {
		os.Remove(absPath)
		return nil, err
	}

	att := &model.TodoAttachment{
		TodoID:     todoID,
		FamilyID:   familyID,
		FileName:   fileHeader.Filename,
		FilePath:   relativePath,
		FileSize:   fileHeader.Size,
		MimeType:   contentType,
		UploadedBy: currentUserID,
	}
	if err := s.repo.CreateAttachment(att); err != nil {
		os.Remove(absPath)
		return nil, err
	}
	return &AttachmentResult{
		ID:       att.ID,
		FileName: att.FileName,
		FileSize: att.FileSize,
		MimeType: att.MimeType,
	}, nil
}

func (s *TodoService) ListAttachments(familyID, currentUserID, todoID uint) ([]model.TodoAttachment, error) {
	todo, err := s.repo.FindTodoByID(familyID, todoID)
	if err != nil {
		return nil, errors.New("待办不存在")
	}
	if todo.CreatorID != currentUserID && todo.AssigneeID != currentUserID {
		return nil, errors.New("无权访问该待办")
	}
	return s.repo.ListAttachments(todoID)
}

func (s *TodoService) GetAttachment(familyID, id uint) (*model.TodoAttachment, error) {
	return s.repo.FindAttachmentByID(familyID, id)
}

func (s *TodoService) DeleteAttachment(familyID, currentUserID, id uint, uploadDir string) error {
	att, err := s.repo.FindAttachmentByID(familyID, id)
	if err != nil {
		return errors.New("附件不存在")
	}
	absPath := filepath.Join(uploadDir, att.FilePath)
	_ = os.Remove(absPath)
	return s.repo.DeleteAttachment(familyID, id)
}
