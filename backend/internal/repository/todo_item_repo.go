package repository

import (
	"family-planner/backend/internal/model"

	"gorm.io/gorm"
)

type TodoItemRepo struct{ db *gorm.DB }

func NewTodoItemRepo(db *gorm.DB) *TodoItemRepo { return &TodoItemRepo{db: db} }

func (r *TodoItemRepo) CreateBatch(items []model.TodoItem) error {
	if len(items) == 0 {
		return nil
	}
	return r.db.Create(&items).Error
}

func (r *TodoItemRepo) ListByTodoID(todoID uint) ([]model.TodoItem, error) {
	var list []model.TodoItem
	err := r.db.Where("todo_id = ?", todoID).Order("sort_order ASC, id ASC").Find(&list).Error
	return list, err
}

func (r *TodoItemRepo) FindByID(id uint) (*model.TodoItem, error) {
	var item model.TodoItem
	err := r.db.First(&item, id).Error
	return &item, err
}

func (r *TodoItemRepo) Update(item *model.TodoItem) error {
	return r.db.Save(item).Error
}

func (r *TodoItemRepo) Delete(id uint) error {
	return r.db.Delete(&model.TodoItem{}, id).Error
}

func (r *TodoItemRepo) ToggleComplete(id uint, completed bool) error {
	updates := map[string]interface{}{"completed": completed}
	if completed {
		updates["completed_at"] = gorm.Expr("NOW()")
	} else {
		updates["completed_at"] = nil
	}
	return r.db.Model(&model.TodoItem{}).Where("id = ?", id).Updates(updates).Error
}

func (r *TodoItemRepo) DeleteByTodoID(todoID uint) error {
	return r.db.Where("todo_id = ?", todoID).Delete(&model.TodoItem{}).Error
}

// CheckAllCompleted 检查该待办下是否所有子任务都已完成
func (r *TodoItemRepo) CheckAllCompleted(todoID uint) (bool, error) {
	var total int64
	var completed int64
	err := r.db.Model(&model.TodoItem{}).Where("todo_id = ?", todoID).Count(&total).Error
	if err != nil || total == 0 {
		return false, err
	}

	err = r.db.Model(&model.TodoItem{}).Where("todo_id = ? AND completed = ?", todoID, true).Count(&completed).Error
	return total == completed, err
}

// ToggleAllByTodoID 批量更新某个待办下所有子任务的状态
func (r *TodoItemRepo) ToggleAllByTodoID(todoID uint, completed bool) error {
	updates := map[string]interface{}{"completed": completed}
	if completed {
		updates["completed_at"] = gorm.Expr("NOW()")
	} else {
		updates["completed_at"] = nil
	}
	return r.db.Model(&model.TodoItem{}).Where("todo_id = ?", todoID).Updates(updates).Error
}

func (r *TodoItemRepo) BatchUpdate(items []model.TodoItem) error {
	if len(items) == 0 {
		return nil
	}
	return r.db.Save(&items).Error
}
