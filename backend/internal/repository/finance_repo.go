package repository

import (
	"family-planner/backend/internal/model"
	"family-planner/backend/internal/service/contract"

	"gorm.io/gorm"
)

type FinanceRepo struct {
	db *gorm.DB
}

func NewFinanceRepo(db *gorm.DB) *FinanceRepo {
	return &FinanceRepo{db: db}
}

// Transaction 开启事务，注入 tx 版本的 Repo
func (r *FinanceRepo) Transaction(fn func(txRepo contract.FinanceRepository) error) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		return fn(&FinanceRepo{db: tx})
	})
}

// ============ 账户 ============

func (r *FinanceRepo) CreateAccount(acc *model.Account) error {
	return r.db.Create(acc).Error
}

func (r *FinanceRepo) ListAccounts(familyID uint) ([]model.Account, error) {
	var accounts []model.Account
	err := r.db.Where("family_id = ?", familyID).Order("id ASC").Find(&accounts).Error
	return accounts, err
}

func (r *FinanceRepo) FindAccountByID(familyID, id uint) (*model.Account, error) {
	var acc model.Account
	err := r.db.Where("family_id = ?", familyID).First(&acc, id).Error
	return &acc, err
}

func (r *FinanceRepo) UpdateAccount(acc *model.Account) error {
	return r.db.Save(acc).Error
}

func (r *FinanceRepo) DeleteAccount(familyID, id uint) error {
	return r.db.Where("family_id = ?", familyID).Delete(&model.Account{}, id).Error
}

func (r *FinanceRepo) CountAccountTransactions(accountID uint) (int64, error) {
	var count int64
	err := r.db.Model(&model.Transaction{}).Where("account_id = ?", accountID).Count(&count).Error
	return count, err
}

func (r *FinanceRepo) CountAccountPlanBalances(accountID uint) (int64, error) {
	var count int64
	err := r.db.Model(&model.PlanAccountBalance{}).Where("account_id = ? AND amount > 0", accountID).Count(&count).Error
	return count, err
}

// ============ 分类 ============

func (r *FinanceRepo) ListCategories(familyID uint) ([]model.TransactionCategory, error) {
	var cats []model.TransactionCategory
	err := r.db.Where("family_id = ?", familyID).Order("sort_order ASC").Find(&cats).Error
	return cats, err
}

func (r *FinanceRepo) CreateCategory(cat *model.TransactionCategory) error {
	return r.db.Create(cat).Error
}

func (r *FinanceRepo) DeleteCategory(familyID, id uint) error {
	return r.db.Where("family_id = ?", familyID).Delete(&model.TransactionCategory{}, id).Error
}

func (r *FinanceRepo) FindCategoryByID(familyID, id uint) (*model.TransactionCategory, error) {
	var cat model.TransactionCategory
	err := r.db.Where("family_id = ?", familyID).First(&cat, id).Error
	return &cat, err
}

func (r *FinanceRepo) UpdateCategory(cat *model.TransactionCategory) error {
	return r.db.Save(cat).Error
}

func (r *FinanceRepo) CountCategoryTransactions(categoryID uint) (int64, error) {
	var count int64
	err := r.db.Model(&model.Transaction{}).Where("category_id = ?", categoryID).Count(&count).Error
	return count, err
}

// 统计家庭分类数（用于判断是否为空、是否需要 seed）
func (r *FinanceRepo) CountCategories(familyID uint) (int64, error) {
	var count int64
	err := r.db.Model(&model.TransactionCategory{}).Where("family_id = ?", familyID).Count(&count).Error
	return count, err
}

// 批量创建分类（17 条一次插入，比循环 Create 快）
func (r *FinanceRepo) CreateCategoriesBatch(cats []model.TransactionCategory) error {
	if len(cats) == 0 {
		return nil
	}
	return r.db.CreateInBatches(cats, 50).Error
}

// ============ 交易 ============

func (r *FinanceRepo) CreateTransaction(tx *model.Transaction) error {
	return r.db.Create(tx).Error
}

func (r *FinanceRepo) ListTransactions(familyID, accountID uint) ([]model.Transaction, error) {
	var list []model.Transaction
	q := r.db.Where("family_id = ? AND is_reversed = ?", familyID, false)
	if accountID > 0 {
		q = q.Where("account_id = ?", accountID)
	}

	err := q.Preload("Account").Preload("Category").
		Order("date DESC, id DESC").Find(&list).Error
	return list, err
}

func (r *FinanceRepo) FindTransactionByID(familyID, id uint) (*model.Transaction, error) {
	var tx model.Transaction
	err := r.db.Where("family_id = ?", familyID).First(&tx, id).Error
	return &tx, err
}

func (r *FinanceRepo) UpdateTransaction(tx *model.Transaction) error {
	return r.db.Save(tx).Error
}

func (r *FinanceRepo) CreateTransfer(tf *model.Transfer) error {
	return r.db.Create(tf).Error
}

// ============ 储蓄计划 ============

func (r *FinanceRepo) CreatePlan(plan *model.SavingsPlan) error {
	return r.db.Create(plan).Error
}

func (r *FinanceRepo) ListPlans(familyID uint) ([]model.SavingsPlan, error) {
	var plans []model.SavingsPlan
	err := r.db.Where("family_id = ?", familyID).Order("priority ASC").Find(&plans).Error
	return plans, err
}

func (r *FinanceRepo) FindPlanByID(familyID, id uint) (*model.SavingsPlan, error) {
	var p model.SavingsPlan
	err := r.db.Where("family_id = ?", familyID).First(&p, id).Error
	return &p, err
}

func (r *FinanceRepo) UpdatePlan(plan *model.SavingsPlan) error {
	return r.db.Save(plan).Error
}

func (r *FinanceRepo) GetPlanTotalBalance(planID uint) (int64, error) {
	var total int64
	err := r.db.Model(&model.PlanAccountBalance{}).Where("plan_id = ?", planID).Select("COALESCE(SUM(amount), 0)").Scan(&total).Error
	return total, err
}

func (r *FinanceRepo) GetPlanAccountBalance(planID, accountID uint) (*model.PlanAccountBalance, error) {
	var pab model.PlanAccountBalance
	err := r.db.Where("plan_id = ? AND account_id = ?", planID, accountID).First(&pab).Error
	return &pab, err
}

func (r *FinanceRepo) SavePlanAccountBalance(pab *model.PlanAccountBalance) error {
	if pab.ID == 0 {
		return r.db.Create(pab).Error
	}
	return r.db.Save(pab).Error
}

func (r *FinanceRepo) CreatePlanTransaction(pt *model.PlanTransaction) error {
	return r.db.Create(pt).Error
}

func (r *FinanceRepo) GetActivePlanBalancesForAccount(accountID uint) ([]model.PlanAccountBalance, error) {
	var list []model.PlanAccountBalance
	err := r.db.Table("plan_account_balances").
		Joins("JOIN savings_plans ON savings_plans.id = plan_account_balances.plan_id").
		Where("plan_account_balances.account_id = ? AND plan_account_balances.amount > 0 AND savings_plans.status != 'closed'", accountID).
		Order("savings_plans.priority ASC").
		Select("plan_account_balances.*").
		Find(&list).Error
	return list, err
}
