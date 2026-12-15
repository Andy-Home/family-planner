package content

import (
	"family-planner/backend/internal/client/deepseek"
	"family-planner/backend/internal/client/maimemo"
	"family-planner/backend/internal/config"
	"family-planner/backend/internal/modules/content/handler"
	"family-planner/backend/internal/modules/content/repository"
	"family-planner/backend/internal/modules/content/service"

	"gorm.io/gorm"
)

type ContentModule struct {
	WordRepo         *repository.VocabWordRepo
	VocabSettingRepo *repository.UserVocabSettingRepo
	ArticleRepo      *repository.ArticleRepo

	VocabService   *service.VocabService
	ArticleService *service.ArticleService

	VocabHandler   *handler.VocabHandler
	ArticleHandler *handler.ArticleHandler
}

func (content *ContentModule) InitRepo(db *gorm.DB) {
	content.WordRepo = repository.NewVocabWordRepo(db)
	content.VocabSettingRepo = repository.NewUserVocabSettingRepo(db)
	content.ArticleRepo = repository.NewArticleRepo(db)
}

func (content *ContentModule) InitService(
	cfg *config.Config,
	dsClient *deepseek.Client,
	maimemoClient *maimemo.Client,
) {
	content.VocabService = service.NewVocabService(content.WordRepo,
		content.VocabSettingRepo, maimemoClient, cfg.TokenEncryptionKey)

	content.ArticleService = service.NewArticleService(content.WordRepo,
		content.ArticleRepo, dsClient, cfg.DeepSeekModel)
}

func (content *ContentModule) InitHandler() {
	content.VocabHandler = handler.NewVocabHandler(content.VocabService)
	content.ArticleHandler = handler.NewArticleHandler(content.ArticleService)
}
