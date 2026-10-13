package service

import (
	"errors"
	"fmt"
	"time"

	"family-planner/backend/internal/model"
	"family-planner/backend/internal/repository"

	"gorm.io/gorm"
)

type CourseService struct {
	repo     *repository.CourseRepo
	userRepo *repository.UserRepo
}

func NewCourseService(repo *repository.CourseRepo, userRepo *repository.UserRepo) *CourseService {
	return &CourseService{repo: repo, userRepo: userRepo}
}

func (s *CourseService) Create(familyID uint, course *model.Course) error {
	course.FamilyID = familyID
	if err := s.repo.Create(course); err != nil {
		return err
	}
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
	return s.recalculateCourse(course)
}

func (s *CourseService) GetByChildUser(familyID, childUserID uint) ([]model.Course, error) {
	return s.repo.FindByChildUser(familyID, childUserID)
}

func (s *CourseService) GetByID(familyID, id uint) (*model.Course, error) {
	return s.repo.FindByID(familyID, id)
}

func (s *CourseService) Update(familyID uint, course *model.Course) error {
	if _, err := s.repo.FindByID(familyID, course.ID); err != nil {
		return errors.New("课程不存在或无权访问")
	}
	return s.repo.Update(course)
}

func (s *CourseService) Delete(familyID, id uint) error {
	return s.repo.Delete(familyID, id)
}

func (s *CourseService) RestoreCourse(familyID, id uint) error {
	return s.repo.Restore(familyID, id)
}

func (s *CourseService) ForceDeleteCourse(familyID, id uint) error {
	return s.repo.ForceDelete(familyID, id)
}

func (s *CourseService) AddHours(familyID, courseID uint, addAmount float64, transType string, paidAmount float64, note, dateStr string) error {
	if addAmount <= 0 {
		return errors.New("add amount must be positive")
	}
	if _, err := s.repo.FindByID(familyID, courseID); err != nil {
		return errors.New("课程不存在或无权访问")
	}
	t, err := parseTransactionDate(dateStr)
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
	return s.recalculateCourseByID(familyID, courseID)
}

func (s *CourseService) ConsumeHours(familyID, courseID uint, consumeAmount float64, note, dateStr string) error {
	if consumeAmount <= 0 {
		return errors.New("consume amount must be positive")
	}
	course, err := s.repo.FindByID(familyID, courseID)
	if err != nil {
		return errors.New("课程不存在或无权访问")
	}
	if course.RemainingHours < consumeAmount {
		return errors.New("insufficient remaining hours")
	}
	t, err := parseTransactionDate(dateStr)
	if err != nil {
		return err
	}
	tx := &model.CourseTransaction{
		CourseID:        courseID,
		ChangeAmount:    -consumeAmount,
		TransactionType: "consume",
		TransactionDate: t,
		Note:            note,
	}
	if err := s.repo.CreateTransaction(tx); err != nil {
		return err
	}
	return s.recalculateCourseByID(familyID, courseID)
}

func (s *CourseService) GetTransactions(familyID, courseID uint) ([]model.CourseTransaction, error) {
	if _, err := s.repo.FindByID(familyID, courseID); err != nil {
		return nil, errors.New("课程不存在或无权访问")
	}
	return s.repo.GetTransactions(courseID)
}

func (s *CourseService) UpdateTransaction(familyID, courseID, txID uint, newChangeAmount float64, newType string, newDate time.Time, newNote string, newPaidAmount float64) error {
	if _, err := s.repo.FindByID(familyID, courseID); err != nil {
		return errors.New("课程不存在或无权访问")
	}
	tx, err := s.repo.FindTransactionByID(txID)
	if err != nil {
		return err
	}
	if tx.CourseID != courseID {
		return errors.New("交易记录不属于该课程")
	}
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
	return s.recalculateCourseByID(familyID, courseID)
}

func (s *CourseService) DeleteTransaction(familyID, courseID, txID uint) error {
	if _, err := s.repo.FindByID(familyID, courseID); err != nil {
		return errors.New("课程不存在或无权访问")
	}
	tx, err := s.repo.FindTransactionByID(txID)
	if err != nil {
		return err
	}
	if tx.CourseID != courseID {
		return errors.New("交易记录不属于该课程")
	}
	if err := s.repo.DeleteTransaction(txID); err != nil {
		return err
	}
	return s.recalculateCourseByID(familyID, courseID)
}

func (s *CourseService) RestoreTransaction(familyID, courseID, txID uint) error {
	if _, err := s.repo.FindByID(familyID, courseID); err != nil {
		return errors.New("课程不存在或无权访问")
	}
	if err := s.repo.RestoreTransaction(txID); err != nil {
		return err
	}
	return s.recalculateCourseByID(familyID, courseID)
}

// ============ 内部方法 ============

