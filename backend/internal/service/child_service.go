package service

import (
	"errors"
	"family-planner/backend/internal/model"
	"family-planner/backend/internal/repository"

	"gorm.io/gorm"
)

type ChildService struct {
	repo *repository.ChildRepo
}

func NewChildService(repo *repository.ChildRepo) *ChildService {
	return &ChildService{repo: repo}
}

func (s *ChildService) CreateChild(name string) (*model.Child, error) {
	existing, err := s.repo.FindByName(name)

	// 如果查询出错且不是记录不存在，则返回错误
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	// 如果找到了记录（err == nil），说明已存在
	if err == nil && existing != nil {
		return nil, errors.New("孩子已存在")
	}

	// 记录不存在，创建新孩子
	child := &model.Child{Name: name}
	if err := s.repo.Create(child); err != nil {
		return nil, err
	}
	return child, nil
}

func (s *ChildService) GetAllChildren() ([]model.Child, error) {
	return s.repo.FindAll()
}

func (s *ChildService) DeleteChild(id uint) error {
	return s.repo.Delete(id)
}
