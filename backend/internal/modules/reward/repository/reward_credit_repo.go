package repository

import (
	"family-planner/backend/internal/model"

	"gorm.io/gorm"
)

type RewardCreditRepo struct{ db *gorm.DB }

func NewRewardCreditRepo(db *gorm.DB) *RewardCreditRepo {
	return &RewardCreditRepo{db: db}
}

// ============ 兑换规则 ============

func (r *RewardCreditRepo) CreateRule(rule *model.RewardRedemptionRule) error {
	return r.db.Create(rule).Error
}

func (r *RewardCreditRepo) ListRules(familyID uint) ([]model.RewardRedemptionRule, error) {
	var list []model.RewardRedemptionRule
	err := r.db.Where("family_id = ?", familyID).Order("id ASC").Find(&list).Error
	return list, err
}

func (r *RewardCreditRepo) FindRuleByID(familyID, id uint) (*model.RewardRedemptionRule, error) {
	var rule model.RewardRedemptionRule
	err := r.db.Where("family_id = ?", familyID).First(&rule, id).Error
	return &rule, err
}

// FindRulesByIDs 根据家庭 ID 和规则 ID 批量查询兑换规则
func (r *RewardCreditRepo) FindRulesByIDs(familyID uint, ids []uint) ([]model.RewardRedemptionRule, error) {
	var rules []model.RewardRedemptionRule

	err := r.db.
		Where("family_id = ? AND id IN ?", familyID, ids).
		Find(&rules).Error

	return rules, err
}

func (r *RewardCreditRepo) UpdateRule(rule *model.RewardRedemptionRule) error {
	return r.db.Save(rule).Error
}

func (r *RewardCreditRepo) DeleteRule(familyID, id uint) error {
	return r.db.Where("family_id = ?", familyID).Delete(&model.RewardRedemptionRule{}, id).Error
}

// ============ 券 ============

func (r *RewardCreditRepo) CreateCredits(credits []model.RewardCredit) error {
	return r.db.Create(&credits).Error
}

func (r *RewardCreditRepo) FindCreditByID(familyID, id uint) (*model.RewardCredit, error) {
	var c model.RewardCredit
	err := r.db.Where("family_id = ?", familyID).First(&c, id).Error
	return &c, err
}

func (r *RewardCreditRepo) ListCredits(familyID, childUserID uint, status string) ([]model.RewardCredit, error) {
	var list []model.RewardCredit
	q := r.db.Where("family_id = ?", familyID)
	if childUserID > 0 {
		q = q.Where("child_user_id = ?", childUserID)
	}
	if status != "" && status != "all" {
		q = q.Where("status = ?", status)
	}
	err := q.Order("created_at DESC").Find(&list).Error
	return list, err
}

func (r *RewardCreditRepo) UpdateCredit(c *model.RewardCredit) error {
	return r.db.Save(c).Error
}

// CountByStatus 统计某孩子某状态的券数量
func (r *RewardCreditRepo) CountByStatus(familyID, childUserID uint, status string) (int64, error) {
	var count int64
	q := r.db.Model(&model.RewardCredit{}).
		Where("family_id = ? AND status = ?", familyID, status)
	if childUserID > 0 {
		q = q.Where("child_user_id = ?", childUserID)
	}
	err := q.Count(&count).Error
	return count, err
}
