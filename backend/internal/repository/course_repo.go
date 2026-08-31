package repository

import (
	"family-planner/backend/internal/model"

	"gorm.io/gorm"
)

type CourseRepo struct {
	db *gorm.DB
}

func NewCourseRepo(db *gorm.DB) *CourseRepo {
	return &CourseRepo{db: db}
}

func (r *CourseRepo) Create(course *model.Course) error {
	return r.db.Create(course).Error
}

func (r *CourseRepo) FindByID(id uint) (*model.Course, error) {
	var course model.Course
	err := r.db.First(&course, id).Error
	return &course, err
}

func (r *CourseRepo) FindByChildName(childName string) ([]model.Course, error) {
	var courses []model.Course
	err := r.db.Where("child_name = ?", childName).Find(&courses).Error
	return courses, err
}

func (r *CourseRepo) Update(course *model.Course) error {
	// 关键修复：忽略 Schedules 关联
	return r.db.Model(course).Omit("Schedules").Updates(course).Error
}

func (r *CourseRepo) Delete(id uint) error {
	return r.db.Delete(&model.Course{}, id).Error
}

// Restore 恢复软删除的课程
func (r *CourseRepo) Restore(id uint) error {
    return r.db.Unscoped().Model(&model.Course{}).Where("id = ?", id).Update("deleted_at", nil).Error
}

// ForceDelete 永久删除课程
func (r *CourseRepo) ForceDelete(id uint) error {
    return r.db.Unscoped().Delete(&model.Course{}, id).Error
}

func (r *CourseRepo) CreateTransaction(tx *model.CourseTransaction) error {
	return r.db.Create(tx).Error
}

func (r *CourseRepo) GetTransactions(courseID uint) ([]model.CourseTransaction, error) {
	var txs []model.CourseTransaction
	err := r.db.Where("course_id = ?", courseID).Order("transaction_date DESC").Find(&txs).Error
	return txs, err
}
