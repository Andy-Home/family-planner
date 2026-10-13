package service

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"family-planner/backend/internal/model"
	"family-planner/backend/internal/repository"
)

type TodoService struct {
	repo            *repository.TodoRepo
	userRepo        *repository.UserRepo
	pointService    *PointService
	fragmentService *FragmentService
	pendingService  *PendingConsumptionService
}

func NewTodoService(
	repo *repository.TodoRepo,
	userRepo *repository.UserRepo,
	pointService *PointService,
	fragmentService *FragmentService,
	pendingService *PendingConsumptionService,
) *TodoService {
	return &TodoService{
		repo:            repo,
		userRepo:        userRepo,
		pointService:    pointService,
		fragmentService: fragmentService,
		pendingService:  pendingService,
	}
}

// ============ 分类 ============

type CategoryReq struct {
	Name      string
	Color     string
	Icon      string
	SortOrder int
}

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

func (s *TodoService) ListTags(familyID uint) ([]model.TodoTag, error) {
	return s.repo.ListTags(familyID)
}

func (s *TodoService) DeleteTag(familyID, id uint) error {
	return s.repo.DeleteTag(familyID, id)
}

// ============ TODO ============

type CreateTodoReq struct {
	Title               string
	Description         string
	CategoryID          uint
	Priority            int
	DueDate             *time.Time
	AssigneeID          uint
	TagIDs              []uint
	PointsPerCompletion int
	IsCourseTask        bool
	LinkedCourseID      uint
	DefaultNote         string
}

func (s *TodoService) CreateTodo(familyID, creatorID uint, req CreateTodoReq) (*model.Todo, error) {
	// 校验承担人属于同一家庭
	assignee, err := s.userRepo.FindByID(req.AssigneeID)
	if err != nil || assignee.FamilyID != familyID {
		return nil, errors.New("承担人无效")
	}

	// 分类处理：0 归并到默认分类
	categoryID := req.CategoryID
	if categoryID == 0 {
		defCat, err := s.repo.EnsureDefaultCategory(familyID)
		if err != nil {
			return nil, err
		}
		categoryID = defCat.ID
	}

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
		PointsPerCompletion: points,
		IsCourseTask:        req.IsCourseTask,
		LinkedCourseID:      req.LinkedCourseID,
		DefaultNote:         req.DefaultNote,
		DueDate:             req.DueDate,
		Completed:           false,
	}
	if err := s.repo.CreateTodo(todo, req.TagIDs); err != nil {
		return nil, err
	}
	return s.repo.FindTodoByID(familyID, todo.ID)
}

func (s *TodoService) ListTodos(familyID, currentUserID uint, f repository.TodoFilter) ([]model.Todo, error) {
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
	// 填充模板信息
	if todo.TemplateID > 0 {
		if tpl, err := s.repo.FindTemplateByID(familyID, todo.TemplateID); err == nil {
			todo.Template = tpl
		}
	}
	return todo, nil
}

type UpdateTodoReq struct {
	Title               *string
	Description         *string
	CategoryID          *uint
	Priority            *int
	DueDate             *time.Time
	AssigneeID          *uint
	TagIDs              []uint
	RepeatType          *string
	RepeatInterval      *int
	RepeatDaysOfWeek    *string
	RepeatDaysOfMonth   *string
	PointsPerCompletion *int
	IsCourseTask        *bool
	LinkedCourseID      *uint
	DefaultNote         *string
}

