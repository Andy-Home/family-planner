package contract

import (
	"family-planner/backend/internal/model"
)

type FinanceRepository interface {
	// 事务控制
	Transaction(fn func(txRepo FinanceRepository) error) error

	// ============ 账户 ============
	CreateAccount(acc *model.Account) error
	ListAccounts(familyID uint) ([]model.Account, error)
	FindAccountByID(familyID, id uint) (*model.Account, error)
	UpdateAccount(acc *model.Account) error
	DeleteAccount(familyID, id uint) error
	CountAccountTransactions(accountID uint) (int64, error)
	CountAccountPlanBalances(accountID uint) (int64, error)

	// ============ 分类 ============
	ListCategories(familyID uint) ([]model.TransactionCategory, error)
	CreateCategory(cat *model.TransactionCategory) error
	DeleteCategory(familyID, id uint) error
	CountCategoryTransactions(categoryID uint) (int64, error)
	FindCategoryByID(familyID, id uint) (*model.TransactionCategory, error)
	UpdateCategory(cat *model.TransactionCategory) error
	// ⭐ 新增：批量 seed 用
	CountCategories(familyID uint) (int64, error)
	CreateCategoriesBatch(cats []model.TransactionCategory) error

	// ============ 交易与转账 ============
	CreateTransaction(tx *model.Transaction) error
	ListTransactions(familyID, accountID uint) ([]model.Transaction, error)
	FindTransactionByID(familyID, id uint) (*model.Transaction, error)
	UpdateTransaction(tx *model.Transaction) error
	CreateTransfer(tf *model.Transfer) error

	// ============ 储蓄计划 ============
	CreatePlan(plan *model.SavingsPlan) error
	ListPlans(familyID uint) ([]model.SavingsPlan, error)
	FindPlanByID(familyID, id uint) (*model.SavingsPlan, error)
	UpdatePlan(plan *model.SavingsPlan) error
	GetPlanTotalBalance(planID uint) (int64, error)
	GetPlanAccountBalance(planID, accountID uint) (*model.PlanAccountBalance, error)
	SavePlanAccountBalance(pab *model.PlanAccountBalance) error
	CreatePlanTransaction(pt *model.PlanTransaction) error
	GetActivePlanBalancesForAccount(accountID uint) ([]model.PlanAccountBalance, error)
}
