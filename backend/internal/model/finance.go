package model

import (
	"time"

	"gorm.io/gorm"
)

// Account 实际资金账户
type Account struct {
	gorm.Model
	FamilyID    uint   `gorm:"index;not null"`
	Name        string `gorm:"type:varchar(50);not null"`
	HolderID    uint   `gorm:"index;not null"`            // 实际持有人 (UserID)
	Group       string `gorm:"type:varchar(30);not null"` // dynamic_expense / savings / fixed_expense
	CarrierType string `gorm:"type:varchar(30);not null"` // bank_card / cash / wechat / alipay / etc.

	InitialBalance int64 `gorm:"not null;default:0"` // 初始余额 (分)
	Balance        int64 `gorm:"not null;default:0"` // 当前真实余额 (分)

	AllowOverdraft bool   `gorm:"default:false"` // 是否允许透支
	IsActive       bool   `gorm:"default:true"`  // 启用状态
	Note           string `gorm:"type:varchar(255)"`
}

// TransactionCategory 收支分类
type TransactionCategory struct {
	gorm.Model
	FamilyID uint   `gorm:"index;not null"`
	Name     string `gorm:"type:varchar(50);not null"`
	Type     string `gorm:"type:varchar(20);not null"` // income / expense
	// 固定支出 / 动态支出 (仅对 expense 有效)
	ExpenseGroup string `gorm:"type:varchar(30)"` // fixed / dynamic

	ParentID  uint `gorm:"index;default:0"` // 父分类 ID，0 表示顶级
	SortOrder int  `gorm:"default:0"`
}

// Transaction 收支流水
type Transaction struct {
	gorm.Model
	FamilyID   uint `gorm:"index;not null"`
	AccountID  uint `gorm:"index;not null"`
	CategoryID uint `gorm:"index;not null"`

	Type   string `gorm:"type:varchar(20);not null"` // income / expense
	Amount int64  `gorm:"not null"`                  // 金额 (分)，始终为正数

	Date time.Time `gorm:"index;not null"` // 交易日期
	Note string    `gorm:"type:varchar(255)"`

	CreatorID uint `gorm:"not null"`
	UpdaterID uint
}

// Transfer 账户间转账
type Transfer struct {
	gorm.Model
	FamilyID      uint      `gorm:"index;not null"`
	FromAccountID uint      `gorm:"index;not null"`
	ToAccountID   uint      `gorm:"index;not null"`
	Amount        int64     `gorm:"not null"` // 金额 (分)
	Date          time.Time `gorm:"index;not null"`
	Note          string    `gorm:"type:varchar(255)"`
	CreatorID     uint      `gorm:"not null"`
}
