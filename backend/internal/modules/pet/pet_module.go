package pet

import (
	"family-planner/backend/internal/modules/pet/handler"
	"family-planner/backend/internal/modules/pet/repository"
	"family-planner/backend/internal/modules/pet/service"

	"gorm.io/gorm"
)

type PetModule struct {
	PetRepo *repository.PetRepo

	PetService *service.PetService

	PetHandler *handler.PetHandler
}

func (p *PetModule) InitRepo(db *gorm.DB) {
	p.PetRepo = repository.NewPetRepo(db)
}

func (p *PetModule) InitService(pointMgr service.PointManager) {
	p.PetService = service.NewPetService(p.PetRepo, pointMgr)
}

func (p *PetModule) InitHandler() {
	p.PetHandler = handler.NewPetHandler(p.PetService)
}
