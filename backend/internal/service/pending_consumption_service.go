package service

import (
	"errors"
	"time"

	"family-planner/backend/internal/model"
	"family-planner/backend/internal/repository"
)

type PendingConsumptionService struct {
	repo       *repository.PendingConsumptionRepo
	courseRepo *repository.CourseRepo
	todoRepo   *repository.TodoRepo
	userRepo   *repository.UserRepo
}

func NewPendingConsumptionService(
	repo *repository.PendingConsumptionRepo,
	courseRepo *repository.CourseRepo,
	todoRepo *repository.TodoRepo,
	userRepo *repository.UserRepo,
) *PendingConsumptionService {
	return &PendingConsumptionService{
		repo:       repo,
		courseRepo: courseRepo,
		todoRepo:   todoRepo,
		userRepo:   userRepo,
	}
}

// Create 孩子完成课程待办时创建待确认记录
func (s *PendingConsumptionService) Create(familyID, creatorID uint, todo *model.Todo) error {
	if !todo.IsCourseTask || todo.LinkedCourseID == 0 {
		return nil
	}
	// 检查是否已有待确认记录
	existing, _ := s.repo.FindByTodoID(todo.ID)
	if existing != nil && existing.ID > 0 && existing.Status == "pending" {
		return nil
	}

	p := &model.PendingConsumption{
		FamilyID:    familyID,
		TodoID:      todo.ID,
		CourseID:    todo.LinkedCourseID,
		ChildUserID: todo.AssigneeID,
		Amount:      1,
		Note:        todo.DefaultNote,
		Status:      "pending",
		CreatedBy:   creatorID,
		CompletedAt: todo.CompletedAt,
	}
	return s.repo.Create(p)
}

// DeleteByTodo 孩子取消完成时删除待确认记录
func (s *PendingConsumptionService) DeleteByTodo(todoID uint) error {
	return s.repo.DeleteByTodoID(todoID)
}

// List 查询待确认记录
func (s *PendingConsumptionService) List(familyID uint, status string) ([]model.PendingConsumption, error) {
	list, err := s.repo.ListByStatus(familyID, status)
	if err != nil {
		return nil, err
	}
	// 填充 TodoTitle / CourseName / ChildName
	for i := range list {
		if todo, err := s.todoRepo.FindTodoByID(familyID, list[i].TodoID); err == nil {
			list[i].TodoTitle = todo.Title
		}
		if course, err := s.courseRepo.FindByID(familyID, list[i].CourseID); err == nil {
			list[i].CourseName = course.CourseName
		}
		if u, err := s.userRepo.FindByID(list[i].ChildUserID); err == nil {
			list[i].ChildName = u.DisplayName
		}
	}
	return list, nil
}

// CountPending 统计待确认数量
func (s *PendingConsumptionService) CountPending(familyID uint) (int64, error) {
	return s.repo.CountPending(familyID)
}

// Update 家长编辑待确认记录
type UpdatePendingReq struct {
	CourseID uint
	Amount   float64
	Note     string
}

func (s *PendingConsumptionService) Update(familyID, id uint, req UpdatePendingReq) error {
	p, err := s.repo.FindByID(familyID, id)
	if err != nil {
		return errors.New("待确认记录不存在")
	}
	if p.Status != "pending" {
		return errors.New("该记录已处理，无法编辑")
	}
	if req.CourseID > 0 {
		p.CourseID = req.CourseID
	}
	if req.Amount > 0 {
		p.Amount = req.Amount
	}
	p.Note = req.Note
	return s.repo.Update(p)
}

// Confirm 家长确认消耗
func (s *PendingConsumptionService) Confirm(familyID, adminID, id uint) error {
	p, err := s.repo.FindByID(familyID, id)
	if err != nil {
		return errors.New("待确认记录不存在")
	}
	if p.Status != "pending" {
		return errors.New("该记录已处理")
	}

	course, err := s.courseRepo.FindByID(familyID, p.CourseID)
	if err != nil {
		return errors.New("课程不存在")
	}

	var recordTime time.Time
	if p.CompletedAt != nil {
		recordTime = *p.CompletedAt
	} else if todo, err := s.todoRepo.FindTodoByID(familyID, p.TodoID); err == nil && todo.CompletedAt != nil {
		recordTime = *todo.CompletedAt
	} else {
		recordTime = p.CreatedAt
	}

	if course.CourseType == "period" {
		// 归一化到当天 0 点
		visitDate := time.Date(recordTime.Year(), recordTime.Month(), recordTime.Day(), 0, 0, 0, 0, recordTime.Location())

		has, _ := s.courseRepo.HasVisitOnDate(course.ID, visitDate)
		if !has {
			visit := &model.CourseVisit{
				FamilyID:    familyID,
				CourseID:    course.ID,
				ChildUserID: p.ChildUserID,
				VisitDate:   visitDate, // ★ 用完成时间
				Note:        p.Note,
				RecordedBy:  adminID,
				SourceType:  "todo",
				SourceID:    p.TodoID,
			}
			if err := s.courseRepo.CreateVisit(visit); err != nil {
				return err
			}
		}
	} else {
		if err := s.courseRepo.ConsumeHoursDirect(familyID, p.CourseID, p.Amount, p.Note, p.ChildUserID, recordTime); err != nil {
			return err
		}
	}

	now := time.Now()
	p.Status = "confirmed"
	p.ConfirmedBy = adminID
	p.ConfirmedAt = &now
	return s.repo.Update(p)
}

// Reject 家长拒绝消耗
// 拒绝后删除待确认记录，同时把待办回退为未完成（Q1-B）
func (s *PendingConsumptionService) Reject(familyID, id uint) error {
	p, err := s.repo.FindByID(familyID, id)
	if err != nil {
		return errors.New("待确认记录不存在")
	}
	if p.Status != "pending" {
		return errors.New("该记录已处理")
	}

	// 回退待办状态
	todo, err := s.todoRepo.FindTodoByID(familyID, p.TodoID)
	if err == nil {
		_ = s.todoRepo.CompleteTodo(familyID, p.TodoID, false)
		_ = s.todoRepo.ResetPointsAwarded(p.TodoID)
		// 如果生成过下一个实例，也要清理
		if todo.TemplateID > 0 {
			// 查找该模板下未完成的其他实例
			hasPending, _ := s.todoRepo.HasPendingInstance(familyID, todo.TemplateID, todo.ID)
			if hasPending {
				// 删除未完成的其他实例（因为它们是误生成的）
				_ = s.todoRepo.DeletePendingByTemplate(familyID, todo.TemplateID, todo.ID)
			}
		}
	}

	// 删除待确认记录
	return s.repo.DeleteByTodoID(p.TodoID)
}
