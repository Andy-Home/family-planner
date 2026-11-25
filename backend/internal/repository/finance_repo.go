package repository

import (
	"family-planner/backend/internal/model"

	"gorm.io/gorm"
)

type FinanceRepo struct{ db *gorm.DB }

func NewFinanceRepo(db *gorm.DB) *FinanceRepo {
	return &FinanceRepo{db: db}
}

func (r *FinanceRepo) GetDB() *gorm.DB { return r.db }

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

func (r *FinanceRepo) ListCategories(familyID uint) ([]model.TransactionCategory, error) {
	var cats []model.TransactionCategory
	err := r.db.Where("family_id = ?", familyID).Order("sort_order ASC").Find(&cats).Error
	return cats, err
}

func (r *FinanceRepo) CreateCategory(cat *model.TransactionCategory) error {
	return r.db.Create(cat).Error
}

func (r *FinanceRepo) CreateTransaction(tx *model.Transaction) error {
	return r.db.Create(tx).Error
}

func (r *FinanceRepo) CreateTransfer(tf *model.Transfer) error {
	return r.db.Create(tf).Error
}
