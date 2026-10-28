package service

import (
	"errors"
	"time"

	"family-planner/backend/internal/model"
	"family-planner/backend/internal/service/contract"

	"gorm.io/gorm"
)

// ==========================================
// 1. Fake UserRepo
// ==========================================
type FakeUserRepo struct {
	Users map[uint]*model.User
}

func (f *FakeUserRepo) Create(u *model.User) error { f.Users[u.ID] = u; return nil }
func (f *FakeUserRepo) FindByUsername(username string) (*model.User, error) {
	for _, u := range f.Users {
		if u.Username == username {
			return u, nil
		}
	}
	return nil, errors.New("not found")
}
func (f *FakeUserRepo) FindByID(id uint) (*model.User, error) {
	if u, ok := f.Users[id]; ok {
		return u, nil
	}
	return nil, errors.New("not found")
}
func (f *FakeUserRepo) FindByFamily(familyID uint, roleFilter string) ([]model.User, error) {
	return nil, nil
}
func (f *FakeUserRepo) Update(u *model.User) error { f.Users[u.ID] = u; return nil }
func (f *FakeUserRepo) Delete(id uint) error       { delete(f.Users, id); return nil }

// ==========================================
// 2. Fake CourseRepo
// ==========================================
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

func (f *FakeCourseRepo) GetDB() *gorm.DB { return nil }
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
func (f *FakeCourseRepo) Update(c *model.Course) error                       { f.Courses[c.ID] = c; return nil }
func (f *FakeCourseRepo) Delete(familyID, id uint) error                     { delete(f.Courses, id); return nil }
func (f *FakeCourseRepo) Restore(familyID, id uint) error                    { return nil }
func (f *FakeCourseRepo) ForceDelete(familyID, id uint) error                { return nil }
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
func (f *FakeCourseRepo) FindDeletedTransactionByID(id uint) (*model.CourseTransaction, error) {
	return nil, nil
}
func (f *FakeCourseRepo) UpdateTransaction(tx *model.CourseTransaction) error { return nil }
func (f *FakeCourseRepo) DeleteTransaction(id uint) error                     { return nil }
func (f *FakeCourseRepo) RestoreTransaction(id uint) error                    { return nil }
func (f *FakeCourseRepo) ConsumeHoursDirect(familyID, courseID uint, amount float64, note string, childUserID uint, transactionDate time.Time) error {
	return nil
}

