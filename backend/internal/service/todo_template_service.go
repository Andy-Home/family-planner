package service

import (
	"encoding/json"
	"errors"
	"family-planner/backend/internal/dto"
	"family-planner/backend/internal/model"
	"family-planner/backend/internal/util"
	"fmt"
	"strings"
	"time"
)

func (s *TodoService) CreateTemplate(familyID, creatorID uint, req dto.CreateTemplateReq) (*model.TodoTemplate, *model.Todo, error) {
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

func (s *TodoService) UpdateTemplate(familyID, id uint, req dto.UpdateTemplateReq) error {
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