func (s *TodoService) UpdateTodo(familyID, currentUserID, id uint, req UpdateTodoReq) error {
	todo, err := s.repo.FindTodoByID(familyID, id)
	if err != nil {
		return errors.New("待办不存在")
	}

	if todo.CreatorID != currentUserID && todo.AssigneeID != currentUserID {
		return errors.New("无权编辑该待办")
	}

	// 更新实例字段（DueDate 只作用于当前实例）
	if req.Title != nil {
		todo.Title = *req.Title
	}
	if req.Description != nil {
		todo.Description = *req.Description
	}
	if req.CategoryID != nil {
		if *req.CategoryID == 0 {
			defCat, err := s.repo.EnsureDefaultCategory(familyID)
			if err != nil {
				return err
			}
			todo.CategoryID = defCat.ID
		} else {
			todo.CategoryID = *req.CategoryID
		}
	}
	if req.Priority != nil {
		todo.Priority = *req.Priority
	}
	if req.DueDate != nil {
		todo.DueDate = req.DueDate
	}
	if req.AssigneeID != nil {
		assignee, err := s.userRepo.FindByID(*req.AssigneeID)
		if err != nil || assignee.FamilyID != familyID {
			return errors.New("承担人无效")
		}
		todo.AssigneeID = *req.AssigneeID
	}

	if req.PointsPerCompletion != nil {
		todo.PointsPerCompletion = *req.PointsPerCompletion
	}
	if req.IsCourseTask != nil {
		todo.IsCourseTask = *req.IsCourseTask
		// 如果取消勾选，清空关联字段
		if !*req.IsCourseTask {
			todo.LinkedCourseID = 0
			todo.DefaultNote = ""
		}
	}
	if req.LinkedCourseID != nil {
		todo.LinkedCourseID = *req.LinkedCourseID
	}
	if req.DefaultNote != nil {
		todo.DefaultNote = *req.DefaultNote
	}

	if err := s.repo.UpdateTodo(todo, req.TagIDs); err != nil {
		return err
	}

	// 如果是重复任务实例，同步到模板（除 DueDate）
	if todo.TemplateID > 0 {
		if err := s.syncToTemplate(familyID, todo, req); err != nil {
			// 同步失败不阻塞主流程，但记录日志
			fmt.Printf("[WARN] 同步模板失败 template=%d: %v\n", todo.TemplateID, err)
		}
	}

	return nil
}

// syncToTemplate 将实例的字段变更同步到模板（除 DueDate）
func (s *TodoService) syncToTemplate(familyID uint, todo *model.Todo, req UpdateTodoReq) error {
	tpl, err := s.repo.FindTemplateByID(familyID, todo.TemplateID)
	if err != nil {
		return err
	}

	if req.Title != nil {
		tpl.Title = *req.Title
	}
	if req.Description != nil {
		tpl.Description = *req.Description
	}
	if req.CategoryID != nil {
		tpl.CategoryID = todo.CategoryID
	}
	if req.Priority != nil {
		tpl.Priority = *req.Priority
	}
	if req.AssigneeID != nil {
		tpl.AssigneeID = *req.AssigneeID
	}
	if req.TagIDs != nil {
		if len(req.TagIDs) > 0 {
			b, _ := json.Marshal(req.TagIDs)
			tpl.TagIDsJSON = string(b)
		} else {
			tpl.TagIDsJSON = ""
		}
	}
	if req.RepeatType != nil {
		tpl.RepeatType = *req.RepeatType
	}
	if req.RepeatInterval != nil {
		tpl.RepeatInterval = *req.RepeatInterval
	}
	if req.RepeatDaysOfWeek != nil {
		tpl.RepeatDaysOfWeek = *req.RepeatDaysOfWeek
	}
	if req.RepeatDaysOfMonth != nil {
		tpl.RepeatDaysOfMonth = *req.RepeatDaysOfMonth
	}

	if req.IsCourseTask != nil {
		tpl.IsCourseTask = *req.IsCourseTask
		if !*req.IsCourseTask {
			tpl.LinkedCourseID = 0
			tpl.DefaultNote = ""
		}
	}
	if req.LinkedCourseID != nil {
		tpl.LinkedCourseID = *req.LinkedCourseID
	}
	if req.DefaultNote != nil {
		tpl.DefaultNote = *req.DefaultNote
	}

	return s.repo.UpdateTemplate(tpl)
}

