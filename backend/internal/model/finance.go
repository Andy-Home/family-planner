package model

import (
	"time"

	"gorm.io/gorm"
)

// Account 实际资金账户
type Account struct {
	gorm.Model
	ClientUUID  string `gorm:"type:varchar(36);index;default:''" json:"ClientUUID"`
	FamilyID    uint   `gorm:"index;not null"`
	Name        string `gorm:"type:varchar(50);not null"`
	HolderID    uint   `gorm:"index;not null"`            // 实际持有人 (UserID)
	Group       string `gorm:"type:varchar(30);not null"` // dynamic_expense / savings / fixed_expense
	CarrierType string `gorm:"type:varchar(30);not null"` // bank_card / cash / wechat / alipay / etc.

	InitialBalance     int64 `gorm:"not null;default:0"` // 初始余额 (分)
	Balance            int64 `gorm:"not null;default:0"` // 当前真实余额 (分)
	UnallocatedBalance int64 `gorm:"not null;default:0"` // 未分配余额

	AllowOverdraft bool   `gorm:"default:false"` // 是否允许透支
	IsActive       bool   `gorm:"default:true"`  // 启用状态
	Note           string `gorm:"type:varchar(255)"`
}

// TransactionCategory 收支分类
type TransactionCategory struct {
	gorm.Model
	ClientUUID string `gorm:"type:varchar(36);index;default:''" json:"ClientUUID"`
	FamilyID   uint   `gorm:"index;not null"`
	Name       string `gorm:"type:varchar(50);not null"`
	Type       string `gorm:"type:varchar(20);not null"` // income / expense
	Icon       string `gorm:"type:varchar(20);not null"`
	// 固定支出 / 动态支出 (仅对 expense 有效)
	ExpenseGroup string `gorm:"type:varchar(30)"` // fixed / dynamic

	ParentID  uint `gorm:"index;default:0"` // 父分类 ID，0 表示顶级
	SortOrder int  `gorm:"default:0"`
}

// Transaction 收支流水
type Transaction struct {
	gorm.Model
	ClientUUID string `gorm:"type:varchar(36);index;default:''" json:"ClientUUID"`
	FamilyID   uint   `gorm:"index;not null"`
	AccountID  uint   `gorm:"index;not null"`
	CategoryID uint   `gorm:"index;not null"`

	Account  *Account             `gorm:"foreignKey:AccountID;references:ID"`
	Category *TransactionCategory `gorm:"foreignKey:CategoryID;references:ID"`

	Type   string `gorm:"type:varchar(20);not null"` // income / expense
	Amount int64  `gorm:"not null"`                  // 金额 (分)，始终为正数

	Date       time.Time `gorm:"index;not null"` // 交易日期
	Note       string    `gorm:"type:varchar(255)"`
	IsReversed bool      `gorm:"default:false"`

	CreatorID uint `gorm:"not null;index"`
	UpdaterID uint `gorm:"not null;default:0;index"`
}

// Transfer 账户间转账
type Transfer struct {
	gorm.Model
	ClientUUID    string    `gorm:"type:varchar(36);index;default:''" json:"ClientUUID"`
	FamilyID      uint      `gorm:"index;not null" json:"FamilyID"`
	FromAccountID uint      `gorm:"index;not null" json:"FromAccountID"`
	ToAccountID   uint      `gorm:"index;not null" json:"ToAccountID"`
	Amount        int64     `gorm:"type:bigint;not null" json:"Amount"` // 金额 (分)
	Date          time.Time `gorm:"index;not null" json:"Date"`
	Note          string    `gorm:"type:varchar(255)" json:"Note"`
	CreatorID     uint      `gorm:"not null;index" json:"CreatorID"`
	UpdaterID     uint      `gorm:"not null;index" json:"UpdaterID"`

	FromAccount *Account `gorm:"foreignKey:FromAccountID;references:ID"`
	ToAccount   *Account `gorm:"foreignKey:ToAccountID;references:ID"`
}

// SavingsPlan 储蓄计划
type SavingsPlan struct {
	gorm.Model
	ClientUUID   string `gorm:"type:varchar(36);index;default:''" json:"ClientUUID"`
	FamilyID     uint   `gorm:"index;not null"`
	Name         string `gorm:"type:varchar(50);not null"`
	TargetAmount int64  `gorm:"default:0"`                         // 目标金额(分)，0表示无目标
	Priority     int    `gorm:"default:0"`                         // 自动释放优先级，越小越优先
	Status       string `gorm:"type:varchar(20);default:'active'"` // active / achieved / closed
}

// PlanAccountBalance 计划-账户 资金分配记录
type PlanAccountBalance struct {
	gorm.Model
	FamilyID  uint  `gorm:"index;not null"`
	PlanID    uint  `gorm:"index;not null"`
	AccountID uint  `gorm:"index;not null"`
	Amount    int64 `gorm:"not null;default:0"` // 该计划在此账户里圈了多少钱
}

// PlanTransaction 计划存取记录
type PlanTransaction struct {
	gorm.Model
	FamilyID  uint   `gorm:"index;not null" json:"FamilyID"`
	PlanID    uint   `gorm:"index;not null" json:"PlanID"`
	AccountID uint   `gorm:"index;not null" json:"AccountID"`
	Type      string `gorm:"type:varchar(20);not null;index" json:"Type"` // deposit / withdraw / release / reversal
	Amount    int64  `gorm:"type:bigint;not null" json:"Amount"`
	Reason    string `gorm:"type:varchar(255);not null;default:''" json:"Reason"`
	CreatorID uint   `gorm:"not null;index" json:"CreatorID"`
	UpdaterID uint   `gorm:"not null;index" json:"UpdaterID"`
}

// TransactionSource 资金来源明细（用于支出时分摊）
type TransactionSource struct {
	gorm.Model
	TransactionID uint   `gorm:"index;not null"`
	AccountID     uint   `gorm:"index;not null"`
	SourceType    string `gorm:"type:varchar(20);not null;index"` // unallocated / savings_plan / overdraft
	PlanID        uint   `gorm:"index;default:0"`                 // 仅 savings_plan 来源有值
	Amount        int64  `gorm:"type:bigint;not null"`            // 分配金额
}
