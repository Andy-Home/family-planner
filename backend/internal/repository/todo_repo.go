package repository

import (
	"errors"
	"family-planner/backend/internal/model"

	"gorm.io/gorm"
)

type TodoRepo struct{ db *gorm.DB }

func NewTodoRepo(db *gorm.DB) *TodoRepo { return &TodoRepo{db: db} }

// ============ 分类 ============

func (r *TodoRepo) CreateCategory(cat *model.TodoCategory) error {
	return r.db.Create(cat).Error
}

func (r *TodoRepo) ListCategories(familyID uint) ([]model.TodoCategory, error) {
	var cats []model.TodoCategory
	err := r.db.Where("family_id = ?", familyID).
		Order("sort_order ASC, id ASC").Find(&cats).Error
	return cats, err
}

func (r *TodoRepo) FindCategoryByID(familyID, id uint) (*model.TodoCategory, error) {
	var cat model.TodoCategory
	err := r.db.Where("family_id = ?", familyID).First(&cat, id).Error
	return &cat, err
}

func (r *TodoRepo) UpdateCategory(cat *model.TodoCategory) error {
	return r.db.Save(cat).Error
}

func (r *TodoRepo) DeleteCategory(familyID, id uint) error {
	return r.db.Where("family_id = ?", familyID).Delete(&model.TodoCategory{}, id).Error
}

// ============ 标签 ============

func (r *TodoRepo) CreateTag(tag *model.TodoTag) error {
	return r.db.Create(tag).Error
}

func (r *TodoRepo) ListTags(familyID uint) ([]model.TodoTag, error) {
	var tags []model.TodoTag
	err := r.db.Where("family_id = ?", familyID).Order("id ASC").Find(&tags).Error
	return tags, err
}

func (r *TodoRepo) FindTagByID(familyID, id uint) (*model.TodoTag, error) {
	var tag model.TodoTag
	err := r.db.Where("family_id = ?", familyID).First(&tag, id).Error
	return &tag, err
}

func (r *TodoRepo) DeleteTag(familyID, id uint) error {
	return r.db.Where("family_id = ?", familyID).Delete(&model.TodoTag{}, id).Error
}

// ============ TODO ============

type TodoFilter struct {
	Status     string // all / pending / completed
	CategoryID uint
	TagID      uint
	AssigneeID uint
	StartDate  string
	EndDate    string
	View       string // own / assignee
}

func (r *TodoRepo) ListTodos(familyID, currentUserID uint, f TodoFilter) ([]model.Todo, error) {
	var todos []model.Todo

	q := r.db.Model(&model.Todo{}).
		Preload("Category").
		Preload("Tags").
		Where("todos.family_id = ?", familyID)

	if f.View == "assignee" {
		q = q.Where("todos.assignee_id = ?", currentUserID)
	} else {
		q = q.Where("todos.creator_id = ? OR todos.assignee_id = ?", currentUserID, currentUserID)
	}

	switch f.Status {
	case "pending":
		q = q.Where("todos.completed = ? AND todos.abandoned = ?", false, false)
	case "completed":
		q = q.Where("todos.completed = ?", true)
	case "abandoned":
		q = q.Where("todos.abandoned = ?", true)
	case "active":
		// 未完成且未放弃（新增，用于首页默认列表）
		q = q.Where("todos.completed = ? AND todos.abandoned = ?", false, false)
	}
	// "all" 不加额外条件

	// 其他筛选不变
	if f.CategoryID > 0 {
		q = q.Where("todos.category_id = ?", f.CategoryID)
	}
	if f.AssigneeID > 0 {
		q = q.Where("todos.assignee_id = ?", f.AssigneeID)
	}
	if f.StartDate != "" {
		q = q.Where("todos.due_date >= ?", f.StartDate)
	}
	if f.EndDate != "" {
		q = q.Where("todos.due_date < DATE_ADD(?, INTERVAL 1 DAY)", f.EndDate)
	}
	if f.TagID > 0 {
		q = q.Joins("JOIN todo_tag_relations ttr ON ttr.todo_id = todos.id").
			Where("ttr.todo_tag_id = ?", f.TagID)
	}

	err := q.Order("todos.completed ASC, todos.abandoned ASC, todos.priority DESC, todos.due_date IS NULL, todos.due_date ASC, todos.created_at DESC").
		Find(&todos).Error
	if err != nil {
		return nil, err
	}

	r.fillHasAttachment(todos)
	return todos, nil
}

