package model

import (
	"reflect"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/schema"
)

/**
 * EnsureClientUUID 给记录的 ClientUUID 字段填充 UUID。
 *
 * 支持两种场景：
 *  1. db.Statement.ReflectValue 是单个 struct（Create 单条记录）
 *  2. db.Statement.ReflectValue 是 slice（Create 批量 / 关联批量）
 */
func EnsureClientUUID(db *gorm.DB, record interface{}) {
	if db.Statement.Schema == nil {
		return
	}
	field := db.Statement.Schema.LookUpField("ClientUUID")
	if field == nil {
		return
	}

	rv := db.Statement.ReflectValue
	if !rv.IsValid() {
		return
	}

	switch rv.Kind() {
	case reflect.Struct:
		ensureSingle(rv, field, db)
	case reflect.Slice, reflect.Array:
		for i := 0; i < rv.Len(); i++ {
			ensureSingle(rv.Index(i), field, db)
		}
	}
}

// ⭐ 参数类型改成 *schema.Field
func ensureSingle(rv reflect.Value, field *schema.Field, db *gorm.DB) {
	if rv.Kind() == reflect.Pointer {
		if rv.IsNil() {
			return
		}
		rv = rv.Elem()
	}
	if rv.Kind() != reflect.Struct {
		return
	}

	current, _ := field.ValueOf(db.Statement.Context, rv)
	if s, ok := current.(string); ok && s != "" {
		return
	}

	newUUID := uuid.NewString()
	_ = field.Set(db.Statement.Context, rv, newUUID)
}

// ============ 各 model 的 BeforeCreate ============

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
