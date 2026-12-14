package contract

import (
	"family-planner/backend/internal/model"
)

type RewardCreditRepository interface {
	// 原有方法保持不变
	CreateRule(rule *model.RewardRedemptionRule) error
	ListRules(familyID uint) ([]model.RewardRedemptionRule, error)
	FindRuleByID(familyID, id uint) (*model.RewardRedemptionRule, error)
	FindRulesByIDs(familyID uint, ids []uint) ([]model.RewardRedemptionRule, error)
	UpdateRule(rule *model.RewardRedemptionRule) error
	DeleteRule(familyID, id uint) error

	CreateCredits(credits []model.RewardCredit) error
	FindCreditByID(familyID, id uint) (*model.RewardCredit, error)
	ListCredits(familyID, childUserID uint, status string) ([]model.RewardCredit, error)
	UpdateCredit(c *model.RewardCredit) error
	CountByStatus(familyID, childUserID uint, status string) (int64, error)
}