func (s *TodoService) DeleteTodo(familyID, currentUserID, id uint) error {
	todo, err := s.repo.FindTodoByID(familyID, id)
	if err != nil {
		return errors.New("待办不存在")
	}
	if todo.CreatorID != currentUserID && todo.AssigneeID != currentUserID {
		return errors.New("无权删除该待办")
	}

	// 如果是未完成的重复任务实例，且是最后一个（链尾），则同时删除模板
	if todo.TemplateID > 0 && !todo.Completed {
		remaining, err := s.repo.CountPendingByTemplate(familyID, todo.TemplateID, todo.ID)
		if err == nil && remaining == 0 {
			// 没有其他未完成实例，删除模板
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

	wasCompleted := todo.Completed

	if err := s.repo.CompleteTodo(familyID, id, completed); err != nil {
		return err
	}

	if completed && !wasCompleted {
		// 积分和碎片
		_ = s.pointService.AwardPoints(familyID, todo)
		_ = s.fragmentService.AwardFragmentsForCompletion(familyID, todo)
		_ = s.repo.MarkPointsAwarded(id)

		// 课程待办 → 创建待确认记录
		if todo.IsCourseTask && todo.LinkedCourseID > 0 {
			_ = s.pendingService.Create(familyID, currentUserID, todo)
		}

		// 生成下一个
		if todo.TemplateID > 0 && !todo.Abandoned {
			_ = s.generateNextFromTemplate(familyID, todo)
		}
	}

	if !completed && wasCompleted {
		// 撤销积分和碎片
		_ = s.pointService.RevokePoints(familyID, todo)
		_ = s.fragmentService.RevokeFragments(familyID, todo)
		_ = s.repo.ResetPointsAwarded(id)

		// 删除待确认记录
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
	// 放弃链尾不终止模板（Q3-B）
	return s.repo.AbandonTodo(familyID, id, abandoned)
}

// ============ 模板 ============

type CreateTemplateReq struct {
	Title               string
	Description         string
	CategoryID          uint
	Priority            int
	AssigneeID          uint
	TagIDs              []uint
	RepeatType          string
	RepeatInterval      int
	RepeatDaysOfWeek    string
	RepeatDaysOfMonth   string
	PointsPerCompletion int
	IsCourseTask        bool
	LinkedCourseID      uint
	DefaultNote         string
	StartDate           *time.Time // 第一个实例的截止日期
}

func (s *TodoService) CreateTemplate(familyID, creatorID uint, req CreateTemplateReq) (*model.TodoTemplate, *model.Todo, error) {
	// 校验承担人
	assignee, err := s.userRepo.FindByID(req.AssigneeID)
	if err != nil || assignee.FamilyID != familyID {
		return nil, nil, errors.New("承担人无效")
	}

	// 分类处理
	categoryID := req.CategoryID
	if categoryID == 0 {
		defCat, err := s.repo.EnsureDefaultCategory(familyID)
		if err != nil {
			return nil, nil, err
		}
		categoryID = defCat.ID
	}

	// 标签 JSON
	var tagJSON string
	if len(req.TagIDs) > 0 {
		b, _ := json.Marshal(req.TagIDs)
		tagJSON = string(b)
	}

	// 创建模板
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
		PointsPerCompletion: req.PointsPerCompletion,
		IsCourseTask:        req.IsCourseTask,
		LinkedCourseID:      req.LinkedCourseID,
		DefaultNote:         req.DefaultNote,
		TagIDsJSON:          tagJSON,
		Active:              true,
	}
	if err := s.repo.CreateTemplate(tpl); err != nil {
		return nil, nil, err
	}

	// 生成第一个实例
	firstDue := req.StartDate
	if firstDue == nil {
		now := time.Now()
		firstDue = &now
	}

	// 如果开启了重复，按规则计算第一个匹配的日期
	if req.RepeatType != "" && req.RepeatType != "none" {
		if adjusted := calculateFirstDueDate(
			*firstDue,
			req.RepeatType,
			req.RepeatInterval,
			req.RepeatDaysOfWeek,
			req.RepeatDaysOfMonth,
		); adjusted != nil {
			firstDue = adjusted
		}
	}
	todo := &model.Todo{
		FamilyID:    familyID,
		TemplateID:  tpl.ID,
		CreatorID:   creatorID,
		AssigneeID:  req.AssigneeID,
		Title:       req.Title,
		Description: req.Description,
		CategoryID:  categoryID,
		Priority:    req.Priority,
		DueDate:     firstDue,
		Completed:   false,
	}
	if err := s.repo.CreateTodo(todo, req.TagIDs); err != nil {
		return nil, nil, err
	}
	created, _ := s.repo.FindTodoByID(familyID, todo.ID)
	return tpl, created, nil
}

func (s *TodoService) ListTemplates(familyID uint) ([]model.TodoTemplate, error) {
	return s.repo.ListTemplates(familyID)
}

type UpdateTemplateReq struct {
	Title               *string
	Description         *string
	CategoryID          *uint
	Priority            *int
	AssigneeID          *uint
	TagIDs              []uint
	RepeatType          *string
	RepeatInterval      *int
	Active              *bool
	PointsPerCompletion *int
	IsCourseTask        *bool
	LinkedCourseID      *uint
	DefaultNote         *string
}

func (s *TodoService) UpdateTemplate(familyID, id uint, req UpdateTemplateReq) error {
	tpl, err := s.repo.FindTemplateByID(familyID, id)
	if err != nil {
		return errors.New("模板不存在")
	}
	if req.Title != nil {
		tpl.Title = *req.Title
	}
	if req.Description != nil {
		tpl.Description = *req.Description
	}
	if req.CategoryID != nil {
		if *req.CategoryID == 0 {
			defCat, err := s.repo.EnsureDefaultCategory(familyID)
			if err != nil {
				return err
			}
			tpl.CategoryID = defCat.ID
		} else {
			tpl.CategoryID = *req.CategoryID
		}
	}
	if req.Priority != nil {
		tpl.Priority = *req.Priority
	}
	if req.AssigneeID != nil {
		assignee, err := s.userRepo.FindByID(*req.AssigneeID)
		if err != nil || assignee.FamilyID != familyID {
			return errors.New("承担人无效")
		}
		tpl.AssigneeID = *req.AssigneeID
	}
	if req.TagIDs != nil {
		if len(req.TagIDs) > 0 {
			b, _ := json.Marshal(req.TagIDs)
			tpl.TagIDsJSON = string(b)
		} else {
			tpl.TagIDsJSON = ""
		}
	}
	if req.RepeatType != nil {
		tpl.RepeatType = *req.RepeatType
	}
	if req.RepeatInterval != nil {
		tpl.RepeatInterval = *req.RepeatInterval
	}
	if req.Active != nil {
		tpl.Active = *req.Active
	}

	if req.PointsPerCompletion != nil {
		tpl.PointsPerCompletion = *req.PointsPerCompletion
	}
	if req.IsCourseTask != nil {
		tpl.IsCourseTask = *req.IsCourseTask
		if !*req.IsCourseTask {
			tpl.LinkedCourseID = 0
			tpl.DefaultNote = ""
		}
	}
	if req.LinkedCourseID != nil {
		tpl.LinkedCourseID = *req.LinkedCourseID
	}
	if req.DefaultNote != nil {
		tpl.DefaultNote = *req.DefaultNote
	}
	return s.repo.UpdateTemplate(tpl)
}

func (s *TodoService) DeleteTemplate(familyID, id uint) error {
	return s.repo.DeleteTemplate(familyID, id)
}

// generateNextFromTemplate 根据模板生成下一个实例
func (s *TodoService) generateNextFromTemplate(familyID uint, currentTodo *model.Todo) error {
	tpl, err := s.repo.FindTemplateByID(familyID, currentTodo.TemplateID)
	if err != nil {
		return nil // 模板已删除
	}
	if !tpl.Active {
		return nil
	}

	// 关键：检查是否已有未完成的其他实例
	hasPending, err := s.repo.HasPendingInstance(familyID, currentTodo.TemplateID, currentTodo.ID)
	if err != nil {
		return err
	}
	if hasPending {
		// 链已经延伸，不再生成
		return nil
	}

	// 计算下一个截止日期
	nextDue := calculateNextDueDate(
		currentTodo.DueDate,
		tpl.RepeatType,
		tpl.RepeatInterval,
		tpl.RepeatDaysOfWeek,
		tpl.RepeatDaysOfMonth,
	)
	if nextDue == nil {
		return nil
	}

	// 解析标签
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
	}
	return s.repo.CreateTodo(newTodo, tagIDs)
}

// parseDaysSet 把 "1,3,5" 解析为 map[int]bool
func parseDaysSet(s string) map[int]bool {
	result := make(map[int]bool)
	if s == "" {
		return result
	}
	parts := strings.Split(s, ",")
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		n, err := strconv.Atoi(p)
		if err == nil {
			result[n] = true
		}
	}
	return result
}