func (r *TodoRepo) CreateTodo(todo *model.Todo, tagIDs []uint) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(todo).Error; err != nil {
			return err
		}
		if len(tagIDs) > 0 {
			var tags []model.TodoTag
			if err := tx.Where("id IN ?", tagIDs).Find(&tags).Error; err != nil {
				return err
			}
			if err := tx.Model(todo).Association("Tags").Replace(tags); err != nil {
				return err
			}
		}
		return nil
	})
}

func (r *TodoRepo) FindTodoByID(familyID, id uint) (*model.Todo, error) {
	var todo model.Todo
	err := r.db.Preload("Category").Preload("Tags").
		Where("family_id = ?", familyID).First(&todo, id).Error
	if err != nil {
		return &todo, err
	}

	list := []model.Todo{todo}
	r.fillHasAttachment(list)
	todo = list[0]

	return &todo, nil
}

func (r *TodoRepo) UpdateTodo(todo *model.Todo, tagIDs []uint) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		updates := map[string]interface{}{
			"title":                 todo.Title,
			"description":           todo.Description,
			"category_id":           todo.CategoryID,
			"priority":              todo.Priority,
			"due_date":              todo.DueDate,
			"assignee_id":           todo.AssigneeID,
			"completed":             todo.Completed,
			"completed_at":          todo.CompletedAt,
			"abandoned":             todo.Abandoned,
			"abandoned_at":          todo.AbandonedAt,
			"points_per_completion": todo.PointsPerCompletion,
			"is_course_task":        todo.IsCourseTask,
			"linked_course_id":      todo.LinkedCourseID,
			"default_note":          todo.DefaultNote,
		}
		if err := tx.Model(&model.Todo{}).Where("id = ?", todo.ID).Updates(updates).Error; err != nil {
			return err
		}

		if tagIDs != nil {
			var tags []model.TodoTag
			if len(tagIDs) > 0 {
				if err := tx.Where("id IN ?", tagIDs).Find(&tags).Error; err != nil {
					return err
				}
			}
			if err := tx.Model(todo).Association("Tags").Replace(tags); err != nil {
				return err
			}
		}
		return nil
	})
}

func (r *TodoRepo) DeleteTodo(familyID, id uint) error {
	return r.db.Where("family_id = ?", familyID).Delete(&model.Todo{}, id).Error
}

func (r *TodoRepo) CompleteTodo(familyID, id uint, completed bool) error {
	updates := map[string]interface{}{"completed": completed}
	if completed {
		updates["completed_at"] = gorm.Expr("NOW()")
	} else {
		updates["completed_at"] = nil
	}
	return r.db.Model(&model.Todo{}).
		Where("family_id = ? AND id = ?", familyID, id).
		Updates(updates).Error
}

func (r *TodoRepo) AbandonTodo(familyID, id uint, abandoned bool) error {
	updates := map[string]interface{}{"abandoned": abandoned}
	if abandoned {
		updates["abandoned_at"] = gorm.Expr("NOW()")
		// 放弃时同时清空完成状态（避免两个状态共存）
		updates["completed"] = false
		updates["completed_at"] = nil
	} else {
		updates["abandoned_at"] = nil
	}
	return r.db.Model(&model.Todo{}).
		Where("family_id = ? AND id = ?", familyID, id).
		Updates(updates).Error
}

// FindDefaultCategory 查询家庭的默认分类
func (r *TodoRepo) FindDefaultCategory(familyID uint) (*model.TodoCategory, error) {
	var cat model.TodoCategory
	err := r.db.Where("family_id = ? AND is_default = ?", familyID, true).
		First(&cat).Error
	return &cat, err
}

// EnsureDefaultCategory 确保家庭有一个默认分类，不存在则创建
func (r *TodoRepo) EnsureDefaultCategory(familyID uint) (*model.TodoCategory, error) {
	cat, err := r.FindDefaultCategory(familyID)
	if err == nil && cat.ID > 0 {
		return cat, nil
	}
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	// 创建默认分类
	newCat := &model.TodoCategory{
		FamilyID:  familyID,
		Name:      "默认",
		Color:     "#7c3aed",
		Icon:      "📌",
		SortOrder: 0,
		IsDefault: true,
	}
	if err := r.db.Create(newCat).Error; err != nil {
		return nil, err
	}
	return newCat, nil
}

// ============ 模板 ============

func (r *TodoRepo) CreateTemplate(tpl *model.TodoTemplate) error {
	return r.db.Create(tpl).Error
}

func (r *TodoRepo) ListTemplates(familyID uint) ([]model.TodoTemplate, error) {
	var list []model.TodoTemplate
	err := r.db.Where("family_id = ?", familyID).Order("id DESC").Find(&list).Error
	return list, err
}

