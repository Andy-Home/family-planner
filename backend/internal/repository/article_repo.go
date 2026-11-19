package repository

import (
	"family-planner/backend/internal/model"

	"gorm.io/gorm"
)

type ArticleRepo struct{ db *gorm.DB }

func NewArticleRepo(db *gorm.DB) *ArticleRepo {
	return &ArticleRepo{db: db}
}

func (r *ArticleRepo) Create(article *model.ArticleGeneration) error {
	return r.db.Create(article).Error
}
