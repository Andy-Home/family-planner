package service

import (
	"encoding/json"
	"errors"
	"strings"

	"family-planner/backend/internal/model"
	"family-planner/backend/internal/modules/reward/dto"
	"family-planner/backend/internal/shared/contract"
	"family-planner/backend/internal/util"
)

type RewardCreditService struct {
	creditRepo   contract.RewardCreditRepository
	fragmentRepo contract.FragmentRepository
}

func NewRewardCreditService(cr contract.RewardCreditRepository, fr contract.FragmentRepository) *RewardCreditService {
	return &RewardCreditService{creditRepo: cr, fragmentRepo: fr}
}

// ============ 兑换规则 ============

type Tier struct {
	Cost   int `json:"cost"`
	Amount int `json:"amount"`
}

func (s *RewardCreditService) CreateRule(familyID uint, req dto.RewardRuleReq) (*model.RewardRedemptionRule, error) {
	tiersJSON, _ := json.Marshal(req.Tiers)
	rule := &model.RewardRedemptionRule{
		FamilyID:       familyID,
		FragmentTypeID: req.FragmentTypeID,
		RewardName:     req.RewardName,
		RewardImage:    req.RewardImage,
		Tiers:          string(tiersJSON),
		Active:         req.Active,
	}
	if err := s.creditRepo.CreateRule(rule); err != nil {
		return nil, err
	}
	return rule, nil
}

func (s *RewardCreditService) ListRules(familyID uint) ([]model.RewardRedemptionRule, error) {
	return s.creditRepo.ListRules(familyID)
}

func (s *RewardCreditService) UpdateRule(familyID, id uint, req dto.RewardRuleReq) error {
	rule, err := s.creditRepo.FindRuleByID(familyID, id)
	if err != nil {
		return errors.New("兑换规则不存在")
	}
	tiersJSON, _ := json.Marshal(req.Tiers)
	rule.FragmentTypeID = req.FragmentTypeID
	rule.RewardName = req.RewardName
	rule.Tiers = string(tiersJSON)
	rule.RewardImage = req.RewardImage
	rule.Active = req.Active
	return s.creditRepo.UpdateRule(rule)
}

func (s *RewardCreditService) DeleteRule(familyID, id uint) error {
	return s.creditRepo.DeleteRule(familyID, id)
}

// ============ 兑换 ============

// RedeemResult 兑换结果
type RedeemResult struct {
	Credits  []model.RewardCredit `json:"Credits"`
	Consumed int                  `json:"Consumed"`
}

// Redeem 兑换券
// 逻辑：根据规则的所有档位，找到碎片够用的最高档（cost 最大且 <= 余额）
func (s *RewardCreditService) Redeem(familyID, childUserID, ruleID uint) (*RedeemResult, error) {
	rule, err := s.creditRepo.FindRuleByID(familyID, ruleID)
	if err != nil {
		return nil, errors.New("兑换规则不存在")
	}
	if !rule.Active {
		return nil, errors.New("该规则已停用")
	}

	// 解析档位
	var tiers []Tier
	if err := json.Unmarshal([]byte(rule.Tiers), &tiers); err != nil {
		return nil, errors.New("兑换规则配置错误")
	}
	if len(tiers) == 0 {
		return nil, errors.New("该规则没有配置档位")
	}

	// 查询当前碎片余额
	balances, err := s.fragmentRepo.GetBalances(familyID, childUserID)
	if err != nil {
		return nil, err
	}
	balance := balances[rule.FragmentTypeID]

	// 找符合条件的最高档
	var chosen *Tier
	for i := range tiers {
		t := tiers[i]
		if balance >= t.Cost {
			if chosen == nil || t.Cost > chosen.Cost {
				chosen = &t
			}
		}
	}
	if chosen == nil {
		return nil, errors.New("碎片不足")
	}

	// 创建券
	now := util.Now()
	credits := make([]model.RewardCredit, 0, chosen.Amount)
	for i := 0; i < chosen.Amount; i++ {
		credits = append(credits, model.RewardCredit{
			FamilyID:    familyID,
			ChildUserID: childUserID,
			RuleID:      rule.ID,
			RewardName:  rule.RewardName,
			RewardImage: rule.RewardImage,
			Status:      "available",
			IssuedAt:    &now,
		})
	}
	if err := s.creditRepo.CreateCredits(credits); err != nil {
		return nil, err
	}

	// 扣碎片
	fragLog := &model.FragmentLog{
		FamilyID:       familyID,
		ChildUserID:    childUserID,
		FragmentTypeID: rule.FragmentTypeID,
		Amount:         -chosen.Cost,
		SourceType:     "redeem",
		SourceID:       credits[0].ID,
		Note:           "兑换 " + rule.RewardName,
	}
	if err := s.fragmentRepo.CreateLog(fragLog); err != nil {
		return nil, err
	}

	return &RedeemResult{
		Credits:  credits,
		Consumed: chosen.Cost,
	}, nil
}

