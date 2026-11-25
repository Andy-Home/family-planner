package contract

import (
	"family-planner/backend/internal/model"

	"gorm.io/gorm"
)

type FinanceRepository interface {
	// 账户
	CreateAccount(acc *model.Account) error
	ListAccounts(familyID uint) ([]model.Account, error)
	FindAccountByID(familyID, id uint) (*model.Account, error)
	UpdateAccount(acc *model.Account) error

	// 分类
	ListCategories(familyID uint) ([]model.TransactionCategory, error)
	CreateCategory(cat *model.TransactionCategory) error

	// 交易与转账
	CreateTransaction(tx *model.Transaction) error
	CreateTransfer(tf *model.Transfer) error
	GetDB() *gorm.DB // 用于事务
}