func (f *FakeCourseRepo) HasVisitOnDate(courseID uint, date time.Time) (bool, error) {
	for _, v := range f.Visits {
		if v.CourseID == courseID && v.VisitDate.Equal(date) {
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
func (f *FakeCourseRepo) DeleteVisit(familyID, id uint) error      { return nil }

// ==========================================
// 3. Fake Todo Repo & TodoItem Repo
// ==========================================
type FakeTodoRepo struct {
	Todos     map[uint]*model.Todo
	Templates map[uint]*model.TodoTemplate
	NextID    uint
}

func (f *FakeTodoRepo) GetDB() *gorm.DB { return nil }
func (f *FakeTodoRepo) CreateTodo(t *model.Todo, tagIDs []uint) error {
	t.ID = f.NextID
	f.NextID++
	f.Todos[t.ID] = t
	return nil
}
func (f *FakeTodoRepo) FindTodoByID(familyID, id uint) (*model.Todo, error) {
	t, ok := f.Todos[id]
	if !ok || t.FamilyID != familyID {
		return nil, errors.New("not found")
	}
	return t, nil
}
func (f *FakeTodoRepo) UpdateFields(id uint, fields map[string]interface{}) error { return nil }
func (f *FakeTodoRepo) CompleteTodo(familyID, id uint, completed bool) error {
	if t, ok := f.Todos[id]; ok {
		t.Completed = completed
		return nil
	}
	return errors.New("not found")
}
func (f *FakeTodoRepo) AbandonTodo(familyID, id uint, abandoned bool) error {
	if t, ok := f.Todos[id]; ok {
		t.Abandoned = abandoned
		return nil
	}
	return errors.New("not found")
}

// 其他空实现：
func (f *FakeTodoRepo) CreateCategory(cat *model.TodoCategory) error               { return nil }
func (f *FakeTodoRepo) ListCategories(familyID uint) ([]model.TodoCategory, error) { return nil, nil }
func (f *FakeTodoRepo) FindCategoryByID(familyID, id uint) (*model.TodoCategory, error) {
	return nil, errors.New("not found")
}
func (f *FakeTodoRepo) UpdateCategory(cat *model.TodoCategory) error { return nil }
func (f *FakeTodoRepo) DeleteCategory(familyID, id uint) error       { return nil }
func (f *FakeTodoRepo) FindDefaultCategory(familyID uint) (*model.TodoCategory, error) {
	return nil, nil
}
func (f *FakeTodoRepo) EnsureDefaultCategory(familyID uint) (*model.TodoCategory, error) {
	cat := &model.TodoCategory{}
	cat.ID = 99 // 单独赋值，绕过字面量限制
	return cat, nil
}
func (f *FakeTodoRepo) CreateTag(tag *model.TodoTag) error              { return nil }
func (f *FakeTodoRepo) ListTags(familyID uint) ([]model.TodoTag, error) { return nil, nil }
func (f *FakeTodoRepo) FindTagByID(familyID, id uint) (*model.TodoTag, error) {
	return nil, errors.New("not found")
}
func (f *FakeTodoRepo) UpdateTag(tag *model.TodoTag) error { return nil }
func (f *FakeTodoRepo) DeleteTag(familyID, id uint) error  { return nil }
func (f *FakeTodoRepo) ListTodos(familyID, currentUserID uint, f2 contract.TodoFilter) ([]model.Todo, error) {
	return nil, nil
}
func (f *FakeTodoRepo) ReplaceTags(todoID uint, tagIDs []uint) error { return nil }
func (f *FakeTodoRepo) DeleteTodo(familyID, id uint) error           { return nil }
func (f *FakeTodoRepo) MarkPointsAwarded(id uint) error              { return nil }
func (f *FakeTodoRepo) ResetPointsAwarded(id uint) error             { return nil }
func (f *FakeTodoRepo) HasPendingInstance(familyID, templateID, excludeID uint) (bool, error) {
	return false, nil
}
func (f *FakeTodoRepo) DeletePendingByTemplate(familyID, templateID, excludeID uint) error {
	return nil
}
func (f *FakeTodoRepo) CreateTemplate(tpl *model.TodoTemplate) error {
	tpl.ID = 1
	f.Templates[1] = tpl
	return nil
}
func (f *FakeTodoRepo) ListTemplates(familyID uint) ([]model.TodoTemplate, error) { return nil, nil }
func (f *FakeTodoRepo) FindTemplateByID(familyID, id uint) (*model.TodoTemplate, error) {
	tpl, ok := f.Templates[id]
	if !ok || tpl.FamilyID != familyID {
		return nil, errors.New("not found")
	}
	return tpl, nil
}
func (f *FakeTodoRepo) UpdateTemplate(tpl *model.TodoTemplate) error                      { return nil }
func (f *FakeTodoRepo) UpdateTemplateFields(id uint, fields map[string]interface{}) error { return nil }
func (f *FakeTodoRepo) DeleteTemplate(familyID, id uint) error                            { return nil }
func (f *FakeTodoRepo) CreateAttachment(att *model.TodoAttachment) error                  { return nil }
func (f *FakeTodoRepo) ListAttachments(todoID uint) ([]model.TodoAttachment, error)       { return nil, nil }
func (f *FakeTodoRepo) FindAttachmentByID(familyID, id uint) (*model.TodoAttachment, error) {
	return nil, errors.New("not found")
}
func (f *FakeTodoRepo) CountAttachments(todoID uint) (int64, error) { return 0, nil }
func (f *FakeTodoRepo) DeleteAttachment(familyID, id uint) error    { return nil }

type FakeTodoItemRepo struct {
	Items map[uint][]model.TodoItem
}

func (f *FakeTodoItemRepo) CreateBatch(items []model.TodoItem) error {
	for _, item := range items {
		f.Items[item.TodoID] = append(f.Items[item.TodoID], item)
	}
	return nil
}
func (f *FakeTodoItemRepo) ListByTodoID(todoID uint) ([]model.TodoItem, error) {
	return f.Items[todoID], nil
}
func (f *FakeTodoItemRepo) FindByID(id uint) (*model.TodoItem, error)           { return nil, nil }
func (f *FakeTodoItemRepo) Update(item *model.TodoItem) error                   { return nil }
func (f *FakeTodoItemRepo) Delete(id uint) error                                { return nil }
func (f *FakeTodoItemRepo) ToggleComplete(id uint, completed bool) error        { return nil }
func (f *FakeTodoItemRepo) DeleteByTodoID(todoID uint) error                    { delete(f.Items, todoID); return nil }
func (f *FakeTodoItemRepo) CheckAllCompleted(todoID uint) (bool, error)         { return true, nil }
func (f *FakeTodoItemRepo) ToggleAllByTodoID(todoID uint, completed bool) error { return nil }

// ==========================================
// 4. 其他空实现 (Fragment, Point, Pending 等)
// ==========================================
type FakeFragmentRepo struct {
	Rules []model.FragmentRule
	Logs  []model.FragmentLog
}

func (f *FakeFragmentRepo) CreateType(t *model.FragmentType) error                { return nil }
func (f *FakeFragmentRepo) ListTypes(familyID uint) ([]model.FragmentType, error) { return nil, nil }
func (f *FakeFragmentRepo) FindTypeByID(familyID, id uint) (*model.FragmentType, error) {
	return nil, nil
}
func (f *FakeFragmentRepo) UpdateType(t *model.FragmentType) error                { return nil }
func (f *FakeFragmentRepo) DeleteType(familyID, id uint) error                    { return nil }
func (f *FakeFragmentRepo) CreateRule(rule *model.FragmentRule) error             { return nil }
func (f *FakeFragmentRepo) ListRules(familyID uint) ([]model.FragmentRule, error) { return nil, nil }
func (f *FakeFragmentRepo) FindRuleByID(familyID, id uint) (*model.FragmentRule, error) {
	return nil, nil
}
func (f *FakeFragmentRepo) FindRulesByTemplate(familyID, templateID uint) ([]model.FragmentRule, error) {
	var res []model.FragmentRule
	for _, r := range f.Rules {
		if r.TodoTemplateID == templateID {
			res = append(res, r)
		}
	}
	return res, nil
}
func (f *FakeFragmentRepo) UpdateRule(rule *model.FragmentRule) error { return nil }
func (f *FakeFragmentRepo) DeleteRule(familyID, id uint) error        { return nil }
func (f *FakeFragmentRepo) CreateLog(log *model.FragmentLog) error {
	f.Logs = append(f.Logs, *log)
	return nil
}
func (f *FakeFragmentRepo) HasLogForSource(sourceType string, sourceID uint) (bool, error) {
	for _, l := range f.Logs {
		if l.SourceType == sourceType && l.SourceID == sourceID {
			return true, nil
		}
	}
	return false, nil
}
func (f *FakeFragmentRepo) GetBalances(familyID, childUserID uint) (map[uint]int, error) {
	return nil, nil
}
func (f *FakeFragmentRepo) ListLogs(familyID, childUserID uint, typeID uint, limit int) ([]model.FragmentLog, error) {
	return nil, nil
}
func (f *FakeFragmentRepo) DeleteLogsForSource(sourceType string, sourceID uint) error {
	var newLogs []model.FragmentLog
	for _, l := range f.Logs {
		if l.SourceType != sourceType || l.SourceID != sourceID {
			newLogs = append(newLogs, l)
		}
	}
	f.Logs = newLogs
	return nil
}

type FakePointRepo struct {
	Logs []model.RewardPointLog
}

func (f *FakePointRepo) CreateLog(log *model.RewardPointLog) error {
	f.Logs = append(f.Logs, *log)
	return nil
}
func (f *FakePointRepo) GetBalance(familyID, childUserID uint) (int, error) { return 0, nil }
func (f *FakePointRepo) ListLogs(familyID, childUserID uint, limit int) ([]model.RewardPointLog, error) {
	return f.Logs, nil
}
func (f *FakePointRepo) HasLogForTodo(todoID uint) (bool, error) {
	for _, l := range f.Logs {
		if l.TodoID == todoID {
			return true, nil
		}
	}
	return false, nil
}
func (f *FakePointRepo) DeleteLogsForTodo(todoID uint) error {
	var newLogs []model.RewardPointLog
	for _, l := range f.Logs {
		if l.TodoID != todoID {
			newLogs = append(newLogs, l)
		}
	}
	f.Logs = newLogs
	return nil
}

// ... PendingConsumption, FamilySettings, Workout, RewardCredit 的 Fake 可以按需补充，以上代码足以让 Course 和 Todo 的 Service 测试跑起来。
