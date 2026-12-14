package testutil

import (
	"errors"
	"time"

	"family-planner/backend/internal/model"
	"family-planner/backend/internal/shared/contract"

	"gorm.io/gorm"
)

// ============ FakeTodoRepo ============

type FakeTodoRepo struct {
	Todos     map[uint]*model.Todo
	Templates map[uint]*model.TodoTemplate
	NextID    uint
}

func NewFakeTodoRepo() *FakeTodoRepo {
	return &FakeTodoRepo{
		Todos:     make(map[uint]*model.Todo),
		Templates: make(map[uint]*model.TodoTemplate),
		NextID:    100,
	}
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

func (f *FakeTodoRepo) CreateCategory(cat *model.TodoCategory) error { return nil }

func (f *FakeTodoRepo) ListCategories(familyID uint) ([]model.TodoCategory, error) {
	return nil, nil
}

func (f *FakeTodoRepo) FindCategoryByID(familyID, id uint) (*model.TodoCategory, error) {
	return nil, nil
}

func (f *FakeTodoRepo) UpdateCategory(cat *model.TodoCategory) error { return nil }

func (f *FakeTodoRepo) DeleteCategory(familyID, id uint) error { return nil }

func (f *FakeTodoRepo) FindDefaultCategory(familyID uint) (*model.TodoCategory, error) {
	return nil, nil
}

func (f *FakeTodoRepo) EnsureDefaultCategory(familyID uint) (*model.TodoCategory, error) {
	cat := &model.TodoCategory{}
	cat.ID = 99
	return cat, nil
}

func (f *FakeTodoRepo) CreateTag(tag *model.TodoTag) error { return nil }

func (f *FakeTodoRepo) ListTags(familyID uint) ([]model.TodoTag, error) { return nil, nil }

func (f *FakeTodoRepo) FindTagByID(familyID, id uint) (*model.TodoTag, error) { return nil, nil }

func (f *FakeTodoRepo) UpdateTag(tag *model.TodoTag) error { return nil }

func (f *FakeTodoRepo) DeleteTag(familyID, id uint) error { return nil }

func (f *FakeTodoRepo) ListTodos(familyID, currentUserID uint, filter contract.TodoFilter) ([]model.Todo, error) {
	return nil, nil
}

func (f *FakeTodoRepo) ReplaceTags(todoID uint, tagIDs []uint) error { return nil }

func (f *FakeTodoRepo) DeleteTodo(familyID, id uint) error {
	delete(f.Todos, id)
	return nil
}

func (f *FakeTodoRepo) BatchPostpone(familyID uint, before, target time.Time, childUserID uint) (int64, error) {

	return 0, nil
}

func (f *FakeTodoRepo) MarkPointsAwarded(id uint) error { return nil }

func (f *FakeTodoRepo) ResetPointsAwarded(id uint) error { return nil }

func (f *FakeTodoRepo) HasPendingInstance(familyID, templateID, excludeID uint) (bool, error) {
	return false, nil
}

func (f *FakeTodoRepo) DeletePendingByTemplate(familyID, templateID, excludeID uint) error {
	return nil
}

func (f *FakeTodoRepo) CreateTemplate(tpl *model.TodoTemplate) error {
	tpl.ID = f.NextID
	f.NextID++
	f.Templates[tpl.ID] = tpl
	return nil
}

func (f *FakeTodoRepo) ListTemplates(familyID uint) ([]model.TodoTemplate, error) {
	return nil, nil
}

func (f *FakeTodoRepo) FindTemplateByID(familyID, id uint) (*model.TodoTemplate, error) {
	tpl, ok := f.Templates[id]
	if !ok || tpl.FamilyID != familyID {
		return nil, errors.New("not found")
	}
	return tpl, nil
}

func (f *FakeTodoRepo) UpdateTemplate(tpl *model.TodoTemplate) error { return nil }

func (f *FakeTodoRepo) UpdateTemplateFields(id uint, fields map[string]interface{}) error {
	return nil
}

func (f *FakeTodoRepo) DeleteTemplate(familyID, id uint) error { return nil }

func (f *FakeTodoRepo) CreateAttachment(att *model.TodoAttachment) error { return nil }

func (f *FakeTodoRepo) ListAttachments(todoID uint) ([]model.TodoAttachment, error) {
	return nil, nil
}

func (f *FakeTodoRepo) FindAttachmentByID(familyID, id uint) (*model.TodoAttachment, error) {
	return nil, nil
}

func (f *FakeTodoRepo) CountAttachments(todoID uint) (int64, error) { return 0, nil }

func (f *FakeTodoRepo) DeleteAttachment(familyID, id uint) error { return nil }

func (r *FakeTodoRepo) UpdateAttachmentSortOrders(todoID uint, attachmentIDs []uint) error {
	return nil
}

// DeleteUncompletedBySource 删除某计划下所有未完成的待办
func (r *FakeTodoRepo) DeleteUncompletedBySource(familyID, planID uint) error {
	for id, t := range r.Todos {
		if t.FamilyID == familyID && t.SourcePlanID == planID && !t.Completed && !t.Abandoned {
			delete(r.Todos, id)
		}
	}
	return nil
}

// ExistsBySource 检查某计划在某日期是否已有待办
func (r *FakeTodoRepo) ExistsBySource(familyID, planID uint, date string) (bool, error) {
	for _, t := range r.Todos {
		if t.FamilyID == familyID && t.SourcePlanID == planID && t.SourcePlanDate == date {
			return true, nil
		}
	}
	return false, nil
}

// CountBySource 统计某计划在某日期的待办数（测试用）
func (f *FakeTodoRepo) CountBySource(familyID, planID uint, date string) int {
	count := 0
	for _, t := range f.Todos {
		if t.FamilyID == familyID && t.SourcePlanID == planID && t.SourcePlanDate == date {
			count++
		}
	}
	return count
}

// FindBySource 查找某计划在某日期的待办（测试用）
func (f *FakeTodoRepo) FindBySource(familyID, planID uint, date string) []*model.Todo {
	var result []*model.Todo
	for _, t := range f.Todos {
		if t.FamilyID == familyID && t.SourcePlanID == planID && t.SourcePlanDate == date {
			result = append(result, t)
		}
	}
	return result
}

// ============ FakeTodoItemRepo ============

type FakeTodoItemRepo struct {
	Items map[uint][]model.TodoItem
}

func NewFakeTodoItemRepo() *FakeTodoItemRepo {
	return &FakeTodoItemRepo{Items: make(map[uint][]model.TodoItem)}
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

func (f *FakeTodoItemRepo) FindByID(id uint) (*model.TodoItem, error) { return nil, nil }

func (f *FakeTodoItemRepo) Update(item *model.TodoItem) error { return nil }

func (f *FakeTodoItemRepo) Delete(id uint) error { return nil }

func (f *FakeTodoItemRepo) ToggleComplete(id uint, completed bool) error { return nil }

func (f *FakeTodoItemRepo) DeleteByTodoID(todoID uint) error {
	delete(f.Items, todoID)
	return nil
}

func (f *FakeTodoItemRepo) CheckAllCompleted(todoID uint) (bool, error) { return true, nil }

func (f *FakeTodoItemRepo) ToggleAllByTodoID(todoID uint, completed bool) error { return nil }

func (f *FakeTodoItemRepo) BatchUpdate(items []model.TodoItem) error {
	if f.Items == nil {
		f.Items = make(map[uint][]model.TodoItem)
	}
	for _, item := range items {
		list := f.Items[item.TodoID]
		updated := false
		for i := range list {
			if list[i].ID == item.ID {
				list[i] = item
				updated = true
				break
			}
		}
		if !updated {
			list = append(list, item)
		}
		f.Items[item.TodoID] = list
	}
	return nil
}