func (s *CourseService) recalculateCourse(course *model.Course) error {
	txs, err := s.repo.GetTransactions(course.ID)
	if err != nil {
		return err
	}
	var totalHours, remainingHours, totalPrice float64
	for _, tx := range txs {
		switch tx.TransactionType {
		case "add":
			totalHours += tx.ChangeAmount
			remainingHours += tx.ChangeAmount
			totalPrice += tx.PaidAmount
		case "gift":
			remainingHours += tx.ChangeAmount
		case "consume":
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

func (s *CourseService) recalculateCourseByID(familyID, courseID uint) error {
	course, err := s.repo.FindByID(familyID, courseID)
	if err != nil {
		return err
	}
	return s.recalculateCourse(course)
}

func parseTransactionDate(dateStr string) (time.Time, error) {
	if dateStr == "" {
		return time.Now(), nil
	}
	formats := []string{
		time.RFC3339,
		"2006-01-02T15:04",
		"2006-01-02 15:04",
		"2006-01-02",
	}
	for _, f := range formats {
		if t, err := time.Parse(f, dateStr); err == nil {
			return t, nil
		}
	}
	return time.Time{}, errors.New("invalid transaction date format")
}

// ListByFamily 查询家庭全部课程
func (s *CourseService) ListByFamily(familyID uint) ([]model.Course, error) {
	courses, err := s.repo.ListByFamily(familyID)
	if err != nil {
		return nil, err
	}
	s.fillChildNames(familyID, courses)
	return courses, nil
}

// ListWithFilter 过滤 + 排序 + 填充孩子名
func (s *CourseService) ListWithFilter(familyID, childUserID uint, remainingFilter string) ([]model.Course, error) {
	courses, err := s.repo.ListWithFilter(familyID, childUserID, remainingFilter)
	if err != nil {
		return nil, err
	}
	s.fillChildNames(familyID, courses)
	return courses, nil
}

// fillChildNames 填充课程卡片里的孩子显示名
func (s *CourseService) fillChildNames(familyID uint, courses []model.Course) {
	if len(courses) == 0 {
		return
	}
	children, _ := s.userRepo.FindByFamily(familyID, "child")
	nameMap := make(map[uint]string, len(children))
	for _, c := range children {
		nameMap[c.ID] = c.DisplayName
	}
	for i := range courses {
		if name, ok := nameMap[courses[i].ChildUserID]; ok {
			courses[i].ChildName = name
		}
	}
}

// BatchCreateReq 批量创建请求
type BatchCreateReq struct {
	ChildUserIDs []uint
	CourseName   string
	TotalHours   float64
	TotalPrice   float64
	PricePerHour float64
	Teacher      string
	Location     string
}

// BatchCreate 为多个孩子批量创建同名课程
func (s *CourseService) BatchCreate(familyID uint, req BatchCreateReq) ([]model.Course, error) {
	if len(req.ChildUserIDs) == 0 {
		return nil, errors.New("至少选择一个孩子")
	}

	// 检查同名课程
	for _, childID := range req.ChildUserIDs {
		existing, _ := s.repo.FindByChildUser(familyID, childID)
		for _, c := range existing {
			if c.CourseName == req.CourseName {
				// 查孩子名用于报错
				u, _ := s.userRepo.FindByID(childID)
				childName := fmt.Sprintf("孩子#%d", childID)
				if u != nil {
					childName = u.DisplayName
				}
				return nil, fmt.Errorf("%s 已有同名课程「%s」", childName, req.CourseName)
			}
		}
	}

	var courses []model.Course
	err := s.repo.GetDB().Transaction(func(tx *gorm.DB) error {
		for _, childID := range req.ChildUserIDs {
			// 验证孩子存在
			u, err := s.userRepo.FindByID(childID)
			if err != nil || u.FamilyID != familyID {
				return fmt.Errorf("孩子 #%d 无效", childID)
			}

			course := &model.Course{
				FamilyID:       familyID,
				ChildUserID:    childID,
				CourseName:     req.CourseName,
				TotalHours:     req.TotalHours,
				RemainingHours: req.TotalHours,
				TotalPrice:     req.TotalPrice,
				PricePerHour:   req.PricePerHour,
				Teacher:        req.Teacher,
				Location:       req.Location,
			}
			if err := tx.Create(course).Error; err != nil {
				return err
			}
			if req.TotalHours > 0 {
				trans := &model.CourseTransaction{
					CourseID:        course.ID,
					ChangeAmount:    req.TotalHours,
					TransactionType: "add",
					TransactionDate: time.Now(),
					Note:            "初始购买",
					PaidAmount:      req.TotalPrice,
				}
				if err := tx.Create(trans).Error; err != nil {
					return err
				}
			}
			courses = append(courses, *course)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	s.fillChildNames(familyID, courses)
	return courses, nil
}
