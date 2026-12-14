package testutil

import (
	"errors"

	"family-planner/backend/internal/model"
)

type FakeRewardCreditRepo struct {
	Rules        map[uint]*model.RewardRedemptionRule
	Credits      map[uint]*model.RewardCredit
	NextRuleID   uint
	NextCreditID uint
}

func NewFakeRewardCreditRepo() *FakeRewardCreditRepo {
	return &FakeRewardCreditRepo{
		Rules:        make(map[uint]*model.RewardRedemptionRule),
		Credits:      make(map[uint]*model.RewardCredit),
		NextRuleID:   1,
		NextCreditID: 1,
	}
}

func (f *FakeRewardCreditRepo) CreateRule(rule *model.RewardRedemptionRule) error {
	rule.ID = f.NextRuleID
	f.NextRuleID++
	f.Rules[rule.ID] = rule
	return nil
}

func (f *FakeRewardCreditRepo) ListRules(familyID uint) ([]model.RewardRedemptionRule, error) {
	return nil, nil
}

func (f *FakeRewardCreditRepo) FindRuleByID(familyID, id uint) (*model.RewardRedemptionRule, error) {
	r, ok := f.Rules[id]
	if !ok || r.FamilyID != familyID {
		return nil, errors.New("not found")
	}
	return r, nil
}

func (r *FakeRewardCreditRepo) FindRulesByIDs(familyID uint, ids []uint) ([]model.RewardRedemptionRule, error) {
	return nil, nil
}

func (f *FakeRewardCreditRepo) UpdateRule(rule *model.RewardRedemptionRule) error {
	f.Rules[rule.ID] = rule
	return nil
}

func (f *FakeRewardCreditRepo) DeleteRule(familyID, id uint) error {
	delete(f.Rules, id)
	return nil
}

// CreateCredits 必须回写 ID 到传入的切片，Service 会读 credits[0].ID
func (f *FakeRewardCreditRepo) CreateCredits(credits []model.RewardCredit) error {
	for i := range credits {
		credits[i].ID = f.NextCreditID
		f.NextCreditID++
		f.Credits[credits[i].ID] = &credits[i]
	}
	return nil
}

func (f *FakeRewardCreditRepo) FindCreditByID(familyID, id uint) (*model.RewardCredit, error) {
	c, ok := f.Credits[id]
	if !ok || c.FamilyID != familyID {
		return nil, errors.New("not found")
	}
	return c, nil
}

func (f *FakeRewardCreditRepo) ListCredits(familyID, childUserID uint, status string) ([]model.RewardCredit, error) {
	return nil, nil
}

func (f *FakeRewardCreditRepo) UpdateCredit(c *model.RewardCredit) error {
	f.Credits[c.ID] = c
	return nil
}

func (f *FakeRewardCreditRepo) CountByStatus(familyID, childUserID uint, status string) (int64, error) {
	return 0, nil
}
