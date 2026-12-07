package model

import (
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// 每个需要同步的 model 都调用一下，保证服务端创建的记录也有 ClientUUID
func EnsureClientUUID(db *gorm.DB, record interface{}) {
	if db.Statement.Schema == nil {
		return
	}
	field := db.Statement.Schema.LookUpField("ClientUUID")
	if field == nil {
		return
	}
	current, _ := field.ValueOf(db.Statement.Context, db.Statement.ReflectValue)
	if s, ok := current.(string); !ok || s == "" {
		_ = field.Set(db.Statement.Context, db.Statement.ReflectValue, uuid.NewString())
	}
}

// 注册到每个 model 的 BeforeCreate
func (a *Account) BeforeCreate(tx *gorm.DB) error {
	EnsureClientUUID(tx, a)
	return nil
}

func (c *TransactionCategory) BeforeCreate(tx *gorm.DB) error {
	EnsureClientUUID(tx, c)
	return nil
}

func (t *Transaction) BeforeCreate(tx *gorm.DB) error {
	EnsureClientUUID(tx, t)
	return nil
}

func (t *Transfer) BeforeCreate(tx *gorm.DB) error {
	EnsureClientUUID(tx, t)
	return nil
}

func (p *SavingsPlan) BeforeCreate(tx *gorm.DB) error {
	EnsureClientUUID(tx, p)
	return nil
}

func (t *Todo) BeforeCreate(tx *gorm.DB) error {
	EnsureClientUUID(tx, t)
	return nil
}

func (t *TodoTag) BeforeCreate(tx *gorm.DB) error {
	EnsureClientUUID(tx, t)
	return nil
}

func (c *TodoCategory) BeforeCreate(tx *gorm.DB) error {
	EnsureClientUUID(tx, c)
	return nil
}

func (t *TodoTemplate) BeforeCreate(tx *gorm.DB) error {
	EnsureClientUUID(tx, t)
	return nil
}

func (c *RewardCredit) BeforeCreate(tx *gorm.DB) error {
	EnsureClientUUID(tx, c)
	return nil
}
