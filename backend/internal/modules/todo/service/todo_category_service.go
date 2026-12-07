package service

import (
	"errors"

	"family-planner/backend/internal/model"
	"family-planner/backend/internal/modules/todo/dto"
)

func (s *TodoService) CreateCategory(familyID uint, req dto.CategoryReq) (*model.TodoCategory, error) {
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

func (s *TodoService) UpdateCategory(familyID, id uint, req dto.CategoryReq) error {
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

func (s *TodoService) UpdateTag(familyID, id uint, name, color string) (*model.TodoTag, error) {
	tag, err := s.repo.FindTagByID(familyID, id)
	if err != nil {
		return nil, errors.New("标签不存在")
	}
	tag.Name = name
	tag.Color = color
	if err := s.repo.UpdateTag(tag); err != nil {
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
