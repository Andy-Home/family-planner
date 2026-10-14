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
	CourseType   string  // hourly / period
	TotalHours   float64 // hourly 用
	TotalPrice   float64
	PricePerHour float64    // hourly 用
	PeriodStart  *time.Time // period 用
	PeriodEnd    *time.Time // period 用
	Teacher      string
	Location     string
}

// BatchCreate 为多个孩子批量创建同名课程
func (s *CourseService) BatchCreate(familyID uint, req BatchCreateReq) ([]model.Course, error) {
	if len(req.ChildUserIDs) == 0 {
		return nil, errors.New("至少选择一个孩子")
	}
	if req.CourseType != "hourly" && req.CourseType != "period" {
		return nil, errors.New("无效的课程类型")
	}
	if req.CourseType == "hourly" && req.TotalHours <= 0 {
		return nil, errors.New("课时卡必须指定总课时")
	}
	if req.CourseType == "period" && (req.PeriodStart == nil || req.PeriodEnd == nil) {
		return nil, errors.New("周期卡必须指定开始和结束日期")
	}

	//检查同名课程

	var courses []model.Course
	err := s.repo.GetDB().Transaction(func(tx *gorm.DB) error {
		for _, childID := range req.ChildUserIDs {
			u, err := s.userRepo.FindByID(childID)
			if err != nil || u.FamilyID != familyID {
				return fmt.Errorf("孩子 #%d 无效", childID)
			}

			course := &model.Course{
				FamilyID:    familyID,
				ChildUserID: childID,
				CourseName:  req.CourseName,
				CourseType:  req.CourseType,
				TotalPrice:  req.TotalPrice,
				Teacher:     req.Teacher,
				Location:    req.Location,
			}

			if req.CourseType == "period" {
				course.PeriodStart = req.PeriodStart
				course.PeriodEnd = req.PeriodEnd
				// 周期卡的课时字段全为 0
			} else {
				course.TotalHours = req.TotalHours
				course.RemainingHours = req.TotalHours
				course.PricePerHour = req.PricePerHour
			}

			if err := tx.Create(course).Error; err != nil {
				return err
			}

			// 只有课时卡才生成初始购买交易
			if req.CourseType == "hourly" && req.TotalHours > 0 {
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

// ============ 周期卡打卡 ============

// CheckInReq 打卡请求
type CheckInReq struct {
	VisitDate time.Time
	Note      string
}

// CheckIn 周期卡打卡
func (s *CourseService) CheckIn(familyID, currentUserID, courseID uint, req CheckInReq) (*model.CourseVisit, error) {
	// 查课程
	course, err := s.repo.FindByID(familyID, courseID)
	if err != nil {
		return nil, errors.New("课程不存在")
	}
	if course.CourseType != "period" {
		return nil, errors.New("该课程不是周期卡，不能打卡")
	}

	// 检查是否在有效期内
	today := time.Now()
	if course.PeriodStart != nil && today.Before(*course.PeriodStart) {
		return nil, errors.New("课程尚未开始")
	}
	if course.PeriodEnd != nil && today.After(course.PeriodEnd.AddDate(0, 0, 1)) {
		return nil, errors.New("课程已过期")
	}

	// 补录日期也不能超出有效期
	visitDate := req.VisitDate
	if visitDate.IsZero() {
		visitDate = time.Now()
	}
	// 归一化到当天 0 点
	visitDate = time.Date(visitDate.Year(), visitDate.Month(), visitDate.Day(), 0, 0, 0, 0, visitDate.Location())

	if course.PeriodStart != nil && visitDate.Before(*course.PeriodStart) {
		return nil, errors.New("打卡日期早于课程开始日期")
	}
	if course.PeriodEnd != nil && visitDate.After(*course.PeriodEnd) {
		return nil, errors.New("打卡日期晚于课程结束日期")
	}

	// 一天一次检查（预留扩展：将来去掉这段支持一天多次）
	has, err := s.repo.HasVisitOnDate(courseID, visitDate)
	if err != nil {
		return nil, err
	}
	if has {
		return nil, errors.New("该日期已打过卡")
	}

	// 创建记录
	visit := &model.CourseVisit{
		FamilyID:    familyID,
		CourseID:    courseID,
		ChildUserID: course.ChildUserID,
		VisitDate:   visitDate,
		Note:        req.Note,
		RecordedBy:  currentUserID,
		SourceType:  "manual",
	}
	if err := s.repo.CreateVisit(visit); err != nil {
		return nil, err
	}
	return visit, nil
}

// ListVisits 查课程的打卡记录
func (s *CourseService) ListVisits(familyID, courseID uint, limit int) ([]model.CourseVisit, error) {
	if _, err := s.repo.FindByID(familyID, courseID); err != nil {
		return nil, errors.New("课程不存在或无权访问")
	}
	return s.repo.ListVisits(courseID, limit)
}

// DeleteVisit 删除打卡记录
func (s *CourseService) DeleteVisit(familyID, courseID, visitID uint) error {
	if _, err := s.repo.FindByID(familyID, courseID); err != nil {
		return errors.New("课程不存在或无权访问")
	}
	return s.repo.DeleteVisit(familyID, visitID)
}

// GetVisitStats 打卡统计
type VisitStats struct {
	TotalVisits   int64   `json:"TotalVisits"`
	TotalDays     int64   `json:"TotalDays"`
	RemainingDays int64   `json:"RemainingDays"`
	ProgressPct   float64 `json:"ProgressPct"` // 有效期进度 0-100
}

func (s *CourseService) GetVisitStats(familyID, courseID uint) (*VisitStats, error) {
	course, err := s.repo.FindByID(familyID, courseID)
	if err != nil {
		return nil, errors.New("课程不存在")
	}
	if course.CourseType != "period" {
		return nil, errors.New("不是周期卡")
	}

	totalVisits, _ := s.repo.CountVisits(courseID)

	stats := &VisitStats{TotalVisits: totalVisits}

	if course.PeriodStart != nil && course.PeriodEnd != nil {
		totalDays := int64(course.PeriodEnd.Sub(*course.PeriodStart).Hours()/24) + 1
		today := time.Now()
		if today.After(*course.PeriodEnd) {
			stats.RemainingDays = 0
			stats.ProgressPct = 100
		} else if today.Before(*course.PeriodStart) {
			stats.RemainingDays = totalDays
			stats.ProgressPct = 0
		} else {
			remaining := int64(course.PeriodEnd.Sub(today).Hours()/24) + 1
			stats.RemainingDays = remaining
			stats.ProgressPct = float64(totalDays-remaining) / float64(totalDays) * 100
		}
		stats.TotalDays = totalDays
	}

	return stats, nil
}

// ListWithFilter 改造（加课程类型过滤）
func (s *CourseService) ListWithFilter(familyID, childUserID uint, remainingFilter, courseType string) ([]model.Course, error) {
	courses, err := s.repo.ListWithFilter(familyID, childUserID, remainingFilter, courseType)
	if err != nil {
		return nil, err
	}
	s.fillChildNames(familyID, courses)
	return courses, nil
}
