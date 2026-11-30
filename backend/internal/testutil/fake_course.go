package testutil

import (
	"errors"
	"time"

	"family-planner/backend/internal/model"
	"family-planner/backend/internal/service/contract"
)

type FakeCourseRepo struct {
	Courses      map[uint]*model.Course
	Transactions map[uint][]model.CourseTransaction
	Visits       []model.CourseVisit
	NextID       uint
}

func NewFakeCourseRepo() *FakeCourseRepo {
	return &FakeCourseRepo{
		Courses:      make(map[uint]*model.Course),
		Transactions: make(map[uint][]model.CourseTransaction),
		NextID:       1,
	}
}

func (f *FakeCourseRepo) Transaction(fn func(txRepo contract.CourseRepository) error) error {
	return fn(f)
}

// FindByIDs 批量查询课程
func (f *FakeCourseRepo) FindByIDs(familyID uint, ids []uint) ([]model.Course, error) {
	var res []model.Course
	for _, id := range ids {
		if c, ok := f.Courses[id]; ok && c.FamilyID == familyID {
			res = append(res, *c)
		}
	}
	return res, nil
}

func (f *FakeCourseRepo) Create(c *model.Course) error {
	c.ID = f.NextID
	f.NextID++
	f.Courses[c.ID] = c
	return nil
}

func (f *FakeCourseRepo) FindByID(familyID, id uint) (*model.Course, error) {
	c, ok := f.Courses[id]
	if !ok || c.FamilyID != familyID {
		return nil, errors.New("not found")
	}
	return c, nil
}

func (f *FakeCourseRepo) FindByChildUser(familyID, childUserID uint) ([]model.Course, error) {
	return nil, nil
}

func (f *FakeCourseRepo) Update(c *model.Course) error { f.Courses[c.ID] = c; return nil }

func (f *FakeCourseRepo) Delete(familyID, id uint) error { delete(f.Courses, id); return nil }

func (f *FakeCourseRepo) ListByFamily(familyID uint) ([]model.Course, error) { return nil, nil }

func (f *FakeCourseRepo) ListWithFilter(familyID, childUserID uint, remainingFilter, courseType string) ([]model.Course, error) {
	return nil, nil
}

func (f *FakeCourseRepo) CreateTransaction(tx *model.CourseTransaction) error {
	tx.ID = f.NextID
	f.NextID++
	f.Transactions[tx.CourseID] = append(f.Transactions[tx.CourseID], *tx)
	return nil
}

func (f *FakeCourseRepo) GetTransactions(courseID uint) ([]model.CourseTransaction, error) {
	return f.Transactions[courseID], nil
}

func (f *FakeCourseRepo) FindTransactionByID(id uint) (*model.CourseTransaction, error) {
	return nil, nil
}

func (f *FakeCourseRepo) UpdateTransaction(tx *model.CourseTransaction) error { return nil }

func (f *FakeCourseRepo) DeleteTransaction(id uint) error { return nil }

func (f *FakeCourseRepo) ConsumeHoursDirect(familyID, courseID uint, amount float64, note string, childUserID uint, transactionDate time.Time) error {
	course, ok := f.Courses[courseID]
	if !ok || course.FamilyID != familyID {
		return errors.New("not found")
	}
	course.RemainingHours -= amount
	return f.CreateTransaction(&model.CourseTransaction{
		CourseID:        courseID,
		ChangeAmount:    -amount,
		TransactionType: "consume",
		TransactionDate: transactionDate,
		Note:            note,
	})
}

func (f *FakeCourseRepo) HasVisitOnDate(courseID uint, date time.Time) (bool, error) {
	target := date.Format("2006-01-02")
	for _, v := range f.Visits {
		if v.CourseID == courseID && v.VisitDate.Format("2006-01-02") == target {
			return true, nil
		}
	}
	return false, nil
}

func (f *FakeCourseRepo) CreateVisit(v *model.CourseVisit) error {
	f.Visits = append(f.Visits, *v)
	return nil
}

func (f *FakeCourseRepo) FindVisitByID(familyID, id uint) (*model.CourseVisit, error) {
	return nil, nil
}

func (f *FakeCourseRepo) ListVisits(courseID uint, limit int) ([]model.CourseVisit, error) {
	return nil, nil
}

func (f *FakeCourseRepo) CountVisits(courseID uint) (int64, error) { return 0, nil }

func (f *FakeCourseRepo) DeleteVisit(familyID, id uint) error { return nil }
