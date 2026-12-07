package service

import (
	"errors"
	"fmt"
	"time"

	"family-planner/backend/internal/model"
	"family-planner/backend/internal/modules/course/dto"
	"family-planner/backend/internal/shared/contract"
	"family-planner/backend/internal/util"
)

type CourseService struct {
	repo     contract.CourseRepository
	userRepo contract.UserRepository
}

func NewCourseService(repo contract.CourseRepository, userRepo contract.UserRepository) *CourseService {
	return &CourseService{repo: repo, userRepo: userRepo}
}

func (s *CourseService) GetByChildUser(familyID, childUserID uint) ([]dto.CourseResponse, error) {
	courses, err := s.repo.FindByChildUser(familyID, childUserID)
	if err != nil {
		return nil, err
	}
	return dto.ToCourseResponses(courses), nil
}

func (s *CourseService) GetByID(familyID, id uint) (*dto.CourseResponse, error) {
	course, err := s.repo.FindByID(familyID, id)
	if err != nil {
		return nil, errors.New("课程不存在")
	}
	return dto.ToCourseResponse(course), nil
}

func (s *CourseService) Update(familyID, id uint, req dto.UpdateCourseReq) error {
	course, err := s.repo.FindByID(familyID, id)
	if err != nil {
		return errors.New("课程不存在或无权访问")
	}

	// 只更新允许修改的元数据字段
	course.CourseName = req.CourseName
	course.Teacher = req.Teacher
	course.Location = req.Location
	if req.PeriodStart != nil {
		course.PeriodStart = req.PeriodStart
	}
	if req.PeriodEnd != nil {
		course.PeriodEnd = req.PeriodEnd
	}

	// ⚠️ 注意：绝不在这里更新 TotalHours, RemainingHours, TotalPrice, PricePerHour
	// 这些字段只能通过 AddHours / ConsumeHours / UpdateTransaction 触发 recalculate 来更新

	return s.repo.Update(course)
}

func (s *CourseService) Delete(familyID, id uint) error {
	return s.repo.Delete(familyID, id)
}

func (s *CourseService) AddHours(familyID, courseID uint, addAmount float64, transType string, paidAmount float64, note, dateStr string) error {
	if addAmount <= 0 {
		return errors.New("add amount must be positive")
	}
	if _, err := s.repo.FindByID(familyID, courseID); err != nil {
		return errors.New("课程不存在或无权访问")
	}
	t, err := util.ParseDateTimeOrNow(dateStr)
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
	t, err := util.ParseDateTimeOrNow(dateStr)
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

// ListByFamily 查询家庭全部课程
func (s *CourseService) ListByFamily(familyID uint) ([]dto.CourseResponse, error) {
	courses, err := s.repo.ListByFamily(familyID)
	if err != nil {
		return nil, err
	}
	return dto.ToCourseResponses(courses), nil
}

// BatchCreate 为多个孩子批量创建同名课程
func (s *CourseService) BatchCreate(familyID uint, req dto.BatchCreateCourseReq) ([]dto.CourseResponse, error) {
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

	var courses []model.Course
	// ⬇️ 使用接口的 Transaction 方法
	err := s.repo.Transaction(func(txRepo contract.CourseRepository) error {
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
			} else {
				course.TotalHours = req.TotalHours
				course.RemainingHours = req.TotalHours
				course.PricePerHour = req.PricePerHour
			}

			// ⬇️ 使用 txRepo
			if err := txRepo.Create(course); err != nil {
				return err
			}

			if req.CourseType == "hourly" && req.TotalHours > 0 {
				trans := &model.CourseTransaction{
					CourseID:        course.ID,
					ChangeAmount:    req.TotalHours,
					TransactionType: "add",
					TransactionDate: util.Now(),
					Note:            "初始购买",
					PaidAmount:      req.TotalPrice,
				}
				if err := txRepo.CreateTransaction(trans); err != nil {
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
	var courseIDs []uint
	for _, c := range courses {
		courseIDs = append(courseIDs, c.ID)
	}

	// 使用 FindByIDs 重新查出带有 ChildUser 的模型
	loadedCourses, _ := s.repo.FindByIDs(familyID, courseIDs)

	return dto.ToCourseResponses(loadedCourses), nil
}

// ============ 周期卡打卡 ============

// CheckIn 周期卡打卡
func (s *CourseService) CheckIn(familyID, currentUserID, courseID uint, req dto.CheckInReq) (*model.CourseVisit, error) {
	// 查课程
	course, err := s.repo.FindByID(familyID, courseID)
	if err != nil {
		return nil, errors.New("课程不存在")
	}
	if course.CourseType != "period" {
		return nil, errors.New("该课程不是周期卡，不能打卡")
	}

	// 检查是否在有效期内 (当前时间)
	today := util.Now()
	if course.PeriodStart != nil && today.Before(*course.PeriodStart) {
		return nil, errors.New("课程尚未开始")
	}
	if course.PeriodEnd != nil && today.After(course.PeriodEnd.AddDate(0, 0, 1)) {
		return nil, errors.New("课程已过期")
	}

	// ⬇️ 解析打卡日期（原本在 Handler 的逻辑）
	var visitDate time.Time
	if req.VisitDate == "" {
		visitDate = util.Now()
	} else {
		visitDate, err = util.ParseDateTime(req.VisitDate)
		if err != nil {
			return nil, errors.New("日期格式错误")
		}
	}
	visitDate = util.StartOfDay(visitDate)

	if course.PeriodStart != nil && visitDate.Before(*course.PeriodStart) {
		return nil, errors.New("打卡日期早于课程开始日期")
	}
	if course.PeriodEnd != nil && visitDate.After(*course.PeriodEnd) {
		return nil, errors.New("打卡日期晚于课程结束日期")
	}

	// 一天一次检查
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

func (s *CourseService) GetVisitStats(familyID, courseID uint) (*dto.VisitStatsResponse, error) {
	course, err := s.repo.FindByID(familyID, courseID)
	if err != nil {
		return nil, errors.New("课程不存在")
	}
	if course.CourseType != "period" {
		return nil, errors.New("不是周期卡")
	}

	totalVisits, _ := s.repo.CountVisits(courseID)

	stats := &dto.VisitStatsResponse{TotalVisits: totalVisits}

	if course.PeriodStart != nil && course.PeriodEnd != nil {
		totalDays := int64(course.PeriodEnd.Sub(*course.PeriodStart).Hours()/24) + 1
		today := util.Now()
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
func (s *CourseService) ListWithFilter(familyID, childUserID uint, remainingFilter, courseType string) ([]dto.CourseResponse, error) {
	courses, err := s.repo.ListWithFilter(familyID, childUserID, remainingFilter, courseType)
	if err != nil {
		return nil, err
	}
	return dto.ToCourseResponses(courses), nil
}
