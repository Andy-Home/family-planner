package service

import (
	"errors"
	"family-planner/backend/internal/model"
	"family-planner/backend/internal/repository"
	"time"
)

type CourseService struct {
	repo *repository.CourseRepo // 改为 CourseRepo
}

func NewCourseService(repo *repository.CourseRepo) *CourseService {
	return &CourseService{repo: repo}
}

// Create 创建课程
func (s *CourseService) Create(course *model.Course) error {
	course.RemainingHours = course.TotalHours
	return s.repo.Create(course)
}

// GetByChild 获取孩子的所有课程
func (s *CourseService) GetByChild(childName string) ([]model.Course, error) {
	return s.repo.FindByChildName(childName)
}

// GetByID 获取单个课程
func (s *CourseService) GetByID(id uint) (*model.Course, error) {
	return s.repo.FindByID(id)
}

// Update 更新课程
func (s *CourseService) Update(course *model.Course) error {
	return s.repo.Update(course)
}

// Delete 删除课程
func (s *CourseService) Delete(id uint) error {
	return s.repo.Delete(id)
}

// RestoreCourse 恢复软删除的课程
func (s *CourseService) RestoreCourse(id uint) error {
    return s.repo.Restore(id)
}

// ForceDeleteCourse 永久删除课程
func (s *CourseService) ForceDeleteCourse(id uint) error {
    return s.repo.ForceDelete(id)
}

// AddHours 增加课时（续费或赠送）
func (s *CourseService) AddHours(courseID uint, addAmount float64, transType string, paidAmount float64, note string, transactionDate string) error {
	if addAmount <= 0 {
		return errors.New("add amount must be positive")
	}

	// 获取课程
	course, err := s.repo.FindByID(courseID)
	if err != nil {
		return err
	}

	// 更新剩余课时
	course.RemainingHours += addAmount

	// 更新总课时（如果是续费购买）
	if transType == "add" {
		course.TotalHours += addAmount
	}

	// 保存课程更新
	if err := s.repo.Update(course); err != nil {
		return err
	}

	t, err := parseTransactionDate(transactionDate)
	if err != nil {
		return err
	}

	tx := &model.CourseTransaction{
		CourseID:        courseID,
		ChangeAmount:    addAmount,
		TransactionType: transType,
		TransactionDate: t,
		Note:            note,
		PaidAmount:      paidAmount,
	}
	return s.repo.CreateTransaction(tx)
}

// ConsumeHours 消耗课时（上课）
func (s *CourseService) ConsumeHours(courseID uint, consumeAmount float64, note string, transactionDate string) error {
	if consumeAmount <= 0 {
		return errors.New("consume amount must be positive")
	}

	// 获取课程
	course, err := s.repo.FindByID(courseID)
	if err != nil {
		return err
	}

	// 检查剩余课时是否足够
	if course.RemainingHours < consumeAmount {
		return errors.New("insufficient remaining hours")
	}

	// 更新剩余课时
	course.RemainingHours -= consumeAmount

	// 保存课程更新
	if err := s.repo.Update(course); err != nil {
		return err
	}

	t, err := parseTransactionDate(transactionDate)
	if err != nil {
		return err
	}

	tx := &model.CourseTransaction{
		CourseID:        courseID,
		ChangeAmount:    -consumeAmount,
		TransactionType: "consume",
		TransactionDate: t,
		Note:            note,
		PaidAmount:      0,
	}
	return s.repo.CreateTransaction(tx)
}

// GetTransactions 获取课程的交易流水
func (s *CourseService) GetTransactions(courseID uint) ([]model.CourseTransaction, error) {
	return s.repo.GetTransactions(courseID)
}

// 辅助函数
func parseTransactionDate(dateStr string) (time.Time, error) {
	if dateStr == "" {
		return time.Now(), nil
	}
	// 尝试多种格式
	formats := []string{
		time.RFC3339,
		"2006-01-02T15:04",
		"2006-01-02 15:04",
		"2006-01-02",
	}
	for _, f := range formats {
		t, err := time.Parse(f, dateStr)
		if err == nil {
			return t, nil
		}
	}
	return time.Time{}, errors.New("invalid transaction date format")
}