func (r *TodoRepo) FindTemplateByID(familyID, id uint) (*model.TodoTemplate, error) {
	var tpl model.TodoTemplate
	err := r.db.Where("family_id = ?", familyID).First(&tpl, id).Error
	return &tpl, err
}

func (r *TodoRepo) UpdateTemplate(tpl *model.TodoTemplate) error {
	return r.db.Save(tpl).Error
}

// DeleteTemplate 删除模板，同时删除关联的未完成实例
func (r *TodoRepo) DeleteTemplate(familyID, id uint) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		// 删除未完成实例
		if err := tx.Where("family_id = ? AND template_id = ? AND completed = ?", familyID, id, false).
			Delete(&model.Todo{}).Error; err != nil {
			return err
		}
		// 解除已完成实例的关联（保留记录，TemplateID 置 0）
		if err := tx.Model(&model.Todo{}).
			Where("family_id = ? AND template_id = ?", familyID, id).
			Update("template_id", 0).Error; err != nil {
			return err
		}
		return tx.Where("family_id = ?", familyID).Delete(&model.TodoTemplate{}, id).Error
	})
}

// CountPendingByTemplate 统计某模板下未完成的实例数（排除指定 ID）
func (r *TodoRepo) CountPendingByTemplate(familyID, templateID, excludeID uint) (int64, error) {
	var count int64
	q := r.db.Model(&model.Todo{}).
		Where("family_id = ? AND template_id = ? AND completed = ?",
			familyID, templateID, false)
	if excludeID > 0 {
		q = q.Where("id <> ?", excludeID)
	}
	err := q.Count(&count).Error
	return count, err
}

// DeletePendingByTemplate 删除某模板下未完成的其他实例
func (r *TodoRepo) DeletePendingByTemplate(familyID, templateID, excludeID uint) error {
	return r.db.Where("family_id = ? AND template_id = ? AND completed = ? AND abandoned = ? AND id <> ?",
		familyID, templateID, false, false, excludeID).
		Delete(&model.Todo{}).Error
}

// ============ 附件 ============

func (r *TodoRepo) CreateAttachment(att *model.TodoAttachment) error {
	return r.db.Create(att).Error
}

func (r *TodoRepo) ListAttachments(todoID uint) ([]model.TodoAttachment, error) {
	var list []model.TodoAttachment
	err := r.db.Where("todo_id = ?", todoID).Order("id ASC").Find(&list).Error
	return list, err
}

func (r *TodoRepo) FindAttachmentByID(familyID, id uint) (*model.TodoAttachment, error) {
	var att model.TodoAttachment
	err := r.db.Where("family_id = ?", familyID).First(&att, id).Error
	return &att, err
}

func (r *TodoRepo) CountAttachments(todoID uint) (int64, error) {
	var count int64
	err := r.db.Model(&model.TodoAttachment{}).Where("todo_id = ?", todoID).Count(&count).Error
	return count, err
}

func (r *TodoRepo) DeleteAttachment(familyID, id uint) error {
	return r.db.Where("family_id = ?", familyID).Delete(&model.TodoAttachment{}, id).Error
}

// fillHasAttachment 批量填充 HasAttachment 字段
func (r *TodoRepo) fillHasAttachment(todos []model.Todo) {
	if len(todos) == 0 {
		return
	}
	ids := make([]uint, len(todos))
	for i, t := range todos {
		ids[i] = t.ID
	}

	var withAttIDs []uint
	r.db.Model(&model.TodoAttachment{}).
		Where("todo_id IN ?", ids).
		Distinct("todo_id").
		Pluck("todo_id", &withAttIDs)

	set := make(map[uint]bool, len(withAttIDs))
	for _, id := range withAttIDs {
		set[id] = true
	}
	for i := range todos {
		todos[i].HasAttachment = set[todos[i].ID]
	}
}

// ============ 积分 ============

func (r *TodoRepo) MarkPointsAwarded(id uint) error {
	return r.db.Model(&model.Todo{}).Where("id = ?", id).
		Update("points_awarded", true).Error
}

// HasPendingInstance 检查该模板下是否已有未完成的其他实例
func (r *TodoRepo) HasPendingInstance(familyID, templateID, excludeID uint) (bool, error) {
	var count int64
	err := r.db.Model(&model.Todo{}).
		Where("family_id = ? AND template_id = ? AND completed = ? AND abandoned = ? AND id <> ?",
			familyID, templateID, false, false, excludeID).
		Count(&count).Error
	return count > 0, err
}

// ResetPointsAwarded 重置待办的积分发放标记
func (r *TodoRepo) ResetPointsAwarded(id uint) error {
	return r.db.Model(&model.Todo{}).Where("id = ?", id).
		Update("points_awarded", false).Error
}
