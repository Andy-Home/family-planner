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

// Create 创建课程（自动生成初始购买记录）
func (s *CourseService) Create(course *model.Course) error {
	if err := s.repo.Create(course); err != nil {
		return err
	}

	// 创建初始交易
	if course.TotalHours > 0 {
		tx := &model.CourseTransaction{
			CourseID:        course.ID,
			ChangeAmount:    course.TotalHours,
			TransactionType: "add",
			TransactionDate: time.Now(),
			Note:            "初始购买",
			PaidAmount:      course.TotalPrice,
		}
		if err := s.repo.CreateTransaction(tx); err != nil {
			return err
		}
	}

	// 统一重算（确保 TotalHours/RemainingHours/TotalPrice/PricePerHour 一致）
	return s.recalculateCourse(course.ID)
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

// AddHours 增加课时
func (s *CourseService) AddHours(courseID uint, addAmount float64, transType string, paidAmount float64, note string, transactionDate string) error {
	if addAmount <= 0 {
		return errors.New("add amount must be positive")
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
	if err := s.repo.CreateTransaction(tx); err != nil {
		return err
	}

	return s.recalculateCourse(courseID)
}

// ConsumeHours 消耗课时
func (s *CourseService) ConsumeHours(courseID uint, consumeAmount float64, note string, transactionDate string) error {
	if consumeAmount <= 0 {
		return errors.New("consume amount must be positive")
	}

	// 检查剩余课时是否足够
	course, err := s.repo.FindByID(courseID)
	if err != nil {
		return err
	}
	if course.RemainingHours < consumeAmount {
		return errors.New("insufficient remaining hours")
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
	if err := s.repo.CreateTransaction(tx); err != nil {
		return err
	}

	return s.recalculateCourse(courseID)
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

// / UpdateTransaction 更新交易记录后重算
func (s *CourseService) UpdateTransaction(
	courseID, txID uint,
	newChangeAmount float64,
	newType string,
	newDate time.Time,
	newNote string,
	newPaidAmount float64,
) error {
	tx, err := s.repo.FindTransactionByID(txID)
	if err != nil {
		return err
	}

	// 消耗记录 ChangeAmount 存负数
	if newType == "consume" && newChangeAmount > 0 {
		newChangeAmount = -newChangeAmount
	}

	tx.ChangeAmount = newChangeAmount
	tx.TransactionType = newType
	tx.TransactionDate = newDate
	tx.Note = newNote
	tx.PaidAmount = newPaidAmount

	if err := s.repo.UpdateTransaction(tx); err != nil {
		return err
	}

	return s.recalculateCourse(courseID)
}

// DeleteTransaction 删除交易记录后重算
func (s *CourseService) DeleteTransaction(courseID, txID uint) error {
	if err := s.repo.DeleteTransaction(txID); err != nil {
		return err
	}
	return s.recalculateCourse(courseID)
}

// RestoreTransaction 恢复交易记录后重算
func (s *CourseService) RestoreTransaction(courseID, txID uint) error {
	if err := s.repo.RestoreTransaction(txID); err != nil {
		return err
	}
	return s.recalculateCourse(courseID)
}

// recalculateCourse 根据所有有效交易重新计算课程的课时和金额
func (s *CourseService) recalculateCourse(courseID uint) error {
	course, err := s.repo.FindByID(courseID)
	if err != nil {
		return err
	}

	txs, err := s.repo.GetTransactions(courseID)
	if err != nil {
		return err
	}

	var totalHours float64 = 0     // 购买的总课时（只统计 add）
	var remainingHours float64 = 0 // 剩余课时
	var totalPrice float64 = 0     // 总花费（只统计 add 的 PaidAmount）

	for _, tx := range txs {
		switch tx.TransactionType {
		case "add":
			totalHours += tx.ChangeAmount
			remainingHours += tx.ChangeAmount
			totalPrice += tx.PaidAmount
		case "gift":
			// 赠送不增加 TotalHours，但增加 RemainingHours
			remainingHours += tx.ChangeAmount
		case "consume":
			// 消耗 ChangeAmount 是负数，直接加上
			remainingHours += tx.ChangeAmount
		}
	}

	course.TotalHours = totalHours
	course.RemainingHours = remainingHours
	course.TotalPrice = totalPrice
	if totalHours > 0 {
		course.PricePerHour = totalPrice / totalHours
	} else {
		course.PricePerHour = 0
	}

	return s.repo.Update(course)
}
