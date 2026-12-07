package service

import (
	"testing"

	"family-planner/backend/internal/model"
	"family-planner/backend/internal/modules/finance/dto"
	"family-planner/backend/internal/testutil"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// setupAccountWithBalance 初始化一个带未分配余额的账户
func setupAccountWithBalance(t *testing.T, balanceFen int64) (*FinanceService, *testutil.FakeFinanceRepo, *model.Account) {
	repo := testutil.NewFakeFinanceRepo()
	svc := NewFinanceService(repo)

	acc := &model.Account{
		FamilyID:           1,
		Name:               "测试卡",
		Balance:            balanceFen,
		UnallocatedBalance: balanceFen,
		AllowOverdraft:     false,
		IsActive:           true, // ⬅️ 核心修复 1：必须启用账户
	}
	_ = repo.CreateAccount(acc)
	return svc, repo, acc
}

// 1. 测试：正常记支出，扣减未分配余额
func TestCreateTransaction_NormalExpense(t *testing.T) {
	svc, repo, acc := setupAccountWithBalance(t, 10000) // 100 元

	err := svc.CreateTransaction(1, 1, dto.CreateTransactionReq{
		AccountID:  acc.ID,
		CategoryID: 1,
		Type:       "expense",
		Amount:     3000, // 30 元
	})
	require.NoError(t, err)

	updated, _ := repo.FindAccountByID(1, acc.ID)
	assert.Equal(t, int64(7000), updated.Balance, "真实余额应扣减 30 元")
	assert.Equal(t, int64(7000), updated.UnallocatedBalance, "未分配余额应扣减 30 元")
}

// 2. 测试：余额不足且不允许透支，直接拦截
func TestCreateTransaction_OverdraftDenied(t *testing.T) {
	svc, _, acc := setupAccountWithBalance(t, 10000) // 100 元

	err := svc.CreateTransaction(1, 1, dto.CreateTransactionReq{
		AccountID:  acc.ID,
		CategoryID: 1,
		Type:       "expense",
		Amount:     15000, // 尝试花 150 元
	})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "余额不足且不允许透支")
}

// 3. 测试：未分配余额不足，自动从储蓄计划释放资金
func TestCreateTransaction_TriggerPlanRelease(t *testing.T) {
	svc, repo, acc := setupAccountWithBalance(t, 10000) // 100 元

	// 准备一个计划，并把账户里的 80 元分配给计划
	plan := &model.SavingsPlan{FamilyID: 1, Name: "买车", Priority: 1}
	_ = repo.CreatePlan(plan)

	pab := &model.PlanAccountBalance{
		FamilyID: 1, PlanID: plan.ID, AccountID: acc.ID, Amount: 8000,
	}
	_ = repo.SavePlanAccountBalance(pab)

	// 此时账户总余额 100 元，未分配只有 20 元
	acc.UnallocatedBalance = 2000
	_ = repo.UpdateAccount(acc)

	// 执行：花 50 元（触发自动释放 30 元计划资金）
	err := svc.CreateTransaction(1, 1, dto.CreateTransactionReq{
		AccountID:  acc.ID,
		CategoryID: 1,
		Type:       "expense",
		Amount:     5000,
	})
	require.NoError(t, err)

	// 断言 1：真实余额剩 50 元
	updated, _ := repo.FindAccountByID(1, acc.ID)
	assert.Equal(t, int64(5000), updated.Balance)

	// 断言 2：未分配余额被扣光（0 元）
	assert.Equal(t, int64(0), updated.UnallocatedBalance)

	// 断言 3：计划分配余额减少（8000 - 3000 = 5000）
	updatedPab, _ := repo.GetPlanAccountBalance(plan.ID, acc.ID)
	assert.Equal(t, int64(5000), updatedPab.Amount, "计划分配余额应减少 30 元")
}

// 4. 测试：存入计划，扣减未分配余额，增加计划余额
func TestDepositToPlan_Success(t *testing.T) {
	svc, repo, acc := setupAccountWithBalance(t, 10000) // 100 元

	plan := &model.SavingsPlan{FamilyID: 1, Name: "旅游", Priority: 1}
	_ = repo.CreatePlan(plan)

	err := svc.DepositToPlan(1, dto.DepositPlanReq{
		PlanID:    plan.ID,
		AccountID: acc.ID,
		Amount:    6000, // 存 60 元
	})
	require.NoError(t, err)

	// 断言账户
	updated, _ := repo.FindAccountByID(1, acc.ID)
	assert.Equal(t, int64(10000), updated.Balance, "真实余额不变")
	assert.Equal(t, int64(4000), updated.UnallocatedBalance, "未分配应剩 40 元")

	// 断言计划余额
	pab, _ := repo.GetPlanAccountBalance(plan.ID, acc.ID)
	assert.Equal(t, int64(6000), pab.Amount, "计划余额应增加 60 元")
}

