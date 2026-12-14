package contract

import (
	"family-planner/backend/internal/model"

	"gorm.io/gorm"
)

type RewardCreditRepository interface {
	//TODO: 需要处理
	GetDB() *gorm.DB

	CreateRule(rule *model.RewardRedemptionRule) error
	ListRules(familyID uint) ([]model.RewardRedemptionRule, error)
	FindRuleByID(familyID, id uint) (*model.RewardRedemptionRule, error)
	UpdateRule(rule *model.RewardRedemptionRule) error
	DeleteRule(familyID, id uint) error

	CreateCredits(credits []model.RewardCredit) error
	FindCreditByID(familyID, id uint) (*model.RewardCredit, error)
	ListCredits(familyID, childUserID uint, status string) ([]model.RewardCredit, error)
	UpdateCredit(c *model.RewardCredit) error
	CountByStatus(familyID, childUserID uint, status string) (int64, error)
}
