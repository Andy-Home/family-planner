package repository

import (
	"family-planner/backend/internal/model"

	"gorm.io/gorm"
)

type CourseRepo struct{ db *gorm.DB }

func NewCourseRepo(db *gorm.DB) *CourseRepo { return &CourseRepo{db: db} }

func (r *CourseRepo) Create(course *model.Course) error {
	return r.db.Create(course).Error
}

func (r *CourseRepo) FindByID(familyID, id uint) (*model.Course, error) {
	var course model.Course
	err := r.db.Where("family_id = ?", familyID).First(&course, id).Error
	return &course, err
}

func (r *CourseRepo) FindByChildName(familyID uint, childName string) ([]model.Course, error) {
	var courses []model.Course
	err := r.db.Where("family_id = ? AND child_name = ?", familyID, childName).Find(&courses).Error
	return courses, err
}

func (r *CourseRepo) Update(course *model.Course) error {
	return r.db.Model(course).
		Select("TotalHours", "RemainingHours", "ChildName", "CourseName",
			"PricePerHour", "TotalPrice", "Teacher", "Location").
		Updates(course).Error
}

func (r *CourseRepo) Delete(familyID, id uint) error {
	// 先删除关联交易记录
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

// ============ 交易相关（依赖 Course 归属验证） ============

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