// ============ 券操作 ============

func (s *RewardCreditService) ListCredits(familyID, childUserID uint, status string) ([]model.RewardCredit, error) {
	credits, err := s.creditRepo.ListCredits(familyID, childUserID, status)
	if err != nil {
		return nil, err
	}

	// 收集 rule_id，批量查规则
	ruleIDs := make([]uint, 0, len(credits))
	ruleSet := make(map[uint]bool)
	for _, c := range credits {
		if c.RuleID > 0 && !ruleSet[c.RuleID] {
			ruleSet[c.RuleID] = true
			ruleIDs = append(ruleIDs, c.RuleID)
		}
	}

	if len(ruleIDs) > 0 {
		rules, err := s.creditRepo.FindRulesByIDs(familyID, ruleIDs)
		if err != nil {
			return nil, err
		}

		ruleMap := make(map[uint]model.RewardRedemptionRule, len(rules))
		for _, r := range rules {
			ruleMap[r.ID] = r
		}

		// 覆盖券的图片和名称（用规则的最新值）
		for i := range credits {
			if rule, ok := ruleMap[credits[i].RuleID]; ok {
				credits[i].RewardImage = rule.RewardImage
				credits[i].RewardName = rule.RewardName
			}
		}
	}

	return credits, nil
}

// UseCredit 孩子使用券
func (s *RewardCreditService) UseCredit(familyID, currentUserID, creditID uint) error {
	c, err := s.creditRepo.FindCreditByID(familyID, creditID)
	if err != nil {
		return errors.New("券不存在")
	}
	if c.ChildUserID != currentUserID {
		return errors.New("无权使用该券")
	}
	if c.Status != "available" {
		return errors.New("该券当前不可使用")
	}
	now := util.Now()
	c.Status = "used"
	c.UsedAt = &now
	return s.creditRepo.UpdateCredit(c)
}

// ConfirmCredit 家长核销券
func (s *RewardCreditService) ConfirmCredit(familyID, adminID, creditID uint) error {
	c, err := s.creditRepo.FindCreditByID(familyID, creditID)
	if err != nil {
		return errors.New("券不存在")
	}
	if c.Status != "used" {
		return errors.New("该券当前不可核销")
	}
	now := util.Now()
	c.Status = "confirmed"
	c.ConfirmedBy = adminID
	c.ConfirmedAt = &now
	return s.creditRepo.UpdateCredit(c)
}

// RejectCredit 家长拒绝券，退回可用
func (s *RewardCreditService) RejectCredit(familyID, creditID uint) error {
	c, err := s.creditRepo.FindCreditByID(familyID, creditID)
	if err != nil {
		return errors.New("券不存在")
	}
	if c.Status != "used" {
		return errors.New("该券当前不可拒绝")
	}
	c.Status = "available"
	c.UsedAt = nil
	return s.creditRepo.UpdateCredit(c)
}

// GetStatusCount 获取各状态数量
func (s *RewardCreditService) GetStatusCount(familyID, childUserID uint) (map[string]int64, error) {
	result := make(map[string]int64)
	for _, status := range []string{"available", "used", "confirmed"} {
		count, err := s.creditRepo.CountByStatus(familyID, childUserID, status)
		if err != nil {
			return nil, err
		}
		result[status] = count
	}
	return result, nil
}

func (s *RewardCreditService) AwardManual(familyID, adminID uint, req dto.AwardManualCreditReq) ([]model.RewardCredit, error) {
	if req.Count <= 0 {
		return nil, errors.New("数量必须大于 0")
	}
	if req.Count > 50 {
		return nil, errors.New("单次最多发放 50 张")
	}

	var rewardName string
	var rewardImage string

	if req.RuleID > 0 {
		// 从规则发
		rule, err := s.creditRepo.FindRuleByID(familyID, req.RuleID)
		if err != nil {
			return nil, errors.New("兑换规则不存在")
		}
		rewardName = rule.RewardName
		rewardImage = rule.RewardImage
	} else {
		// 自定义
		if strings.TrimSpace(req.RewardName) == "" {
			return nil, errors.New("请填写券名")
		}
		rewardName = req.RewardName
		rewardImage = req.RewardImage
	}

	now := util.Now()
	credits := make([]model.RewardCredit, 0, req.Count)
	for i := 0; i < req.Count; i++ {
		credits = append(credits, model.RewardCredit{
			FamilyID:    familyID,
			ChildUserID: req.ChildUserID,
			RuleID:      req.RuleID,
			RewardName:  rewardName,
			RewardImage: rewardImage,
			Status:      "available",
			IssuedAt:    &now,
		})
	}
	if err := s.creditRepo.CreateCredits(credits); err != nil {
		return nil, err
	}

	// 可选：记一条"发放日志"？券本身没有专门的日志表，字段够用
	_ = adminID // 如需记录操作人，需要在表上加字段

	return credits, nil
}