// calculateNextDueDate 计算下一个截止日期
// - weekly: 根据 RepeatDaysOfWeek 找下一个匹配的星期
// - monthly: 根据 RepeatDaysOfMonth 找下一个匹配的日期
func calculateNextDueDate(
	current *time.Time,
	repeatType string,
	interval int,
	daysOfWeek string,
	daysOfMonth string,
) *time.Time {
	base := time.Now()
	if current != nil {
		base = *current
	}

	switch repeatType {
	case "daily":
		next := base.AddDate(0, 0, 1)
		return &next

	case "weekday":
		next := base.AddDate(0, 0, 1)
		for next.Weekday() == time.Saturday || next.Weekday() == time.Sunday {
			next = next.AddDate(0, 0, 1)
		}
		return &next

	case "weekly":
		days := parseDaysSet(daysOfWeek)
		if len(days) == 0 {
			// 没配置周几，退化为每 7 天
			next := base.AddDate(0, 0, 7)
			return &next
		}
		// 从明天开始最多找 14 天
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
		// 从明天开始最多找 62 天
		next := base.AddDate(0, 0, 1)
		for i := 0; i < 62; i++ {
			if days[next.Day()] {
				return &next
			}
			next = next.AddDate(0, 0, 1)
		}
		return nil

	case "custom":
		if interval <= 0 {
			interval = 1
		}
		next := base.AddDate(0, 0, interval)
		return &next
	}

	return nil
}

