package reward

import (
	"family-planner/backend/internal/modules/reward/handler"
	"family-planner/backend/internal/modules/reward/repository"
	"family-planner/backend/internal/modules/reward/service"
	"family-planner/backend/internal/shared/contract"

	"gorm.io/gorm"
)

type RewardModule struct {
	PointRepo    *repository.PointRepo
	FragmentRepo *repository.FragmentRepo
	CreditRepo   *repository.RewardCreditRepo

	PointService    *service.PointService
	FragmentService *service.FragmentService
	CreditService   *service.RewardCreditService

	PointHandler       *handler.PointHandler
	FragmentHandler    *handler.FragmentHandler
	CreditHandler      *handler.RewardCreditHandler
	ApprovalHandler    *handler.ApprovalHandler
	RewardImageHandler *handler.RewardImageHandler
}

func (r *RewardModule) InitRepo(db *gorm.DB) {
	r.PointRepo = repository.NewPointRepo(db)
	r.FragmentRepo = repository.NewFragmentRepo(db)
	r.CreditRepo = repository.NewRewardCreditRepo(db)
}

func (r *RewardModule) InitService(familySettingsRepo contract.FamilySettingsRepository) {
	r.PointService = service.NewPointService(r.PointRepo, familySettingsRepo)
	r.FragmentService = service.NewFragmentService(r.FragmentRepo)
	r.CreditService = service.NewRewardCreditService(r.CreditRepo, r.FragmentRepo)
}

func (r *RewardModule) InitHandler(
	uploadDir string,
	pendingSvc handler.PendingConsumptionCounter) {
	r.PointHandler = handler.NewPointHandler(r.PointService)
	r.FragmentHandler = handler.NewFragmentHandler(r.FragmentService)
	r.CreditHandler = handler.NewRewardCreditHandler(r.CreditService)
	r.ApprovalHandler = handler.NewApprovalHandler(pendingSvc, r.CreditService)
	r.RewardImageHandler = handler.NewRewardImageHandler(uploadDir)
}
