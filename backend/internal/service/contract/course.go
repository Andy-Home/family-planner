package contract

import (
	"time"

	"family-planner/backend/internal/model"
)

type CourseRepository interface {
	Transaction(fn func(txRepo CourseRepository) error) error

	Create(course *model.Course) error
	FindByID(familyID, id uint) (*model.Course, error)
	FindByIDs(familyID uint, ids []uint) ([]model.Course, error)
	FindByChildUser(familyID, childUserID uint) ([]model.Course, error)
	Update(course *model.Course) error
	Delete(familyID, id uint) error
	ListByFamily(familyID uint) ([]model.Course, error)
	ListWithFilter(familyID, childUserID uint, remainingFilter, courseType string) ([]model.Course, error)

	CreateTransaction(tx *model.CourseTransaction) error
	GetTransactions(courseID uint) ([]model.CourseTransaction, error)
	FindTransactionByID(id uint) (*model.CourseTransaction, error)
	UpdateTransaction(tx *model.CourseTransaction) error
	DeleteTransaction(id uint) error
	ConsumeHoursDirect(familyID, courseID uint, amount float64, note string, childUserID uint, transactionDate time.Time) error

	HasVisitOnDate(courseID uint, date time.Time) (bool, error)
	CreateVisit(visit *model.CourseVisit) error
	ListVisits(courseID uint, limit int) ([]model.CourseVisit, error)
	CountVisits(courseID uint) (int64, error)
	DeleteVisit(familyID, id uint) error
}
