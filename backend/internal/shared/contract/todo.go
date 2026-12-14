package contract

import (
	"time"

	"gorm.io/gorm"

	"family-planner/backend/internal/model"
)

// TodoFilter 从 repository 迁移过来
type TodoFilter struct {
	Status     string
	CategoryID uint
	TagID      uint
	AssigneeID uint
	StartDate  string
	EndDate    string
	View       string
}

type TodoRepository interface {
	//TODO: 需要处理
	GetDB() *gorm.DB

	CreateCategory(cat *model.TodoCategory) error
	ListCategories(familyID uint) ([]model.TodoCategory, error)
	FindCategoryByID(familyID, id uint) (*model.TodoCategory, error)
	UpdateCategory(cat *model.TodoCategory) error
	DeleteCategory(familyID, id uint) error
	FindDefaultCategory(familyID uint) (*model.TodoCategory, error)
	EnsureDefaultCategory(familyID uint) (*model.TodoCategory, error)

	CreateTag(tag *model.TodoTag) error
	ListTags(familyID uint) ([]model.TodoTag, error)
	FindTagByID(familyID, id uint) (*model.TodoTag, error)
	UpdateTag(tag *model.TodoTag) error
	DeleteTag(familyID, id uint) error

	CreateTodo(todo *model.Todo, tagIDs []uint) error
	FindTodoByID(familyID, id uint) (*model.Todo, error)
	ListTodos(familyID, currentUserID uint, f TodoFilter) ([]model.Todo, error)
	UpdateFields(id uint, fields map[string]interface{}) error
	ReplaceTags(todoID uint, tagIDs []uint) error
	DeleteTodo(familyID, id uint) error
	CompleteTodo(familyID, id uint, completed bool) error
	AbandonTodo(familyID, id uint, abandoned bool) error
	MarkPointsAwarded(id uint) error
	ResetPointsAwarded(id uint) error
	HasPendingInstance(familyID, templateID, excludeID uint) (bool, error)
	DeletePendingByTemplate(familyID, templateID, excludeID uint) error
	BatchPostpone(familyID uint, before, target time.Time, childUserID uint) (int64, error)

	CreateTemplate(tpl *model.TodoTemplate) error
	ListTemplates(familyID uint) ([]model.TodoTemplate, error)
	FindTemplateByID(familyID, id uint) (*model.TodoTemplate, error)
	UpdateTemplate(tpl *model.TodoTemplate) error
	UpdateTemplateFields(id uint, fields map[string]interface{}) error
	DeleteTemplate(familyID, id uint) error

	CreateAttachment(att *model.TodoAttachment) error
	ListAttachments(todoID uint) ([]model.TodoAttachment, error)
	FindAttachmentByID(familyID, id uint) (*model.TodoAttachment, error)
	CountAttachments(todoID uint) (int64, error)
	DeleteAttachment(familyID, id uint) error
	UpdateAttachmentSortOrders(todoID uint, attachmentIDs []uint) error
	DeleteUncompletedBySource(familyID, planID uint) error
	ExistsBySource(familyID, planID uint, date string) (bool, error)
}

type TodoItemRepository interface {
	CreateBatch(items []model.TodoItem) error
	ListByTodoID(todoID uint) ([]model.TodoItem, error)
	FindByID(id uint) (*model.TodoItem, error)
	Update(item *model.TodoItem) error
	Delete(id uint) error
	ToggleComplete(id uint, completed bool) error
	DeleteByTodoID(todoID uint) error
	CheckAllCompleted(todoID uint) (bool, error)
	ToggleAllByTodoID(todoID uint, completed bool) error
	BatchUpdate(items []model.TodoItem) error
}
