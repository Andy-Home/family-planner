package testutil

import (
	"errors"

	"family-planner/backend/internal/model"
	"family-planner/backend/internal/service/contract"

	"gorm.io/gorm"
)

type FakeFinanceRepo struct {
	Accounts     map[uint]*model.Account
	Transactions map[uint]*model.Transaction
	Categories   map[uint]*model.TransactionCategory
	Plans        map[uint]*model.SavingsPlan
	PlanBalances map[uint]*model.PlanAccountBalance
	PlanTxs      map[uint]*model.PlanTransaction
	NextID       uint
}

func NewFakeFinanceRepo() *FakeFinanceRepo {
	return &FakeFinanceRepo{
		Accounts:     make(map[uint]*model.Account),
		Transactions: make(map[uint]*model.Transaction),
		Categories:   make(map[uint]*model.TransactionCategory),
		Plans:        make(map[uint]*model.SavingsPlan),
		PlanBalances: make(map[uint]*model.PlanAccountBalance),
		PlanTxs:      make(map[uint]*model.PlanTransaction),
		NextID:       1,
	}
}

// --- 事务控制 ---
func (f *FakeFinanceRepo) Transaction(fn func(txRepo contract.FinanceRepository) error) error {
	// 在 Fake 中不模拟真实回滚，直接执行
	return fn(f)
}

// --- 账户 ---
func (f *FakeFinanceRepo) CreateAccount(acc *model.Account) error {
	acc.ID = f.NextID
	f.NextID++
	f.Accounts[acc.ID] = acc
	return nil
}

func (f *FakeFinanceRepo) FindAccountByID(familyID, id uint) (*model.Account, error) {
	acc, ok := f.Accounts[id]
	if !ok || acc.FamilyID != familyID {
		return nil, errors.New("not found")
	}
	return acc, nil
}

func (f *FakeFinanceRepo) UpdateAccount(acc *model.Account) error {
	f.Accounts[acc.ID] = acc
	return nil
}

func (f *FakeFinanceRepo) ListAccounts(familyID uint) ([]model.Account, error)    { return nil, nil }
func (f *FakeFinanceRepo) DeleteAccount(familyID, id uint) error                  { return nil }
func (f *FakeFinanceRepo) CountAccountTransactions(accountID uint) (int64, error) { return 0, nil }
func (f *FakeFinanceRepo) CountAccountPlanBalances(accountID uint) (int64, error) { return 0, nil }

// --- 分类 ---
func (f *FakeFinanceRepo) ListCategories(familyID uint) ([]model.TransactionCategory, error) {
	return nil, nil
}
func (f *FakeFinanceRepo) CreateCategory(cat *model.TransactionCategory) error      { return nil }
func (f *FakeFinanceRepo) DeleteCategory(familyID, id uint) error                   { return nil }
func (f *FakeFinanceRepo) CountCategoryTransactions(categoryID uint) (int64, error) { return 0, nil }
func (f *FakeFinanceRepo) FindCategoryByID(familyID, id uint) (*model.TransactionCategory, error) {
	return nil, nil
}
func (f *FakeFinanceRepo) UpdateCategory(cat *model.TransactionCategory) error          { return nil }
func (f *FakeFinanceRepo) CountCategories(familyID uint) (int64, error)                 { return 0, nil }
func (f *FakeFinanceRepo) CreateCategoriesBatch(cats []model.TransactionCategory) error { return nil }

// --- 交易 ---
func (f *FakeFinanceRepo) CreateTransaction(tx *model.Transaction) error {
	tx.ID = f.NextID
	f.NextID++
	f.Transactions[tx.ID] = tx
	return nil
}

func (f *FakeFinanceRepo) ListTransactions(familyID, accountID uint) ([]model.Transaction, error) {
	return nil, nil
}
func (f *FakeFinanceRepo) FindTransactionByID(familyID, id uint) (*model.Transaction, error) {
	return f.Transactions[id], nil
}
func (f *FakeFinanceRepo) UpdateTransaction(tx *model.Transaction) error {
	f.Transactions[tx.ID] = tx
	return nil
}
func (f *FakeFinanceRepo) CreateTransfer(tf *model.Transfer) error { return nil }

// --- 储蓄计划 ---
func (f *FakeFinanceRepo) CreatePlan(plan *model.SavingsPlan) error {
	plan.ID = f.NextID
	f.NextID++
	f.Plans[plan.ID] = plan
	return nil
}

func (f *FakeFinanceRepo) FindPlanByID(familyID, id uint) (*model.SavingsPlan, error) {
	p, ok := f.Plans[id]
	if !ok || p.FamilyID != familyID {
		return nil, errors.New("not found")
	}
	return p, nil
}

func (f *FakeFinanceRepo) UpdatePlan(plan *model.SavingsPlan) error {
	f.Plans[plan.ID] = plan
	return nil
}
func (f *FakeFinanceRepo) ListPlans(familyID uint) ([]model.SavingsPlan, error) { return nil, nil }
func (f *FakeFinanceRepo) GetPlanTotalBalance(planID uint) (int64, error)       { return 0, nil }

func (f *FakeFinanceRepo) GetPlanAccountBalance(planID, accountID uint) (*model.PlanAccountBalance, error) {
	for _, pab := range f.PlanBalances {
		if pab.PlanID == planID && pab.AccountID == accountID {
			return pab, nil
		}
	}
	return nil, gorm.ErrRecordNotFound
}

func (f *FakeFinanceRepo) SavePlanAccountBalance(pab *model.PlanAccountBalance) error {
	if pab.ID == 0 {
		pab.ID = f.NextID
		f.NextID++
	}
	f.PlanBalances[pab.ID] = pab
	return nil
}

func (f *FakeFinanceRepo) CreatePlanTransaction(pt *model.PlanTransaction) error {
	pt.ID = f.NextID
	f.NextID++
	f.PlanTxs[pt.ID] = pt
	return nil
}

func (f *FakeFinanceRepo) GetActivePlanBalancesForAccount(accountID uint) ([]model.PlanAccountBalance, error) {
	var res []model.PlanAccountBalance
	for _, pab := range f.PlanBalances {
		if pab.AccountID == accountID && pab.Amount > 0 {
			res = append(res, *pab)
		}
	}
	return res, nil
}
