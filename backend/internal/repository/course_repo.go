package repository

import (
	"family-planner/backend/internal/model"
	"time"

	"gorm.io/gorm"
)

type CourseRepo struct{ db *gorm.DB }

func NewCourseRepo(db *gorm.DB) *CourseRepo { return &CourseRepo{db: db} }

func (r *CourseRepo) GetDB() *gorm.DB {
	return r.db
}

func (r *CourseRepo) Create(course *model.Course) error {
	return r.db.Create(course).Error
}

func (r *CourseRepo) FindByID(familyID, id uint) (*model.Course, error) {
	var course model.Course
	err := r.db.Where("family_id = ?", familyID).First(&course, id).Error
	return &course, err
}

func (r *CourseRepo) FindByChildUser(familyID, childUserID uint) ([]model.Course, error) {
	var courses []model.Course
	err := r.db.Where("family_id = ? AND child_user_id = ?", familyID, childUserID).
		Find(&courses).Error
	return courses, err
}

func (r *CourseRepo) Update(course *model.Course) error {
	return r.db.Model(course).
		Select("TotalHours", "RemainingHours", "ChildUserID", "CourseName",
			"PricePerHour", "TotalPrice", "Teacher", "Location").
		Updates(course).Error
}

func (r *CourseRepo) Delete(familyID, id uint) error {
	var course model.Course
	if err := r.db.Where("family_id = ?", familyID).First(&course, id).Error; err != nil {
		return err
	}
	if err := r.db.Where("course_id = ?", id).Delete(&model.CourseTransaction{}).Error; err != nil {
		return err
	}
	return r.db.Delete(&model.Course{}, id).Error
}

func (r *CourseRepo) Restore(familyID, id uint) error {
	var course model.Course
	if err := r.db.Unscoped().Where("family_id = ?", familyID).First(&course, id).Error; err != nil {
		return err
	}
	return r.db.Unscoped().Model(&model.Course{}).Where("id = ?", id).Update("deleted_at", nil).Error
}

func (r *CourseRepo) ForceDelete(familyID, id uint) error {
	var course model.Course
	if err := r.db.Unscoped().Where("family_id = ?", familyID).First(&course, id).Error; err != nil {
		return err
	}
	return r.db.Unscoped().Delete(&model.Course{}, id).Error
}

// ============ 交易相关 ============

func (r *CourseRepo) CreateTransaction(tx *model.CourseTransaction) error {
	return r.db.Create(tx).Error
}

func (r *CourseRepo) GetTransactions(courseID uint) ([]model.CourseTransaction, error) {
	var txs []model.CourseTransaction
	err := r.db.Where("course_id = ?", courseID).
		Order("transaction_date DESC").Find(&txs).Error
	return txs, err
}

func (r *CourseRepo) FindTransactionByID(id uint) (*model.CourseTransaction, error) {
	var tx model.CourseTransaction
	err := r.db.First(&tx, id).Error
	return &tx, err
}

func (r *CourseRepo) FindDeletedTransactionByID(id uint) (*model.CourseTransaction, error) {
	var tx model.CourseTransaction
	err := r.db.Unscoped().First(&tx, id).Error
	return &tx, err
}

func (r *CourseRepo) UpdateTransaction(tx *model.CourseTransaction) error {
	return r.db.Save(tx).Error
}

func (r *CourseRepo) DeleteTransaction(id uint) error {
	return r.db.Delete(&model.CourseTransaction{}, id).Error
}

func (r *CourseRepo) RestoreTransaction(id uint) error {
	return r.db.Unscoped().Model(&model.CourseTransaction{}).
		Where("id = ?", id).Update("deleted_at", nil).Error
}

