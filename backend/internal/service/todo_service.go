package service

import (
	"errors"
	"time"

	"family-planner/backend/internal/model"
	"family-planner/backend/internal/repository"
)

type TodoService struct {
	repo     *repository.TodoRepo
	userRepo *repository.UserRepo
}

func NewTodoService(repo *repository.TodoRepo, userRepo *repository.UserRepo) *TodoService {
	return &TodoService{repo: repo, userRepo: userRepo}
}

// ============ 分类 ============

type CategoryReq struct {
	Name      string
	Color     string
	Icon      string
	SortOrder int
}

func (s *TodoService) CreateCategory(familyID uint, req CategoryReq) (*model.TodoCategory, error) {
	cat := &model.TodoCategory{
		FamilyID:  familyID,
		Name:      req.Name,
		Color:     req.Color,
		Icon:      req.Icon,
		SortOrder: req.SortOrder,
	}
	if err := s.repo.CreateCategory(cat); err != nil {
		return nil, err
	}
	return cat, nil
}

func (s *TodoService) ListCategories(familyID uint) ([]model.TodoCategory, error) {
	return s.repo.ListCategories(familyID)
}

func (s *TodoService) UpdateCategory(familyID, id uint, req CategoryReq) error {
	cat, err := s.repo.FindCategoryByID(familyID, id)
	if err != nil {
		return errors.New("分类不存在")
	}
	cat.Name = req.Name
	cat.Color = req.Color
	cat.Icon = req.Icon
	cat.SortOrder = req.SortOrder
	return s.repo.UpdateCategory(cat)
}

func (s *TodoService) DeleteCategory(familyID, id uint) error {
	cat, err := s.repo.FindCategoryByID(familyID, id)
	if err != nil {
		return errors.New("分类不存在")
	}
	if cat.IsDefault {
		return errors.New("默认分类不能删除")
	}
	return s.repo.DeleteCategory(familyID, id)
}

// ============ 标签 ============

func (s *TodoService) CreateTag(familyID uint, name, color string) (*model.TodoTag, error) {
	tag := &model.TodoTag{FamilyID: familyID, Name: name, Color: color}
	if err := s.repo.CreateTag(tag); err != nil {
		return nil, err
	}
	return tag, nil
}

func (s *TodoService) ListTags(familyID uint) ([]model.TodoTag, error) {
	return s.repo.ListTags(familyID)
}

func (s *TodoService) DeleteTag(familyID, id uint) error {
	return s.repo.DeleteTag(familyID, id)
}

// ============ TODO ============

type CreateTodoReq struct {
	Title       string
	Description string
	CategoryID  uint
	Priority    int
	DueDate     *time.Time
	AssigneeID  uint
	TagIDs      []uint
}

func (s *TodoService) CreateTodo(familyID, creatorID uint, req CreateTodoReq) (*model.Todo, error) {
	// 校验承担人属于同一家庭
	assignee, err := s.userRepo.FindByID(req.AssigneeID)
	if err != nil || assignee.FamilyID != familyID {
		return nil, errors.New("承担人无效")
	}

	// 分类处理：0 归并到默认分类
	categoryID := req.CategoryID
	if categoryID == 0 {
		defCat, err := s.repo.EnsureDefaultCategory(familyID)
		if err != nil {
			return nil, err
		}
		categoryID = defCat.ID
	}

	todo := &model.Todo{
		FamilyID:    familyID,
		CreatorID:   creatorID,
		AssigneeID:  req.AssigneeID,
		Title:       req.Title,
		Description: req.Description,
		CategoryID:  categoryID,
		Priority:    req.Priority,
		DueDate:     req.DueDate,
		Completed:   false,
	}
	if err := s.repo.CreateTodo(todo, req.TagIDs); err != nil {
		return nil, err
	}
	return s.repo.FindTodoByID(familyID, todo.ID)
}

func (s *TodoService) ListTodos(familyID, currentUserID uint, f repository.TodoFilter) ([]model.Todo, error) {
	return s.repo.ListTodos(familyID, currentUserID, f)
}

func (s *TodoService) GetTodo(familyID, currentUserID, id uint) (*model.Todo, error) {
	todo, err := s.repo.FindTodoByID(familyID, id)
	if err != nil {
		return nil, errors.New("待办不存在")
	}
	if todo.CreatorID != currentUserID && todo.AssigneeID != currentUserID {
		return nil, errors.New("无权访问该待办")
	}
	return todo, nil
}

type UpdateTodoReq struct {
	Title       *string
	Description *string
	CategoryID  *uint
	Priority    *int
	DueDate     *time.Time
	AssigneeID  *uint
	TagIDs      []uint
}

func (s *TodoService) UpdateTodo(familyID, currentUserID, id uint, req UpdateTodoReq) error {
	todo, err := s.repo.FindTodoByID(familyID, id)
	if err != nil {
		return errors.New("待办不存在")
	}
	if todo.CreatorID != currentUserID && todo.AssigneeID != currentUserID {
		return errors.New("无权编辑该待办")
	}
	if req.Title != nil {
		todo.Title = *req.Title
	}
	if req.Description != nil {
		todo.Description = *req.Description
	}
	if req.CategoryID != nil {
		// 0 归并到默认分类
		if *req.CategoryID == 0 {
			defCat, err := s.repo.EnsureDefaultCategory(familyID)
			if err != nil {
				return err
			}
			todo.CategoryID = defCat.ID
		} else {
			todo.CategoryID = *req.CategoryID
		}
	}
	if req.Priority != nil {
		todo.Priority = *req.Priority
	}
	if req.DueDate != nil {
		todo.DueDate = req.DueDate
	}
	if req.AssigneeID != nil {
		assignee, err := s.userRepo.FindByID(*req.AssigneeID)
		if err != nil || assignee.FamilyID != familyID {
			return errors.New("承担人无效")
		}
		todo.AssigneeID = *req.AssigneeID
	}
	return s.repo.UpdateTodo(todo, req.TagIDs)
}

func (s *TodoService) DeleteTodo(familyID, currentUserID, id uint) error {
	todo, err := s.repo.FindTodoByID(familyID, id)
	if err != nil {
		return errors.New("待办不存在")
	}
	if todo.CreatorID != currentUserID && todo.AssigneeID != currentUserID {
		return errors.New("无权删除该待办")
	}
	return s.repo.DeleteTodo(familyID, id)
}

func (s *TodoService) CompleteTodo(familyID, currentUserID, id uint, completed bool) error {
	todo, err := s.repo.FindTodoByID(familyID, id)
	if err != nil {
		return errors.New("待办不存在")
	}
	if todo.CreatorID != currentUserID && todo.AssigneeID != currentUserID {
		return errors.New("无权操作该待办")
	}
	return s.repo.CompleteTodo(familyID, id, completed)
}
