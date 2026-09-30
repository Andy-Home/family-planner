package service

import (
	"errors"

	"family-planner/backend/internal/model"
	"family-planner/backend/internal/repository"
)

type ChildService struct{ repo *repository.ChildRepo }

func NewChildService(repo *repository.ChildRepo) *ChildService {
	return &ChildService{repo: repo}
}

func (s *ChildService) CreateChild(familyID uint, name string) (*model.Child, error) {
	existing, _ := s.repo.FindByName(familyID, name)
	if existing != nil && existing.ID > 0 {
		return nil, errors.New("孩子已存在")
	}
	child := &model.Child{FamilyID: familyID, Name: name}
	if err := s.repo.Create(child); err != nil {
		return nil, err
	}
	return child, nil
}

func (s *ChildService) GetAllChildren(familyID uint) ([]model.Child, error) {
	return s.repo.FindAll(familyID)
}

func (s *ChildService) DeleteChild(familyID, id uint) error {
	return s.repo.Delete(familyID, id)
}