// ConsumeHoursDirect 直接消耗课时（不经过 Service 的权限校验，用于 PendingConsumption 确认）
func (r *CourseRepo) ConsumeHoursDirect(familyID, courseID uint, amount float64, note string,
	childUserID uint, transactionDate time.Time) error {
	// 查课程
	var course model.Course
	if err := r.db.Where("family_id = ?", familyID).First(&course, courseID).Error; err != nil {
		return err
	}

	// 创建消耗交易
	tx := &model.CourseTransaction{
		CourseID:        courseID,
		ChangeAmount:    -amount,
		TransactionType: "consume",
		TransactionDate: transactionDate,
		Note:            note,
	}
	if err := r.db.Create(tx).Error; err != nil {
		return err
	}

	// 更新课程剩余课时
	return r.db.Model(&model.Course{}).Where("id = ?", courseID).
		Update("remaining_hours", gorm.Expr("remaining_hours - ?", amount)).Error
}

// ListByFamily 查询家庭全部课程（供待确认页使用）
func (r *CourseRepo) ListByFamily(familyID uint) ([]model.Course, error) {
	var courses []model.Course
	err := r.db.Where("family_id = ?", familyID).
		Order("id ASC").Find(&courses).Error
	return courses, err
}

// ListWithFilter 按孩子和剩余课时状态过滤，按剩余课时升序
func (r *CourseRepo) ListWithFilter(familyID, childUserID uint, remainingFilter, courseType string) ([]model.Course, error) {
	var courses []model.Course
	q := r.db.Where("family_id = ?", familyID)
	if childUserID > 0 {
		q = q.Where("child_user_id = ?", childUserID)
	}
	if courseType != "" && courseType != "all" {
		q = q.Where("course_type = ?", courseType)
	}
	switch remainingFilter {
	case "sufficient":
		q = q.Where("course_type = 'period' OR remaining_hours > 3")
	case "low":
		q = q.Where("course_type = 'hourly' AND remaining_hours > 0 AND remaining_hours <= 3")
	case "empty":
		q = q.Where("course_type = 'hourly' AND remaining_hours <= 0")
	}
	err := q.Order("course_type ASC, remaining_hours ASC, id ASC").Find(&courses).Error
	return courses, err
}

// ============ 周期卡打卡 ============

// HasVisitOnDate 检查某天是否已打卡（用于一天一次的限制）
func (r *CourseRepo) HasVisitOnDate(courseID uint, date time.Time) (bool, error) {
	start := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, date.Location())
	end := start.AddDate(0, 0, 1)
	var count int64
	err := r.db.Model(&model.CourseVisit{}).
		Where("course_id = ? AND visit_date >= ? AND visit_date < ?", courseID, start, end).
		Count(&count).Error
	return count > 0, err
}

// CreateVisit 创建打卡记录
func (r *CourseRepo) CreateVisit(visit *model.CourseVisit) error {
	return r.db.Create(visit).Error
}

// FindVisitByID 查打卡记录
func (r *CourseRepo) FindVisitByID(familyID, id uint) (*model.CourseVisit, error) {
	var v model.CourseVisit
	err := r.db.Where("family_id = ?", familyID).First(&v, id).Error
	return &v, err
}

// ListVisits 查课程的打卡记录
func (r *CourseRepo) ListVisits(courseID uint, limit int) ([]model.CourseVisit, error) {
	var list []model.CourseVisit
	q := r.db.Where("course_id = ?", courseID).Order("visit_date DESC")
	if limit > 0 {
		q = q.Limit(limit)
	}
	err := q.Find(&list).Error
	return list, err
}

// CountVisits 统计打卡次数
func (r *CourseRepo) CountVisits(courseID uint) (int64, error) {
	var count int64
	err := r.db.Model(&model.CourseVisit{}).Where("course_id = ?", courseID).Count(&count).Error
	return count, err
}

// DeleteVisit 删除打卡记录
func (r *CourseRepo) DeleteVisit(familyID, id uint) error {
	return r.db.Where("family_id = ?", familyID).Delete(&model.CourseVisit{}, id).Error
}
