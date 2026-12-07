package service

import (
	"encoding/json"
	"testing"

	"family-planner/backend/internal/model"
	"family-planner/backend/internal/testutil"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// setupRedeemService 准备"一门 Active 规则 + 3 档位（5/10/20）+ 某余额"的环境。
// 返回 Service、FakeRepo、FakeFragmentRepo，供测试注入余额和断言券。
func setupRedeemService(t *testing.T, balance int) (
	*RewardCreditService,
	*testutil.FakeRewardCreditRepo,
	*testutil.FakeFragmentRepo,
	*model.RewardRedemptionRule,
) {
	t.Helper()
	creditRepo := testutil.NewFakeRewardCreditRepo()
	fragRepo := &testutil.FakeFragmentRepo{}
	svc := NewRewardCreditService(creditRepo, fragRepo)

	tiers, _ := json.Marshal([]Tier{
		{Cost: 5, Amount: 1},
		{Cost: 10, Amount: 3},
		{Cost: 20, Amount: 8},
	})
	rule := &model.RewardRedemptionRule{
		FamilyID:       1,
		FragmentTypeID: 10,
		RewardName:     "冰淇淋",
		RewardImage:    "/x.png",
		Tiers:          string(tiers),
		Active:         true,
	}
	require.NoError(t, creditRepo.CreateRule(rule))

	// 用 FragmentLog 注入余额（GetBalances 从 Logs 汇总）
	if balance > 0 {
		fragRepo.Logs = append(fragRepo.Logs, model.FragmentLog{
			FamilyID:       1,
			ChildUserID:    2,
			FragmentTypeID: 10,
			Amount:         balance,
			SourceType:     "test",
		})
	}

	return svc, creditRepo, fragRepo, rule
}

// TestRedeem_SelectBestTier 验证"选择最高且不超过余额的档位"：
// 余额 15 → 3 档（cost=5/10/20）→ 选 cost=10 那档（发 3 张）。
//
// 业务规则：档位设计是"越多越优惠"，用户余额足够多时选更高档才划算。
func TestRedeem_SelectBestTier(t *testing.T) {
	svc, creditRepo, fragRepo, rule := setupRedeemService(t, 15)

	result, err := svc.Redeem(1, 2, rule.ID)
	require.NoError(t, err)

	assert.Equal(t, 10, result.Consumed, "应选 cost=10 的档，不是 5 也不是 20")
	assert.Len(t, result.Credits, 3, "cost=10 档发 3 张")

	// 断言碎片被扣
	balances, _ := fragRepo.GetBalances(1, 2)
	assert.Equal(t, 5, balances[10], "15 - 10 = 5，剩余碎片应为 5")

	// 断言券已写入 Fake
	assert.Len(t, creditRepo.Credits, 3, "3 张券应写入 Repo")
	for _, c := range creditRepo.Credits {
		assert.Equal(t, "available", c.Status)
		assert.Equal(t, "冰淇淋", c.RewardName)
	}
}

// TestRedeem_InsufficientBalance 验证余额不足时拒绝：
// 余额 3 → 最低档 cost=5 → 应报"碎片不足"，且不发券、不扣碎片。
//
// 业务规则：不能"扣到负数"，这是财务类系统的铁律。
func TestRedeem_InsufficientBalance(t *testing.T) {
	svc, creditRepo, fragRepo, rule := setupRedeemService(t, 3)

	_, err := svc.Redeem(1, 2, rule.ID)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "碎片不足")

	// 断言副作用都没发生
	assert.Empty(t, creditRepo.Credits, "失败时不应发券")
	balances, _ := fragRepo.GetBalances(1, 2)
	assert.Equal(t, 3, balances[10], "失败时不应扣碎片")
}

// TestRedeem_InactiveRule 验证停用的规则不允许兑换。
func TestRedeem_InactiveRule(t *testing.T) {
	svc, creditRepo, _, rule := setupRedeemService(t, 100)

	// 停用规则
	rule.Active = false
	require.NoError(t, creditRepo.UpdateRule(rule))

	_, err := svc.Redeem(1, 2, rule.ID)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "已停用")
}

// TestRedeem_EmptyTiers 验证没有配置档位的规则会被拒绝。
// 这是防御"规则配置错"的场景，避免发出 0 张券或 panic。
func TestRedeem_EmptyTiers(t *testing.T) {
	svc, creditRepo, _, rule := setupRedeemService(t, 100)

	// 清空档位
	rule.Tiers = "[]"
	require.NoError(t, creditRepo.UpdateRule(rule))

	_, err := svc.Redeem(1, 2, rule.ID)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "没有配置档位")
}

// TestRedeem_RecordsFragmentLog 验证兑换时写入一条"消耗碎片"的流水：
//   - Amount 为负数（扣减）
//   - SourceType="redeem"
//   - SourceID 指向第一张券的 ID
//
// 业务规则：碎片流水是审计凭据，出问题时靠它追溯。
func TestRedeem_RecordsFragmentLog(t *testing.T) {
	svc, _, fragRepo, rule := setupRedeemService(t, 15)

	_, err := svc.Redeem(1, 2, rule.ID)
	require.NoError(t, err)

	// 找那条 redeem 流水
	var redeemLog *model.FragmentLog
	for i := range fragRepo.Logs {
		if fragRepo.Logs[i].SourceType == "redeem" {
			redeemLog = &fragRepo.Logs[i]
			break
		}
	}
	require.NotNil(t, redeemLog, "应写入一条 redeem 碎片流水")
	assert.Equal(t, -10, redeemLog.Amount, "扣减 10 碎片（负数）")
	assert.Equal(t, uint(10), redeemLog.FragmentTypeID)
	assert.Equal(t, uint(2), redeemLog.ChildUserID)
	assert.NotZero(t, redeemLog.SourceID, "SourceID 应指向第一张券")
}