// calculateFirstDueDate 计算从 start 开始（含）第一个符合重复规则的日期
// 复用 calculateNextDueDate 的逻辑，先把起点往前挪一天
func calculateFirstDueDate(start time.Time, repeatType string, interval int, daysOfWeek, daysOfMonth string) *time.Time {
	prev := start.AddDate(0, 0, -1)
	return calculateNextDueDate(&prev, repeatType, interval, daysOfWeek, daysOfMonth)
}

// ============ 附件 ============

const (
	maxAttachmentSize     = 10 * 1024 * 1024 // 10MB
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

func (s *TodoService) UploadAttachment(
	familyID, currentUserID, todoID uint,
	fileHeader *multipart.FileHeader,
	uploadDir string,
) (*AttachmentResult, error) {
	// 1. 校验 TODO 存在 + 权限
	todo, err := s.repo.FindTodoByID(familyID, todoID)
	if err != nil {
		return nil, errors.New("待办不存在")
	}
	if todo.CreatorID != currentUserID && todo.AssigneeID != currentUserID {
		return nil, errors.New("无权操作该待办")
	}

	// 2. 校验数量
	count, err := s.repo.CountAttachments(todoID)
	if err != nil {
		return nil, err
	}
	if count >= maxAttachmentsPerTodo {
		return nil, fmt.Errorf("每个待办最多 %d 个附件", maxAttachmentsPerTodo)
	}

	// 3. 校验大小
	if fileHeader.Size > maxAttachmentSize {
		return nil, errors.New("文件大小不能超过 10MB")
	}

	// 4. 校验 MIME
	contentType := fileHeader.Header.Get("Content-Type")
	if !allowedMimeTypes[contentType] {
		return nil, errors.New("不支持的文件类型（仅支持 jpg/png/gif/webp/pdf）")
	}

	// 5. 打开文件
	src, err := fileHeader.Open()
	if err != nil {
		return nil, err
	}
	defer src.Close()

	// 6. 生成存储路径
	now := time.Now()
	relativeDir := filepath.Join(
		fmt.Sprintf("family_%d", familyID),
		fmt.Sprintf("todo_%d_%02d", now.Year(), now.Month()),
	)
	ext := strings.ToLower(filepath.Ext(fileHeader.Filename))
	uniqueName := fmt.Sprintf("%d_%d%s", now.UnixNano(), currentUserID, ext)
	relativePath := filepath.Join(relativeDir, uniqueName)
	absPath := filepath.Join(uploadDir, relativePath)

	// 7. 创建目录
	if err := os.MkdirAll(filepath.Dir(absPath), 0755); err != nil {
		return nil, err
	}

	// 8. 保存文件
	dst, err := os.Create(absPath)
	if err != nil {
		return nil, err
	}
	defer dst.Close()

	if _, err := io.Copy(dst, src); err != nil {
		os.Remove(absPath)
		return nil, err
	}

	// 9. 数据库记录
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
		os.Remove(absPath) // 回滚文件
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
	// 删除文件（忽略错误，避免文件已删除导致 DB 记录无法清理）
	absPath := filepath.Join(uploadDir, att.FilePath)
	_ = os.Remove(absPath)
	return s.repo.DeleteAttachment(familyID, id)
}