// 5. 测试：从计划取出资金，退回未分配余额
func TestWithdrawFromPlan_Success(t *testing.T) {
	svc, repo, acc := setupAccountWithBalance(t, 10000) // 100 元

	// 先存入 60 元
	plan := &model.SavingsPlan{FamilyID: 1, Name: "旅游", Priority: 1}
	_ = repo.CreatePlan(plan)
	_ = svc.DepositToPlan(1, dto.DepositPlanReq{PlanID: plan.ID, AccountID: acc.ID, Amount: 6000})

	// 取出 20 元
	err := svc.WithdrawFromPlan(1, dto.WithdrawPlanReq{
		PlanID:    plan.ID,
		AccountID: acc.ID,
		Amount:    2000,
		Reason:    "急用",
	})
	require.NoError(t, err)

	// 断言账户
	updated, _ := repo.FindAccountByID(1, acc.ID)
	assert.Equal(t, int64(10000), updated.Balance, "真实余额不变")
	assert.Equal(t, int64(6000), updated.UnallocatedBalance, "未分配余额应退回 20 元 (4000 + 2000)")

	// 断言计划余额
	pab, _ := repo.GetPlanAccountBalance(plan.ID, acc.ID)
	assert.Equal(t, int64(4000), pab.Amount, "计划余额应剩 40 元")
}

// 6. 测试：转账时如果未分配不足，会自动触发计划释放（且严禁透支）
func TestCreateTransfer_TriggerPlanRelease(t *testing.T) {
	svc, repo, fromAcc := setupAccountWithBalance(t, 10000)

	toAcc := &model.Account{
		FamilyID: 1, Name: "收款卡", Balance: 0, UnallocatedBalance: 0, IsActive: true, // 确保收款卡也激活
	}
	_ = repo.CreateAccount(toAcc)

	// 准备计划圈住 80 元
	plan := &model.SavingsPlan{FamilyID: 1, Name: "买房", Priority: 1}
	_ = repo.CreatePlan(plan)
	pab := &model.PlanAccountBalance{FamilyID: 1, PlanID: plan.ID, AccountID: fromAcc.ID, Amount: 8000}
	_ = repo.SavePlanAccountBalance(pab)

	fromAcc.UnallocatedBalance = 2000
	_ = repo.UpdateAccount(fromAcc)

	// 执行：转账 50 元，未分配只有 20，必须释放 30
	err := svc.CreateTransfer(1, 1, dto.CreateTransferReq{
		FromAccountID: fromAcc.ID,
		ToAccountID:   toAcc.ID,
		Amount:        5000,
	})
	require.NoError(t, err)

	// 断言：转出账户余额剩 50
	updatedFrom, _ := repo.FindAccountByID(1, fromAcc.ID)
	assert.Equal(t, int64(5000), updatedFrom.Balance)
	assert.Equal(t, int64(0), updatedFrom.UnallocatedBalance)

	// 断言：转入账户收到 50
	updatedTo, _ := repo.FindAccountByID(1, toAcc.ID)
	assert.Equal(t, int64(5000), updatedTo.Balance)
	assert.Equal(t, int64(5000), updatedTo.UnallocatedBalance)
}

// 7. 测试：删除流水，资金原路退回
func TestDeleteTransaction_Refund(t *testing.T) {
	svc, repo, acc := setupAccountWithBalance(t, 10000)

	// 先花 30 元
	_ = svc.CreateTransaction(1, 1, dto.CreateTransactionReq{
		AccountID: acc.ID, CategoryID: 1, Type: "expense", Amount: 3000,
	})

	// ⬇️ 核心修复 2：直接从 Fake 中取最新的流水 ID，避免空指针
	var txID uint
	for id := range repo.Transactions {
		txID = id
		break
	}
	require.NotZero(t, txID, "流水应该已被创建")

	// 删除流水
	err := svc.DeleteTransaction(1, txID)
	require.NoError(t, err)

	// 断言：余额恢复 100 元
	updated, _ := repo.FindAccountByID(1, acc.ID)
	assert.Equal(t, int64(10000), updated.Balance)
	assert.Equal(t, int64(10000), updated.UnallocatedBalance)
}
