package repository

import (
	"errors"
	"time"

	"family-planner/backend/internal/model"
	"family-planner/backend/internal/shared/contract"

	"gorm.io/gorm"
)

type SyncRepo struct {
	db *gorm.DB
}

func NewSyncRepo(db *gorm.DB) *SyncRepo {
	return &SyncRepo{db: db}
}

func (r *SyncRepo) Transaction(fn func(txRepo contract.SyncRepository) error) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		return fn(&SyncRepo{db: tx})
	})
}

// ============================================================
// 通用辅助（显式类型，不用泛型）
// ============================================================

type deletedRow struct {
	ClientUUID string
}

func (r *SyncRepo) queryDeleted(tableModel interface{}, tableName string, familyID uint, since time.Time, limit int) ([]string, error) {
	q := r.db.Unscoped().Model(tableModel).
		Select("client_uuid").
		Where("family_id = ? AND deleted_at IS NOT NULL", familyID)
	if !since.IsZero() {
		q = q.Where("updated_at > ?", since)
	}
	var deleted []deletedRow
	if err := q.Limit(limit).Find(&deleted).Error; err != nil {
		return nil, err
	}
	result := make([]string, 0, len(deleted))
	for _, d := range deleted {
		if d.ClientUUID != "" {
			result = append(result, d.ClientUUID)
		}
	}
	return result, nil
}

// ============================================================
// Accounts
// ============================================================

func (r *SyncRepo) PullAccounts(familyID uint, since time.Time, limit int) ([]model.Account, []model.Account, []string, bool, error) {
	var rows []model.Account
	q := r.db.Where("family_id = ? AND deleted_at IS NULL", familyID)
	if !since.IsZero() {
		q = q.Where("updated_at > ?", since)
	}
	if err := q.Order("updated_at ASC").Limit(limit + 1).Find(&rows).Error; err != nil {
		return nil, nil, nil, false, err
	}
	hasMore := len(rows) > limit
	if hasMore {
		rows = rows[:limit]
	}
	var created, updated []model.Account
	for _, row := range rows {
		if row.UpdatedAt.Sub(row.CreatedAt) < 5*time.Second {
			created = append(created, row)
		} else {
			updated = append(updated, row)
		}
	}
	deleted, err := r.queryDeleted(&model.Account{}, "accounts", familyID, since, limit)
	return created, updated, deleted, hasMore, err
}

// ============================================================
// TransactionCategories
// ============================================================

func (r *SyncRepo) PullCategories(familyID uint, since time.Time, limit int) ([]model.TransactionCategory, []model.TransactionCategory, []string, bool, error) {
	var rows []model.TransactionCategory
	q := r.db.Where("family_id = ? AND deleted_at IS NULL", familyID)
	if !since.IsZero() {
		q = q.Where("updated_at > ?", since)
	}
	if err := q.Order("updated_at ASC").Limit(limit + 1).Find(&rows).Error; err != nil {
		return nil, nil, nil, false, err
	}
	hasMore := len(rows) > limit
	if hasMore {
		rows = rows[:limit]
	}
	var created, updated []model.TransactionCategory
	for _, row := range rows {
		if row.UpdatedAt.Sub(row.CreatedAt) < 5*time.Second {
			created = append(created, row)
		} else {
			updated = append(updated, row)
		}
	}
	deleted, err := r.queryDeleted(&model.TransactionCategory{}, "categories", familyID, since, limit)
	return created, updated, deleted, hasMore, err
}

// ============================================================
// Transactions
// ============================================================

func (r *SyncRepo) PullTransactions(familyID uint, since time.Time, limit int) ([]model.Transaction, []model.Transaction, []string, bool, error) {
	var rows []model.Transaction
	q := r.db.Where("family_id = ? AND deleted_at IS NULL", familyID)
	if !since.IsZero() {
		q = q.Where("updated_at > ?", since)
	}
	if err := q.Order("updated_at ASC").Limit(limit + 1).Find(&rows).Error; err != nil {
		return nil, nil, nil, false, err
	}
	hasMore := len(rows) > limit
	if hasMore {
		rows = rows[:limit]
	}
	var created, updated []model.Transaction
	for _, row := range rows {
		if row.UpdatedAt.Sub(row.CreatedAt) < 5*time.Second {
			created = append(created, row)
		} else {
			updated = append(updated, row)
		}
	}
	deleted, err := r.queryDeleted(&model.Transaction{}, "transactions", familyID, since, limit)
	return created, updated, deleted, hasMore, err
}

// ============================================================
// Transfers
// ============================================================

func (r *SyncRepo) PullTransfers(familyID uint, since time.Time, limit int) ([]model.Transfer, []model.Transfer, []string, bool, error) {
	var rows []model.Transfer
	q := r.db.Where("family_id = ? AND deleted_at IS NULL", familyID)
	if !since.IsZero() {
		q = q.Where("updated_at > ?", since)
	}
	if err := q.Order("updated_at ASC").Limit(limit + 1).Find(&rows).Error; err != nil {
		return nil, nil, nil, false, err
	}
	hasMore := len(rows) > limit
	if hasMore {
		rows = rows[:limit]
	}
	var created, updated []model.Transfer
	for _, row := range rows {
		if row.UpdatedAt.Sub(row.CreatedAt) < 5*time.Second {
			created = append(created, row)
		} else {
			updated = append(updated, row)
		}
	}
	deleted, err := r.queryDeleted(&model.Transfer{}, "transfers", familyID, since, limit)
	return created, updated, deleted, hasMore, err
}

// ============================================================
// SavingsPlans
// ============================================================

func (r *SyncRepo) PullPlans(familyID uint, since time.Time, limit int) ([]model.SavingsPlan, []model.SavingsPlan, []string, bool, error) {
	var rows []model.SavingsPlan
	q := r.db.Where("family_id = ? AND deleted_at IS NULL", familyID)
	if !since.IsZero() {
		q = q.Where("updated_at > ?", since)
	}
	if err := q.Order("updated_at ASC").Limit(limit + 1).Find(&rows).Error; err != nil {
		return nil, nil, nil, false, err
	}
	hasMore := len(rows) > limit
	if hasMore {
		rows = rows[:limit]
	}
	var created, updated []model.SavingsPlan
	for _, row := range rows {
		if row.UpdatedAt.Sub(row.CreatedAt) < 5*time.Second {
			created = append(created, row)
		} else {
			updated = append(updated, row)
		}
	}
	deleted, err := r.queryDeleted(&model.SavingsPlan{}, "savings_plans", familyID, since, limit)
	return created, updated, deleted, hasMore, err
}

// ============================================================
// Todos
// ============================================================

func (r *SyncRepo) PullTodos(familyID uint, since time.Time, limit int) ([]model.Todo, []model.Todo, []string, bool, error) {
	var rows []model.Todo
	q := r.db.Where("family_id = ? AND deleted_at IS NULL", familyID)
	if !since.IsZero() {
		q = q.Where("updated_at > ?", since)
	}
	if err := q.Order("updated_at ASC").Limit(limit + 1).Find(&rows).Error; err != nil {
		return nil, nil, nil, false, err
	}
	hasMore := len(rows) > limit
	if hasMore {
		rows = rows[:limit]
	}
	var created, updated []model.Todo
	for _, row := range rows {
		if row.UpdatedAt.Sub(row.CreatedAt) < 5*time.Second {
			created = append(created, row)
		} else {
			updated = append(updated, row)
		}
	}
	deleted, err := r.queryDeleted(&model.Todo{}, "todos", familyID, since, limit)
	return created, updated, deleted, hasMore, err
}

// ============================================================
// TodoTags
// ============================================================

func (r *SyncRepo) PullTodoTags(familyID uint, since time.Time, limit int) ([]model.TodoTag, []model.TodoTag, []string, bool, error) {
	var rows []model.TodoTag
	q := r.db.Where("family_id = ? AND deleted_at IS NULL", familyID)
	if !since.IsZero() {
		q = q.Where("updated_at > ?", since)
	}
	if err := q.Order("updated_at ASC").Limit(limit + 1).Find(&rows).Error; err != nil {
		return nil, nil, nil, false, err
	}
	hasMore := len(rows) > limit
	if hasMore {
		rows = rows[:limit]
	}
	var created, updated []model.TodoTag
	for _, row := range rows {
		if row.UpdatedAt.Sub(row.CreatedAt) < 5*time.Second {
			created = append(created, row)
		} else {
			updated = append(updated, row)
		}
	}
	deleted, err := r.queryDeleted(&model.TodoTag{}, "todo_tags", familyID, since, limit)
	return created, updated, deleted, hasMore, err
}

// ============================================================
// TodoCategories
// ============================================================

func (r *SyncRepo) PullTodoCategories(familyID uint, since time.Time, limit int) ([]model.TodoCategory, []model.TodoCategory, []string, bool, error) {
	var rows []model.TodoCategory
	q := r.db.Where("family_id = ? AND deleted_at IS NULL", familyID)
	if !since.IsZero() {
		q = q.Where("updated_at > ?", since)
	}
	if err := q.Order("updated_at ASC").Limit(limit + 1).Find(&rows).Error; err != nil {
		return nil, nil, nil, false, err
	}
	hasMore := len(rows) > limit
	if hasMore {
		rows = rows[:limit]
	}
	var created, updated []model.TodoCategory
	for _, row := range rows {
		if row.UpdatedAt.Sub(row.CreatedAt) < 5*time.Second {
			created = append(created, row)
		} else {
			updated = append(updated, row)
		}
	}
	deleted, err := r.queryDeleted(&model.TodoCategory{}, "todo_categories", familyID, since, limit)
	return created, updated, deleted, hasMore, err
}

// ============================================================
// TodoTemplates
// ============================================================

func (r *SyncRepo) PullTodoTemplates(familyID uint, since time.Time, limit int) ([]model.TodoTemplate, []model.TodoTemplate, []string, bool, error) {
	var rows []model.TodoTemplate
	q := r.db.Where("family_id = ? AND deleted_at IS NULL", familyID)
	if !since.IsZero() {
		q = q.Where("updated_at > ?", since)
	}
	if err := q.Order("updated_at ASC").Limit(limit + 1).Find(&rows).Error; err != nil {
		return nil, nil, nil, false, err
	}
	hasMore := len(rows) > limit
	if hasMore {
		rows = rows[:limit]
	}
	var created, updated []model.TodoTemplate
	for _, row := range rows {
		if row.UpdatedAt.Sub(row.CreatedAt) < 5*time.Second {
			created = append(created, row)
		} else {
			updated = append(updated, row)
		}
	}
	deleted, err := r.queryDeleted(&model.TodoTemplate{}, "todo_templates", familyID, since, limit)
	return created, updated, deleted, hasMore, err
}

// ============================================================
// RewardCredits
// ============================================================

func (r *SyncRepo) PullRewardCredits(familyID uint, since time.Time, limit int) ([]model.RewardCredit, []model.RewardCredit, []string, bool, error) {
	var rows []model.RewardCredit
	q := r.db.Where("family_id = ? AND deleted_at IS NULL", familyID)
	if !since.IsZero() {
		q = q.Where("updated_at > ?", since)
	}
	if err := q.Order("updated_at ASC").Limit(limit + 1).Find(&rows).Error; err != nil {
		return nil, nil, nil, false, err
	}
	hasMore := len(rows) > limit
	if hasMore {
		rows = rows[:limit]
	}
	var created, updated []model.RewardCredit
	for _, row := range rows {
		if row.UpdatedAt.Sub(row.CreatedAt) < 5*time.Second {
			created = append(created, row)
		} else {
			updated = append(updated, row)
		}
	}
	deleted, err := r.queryDeleted(&model.RewardCredit{}, "reward_credits", familyID, since, limit)
	return created, updated, deleted, hasMore, err
}

// ============================================================
// 按 ClientUUID 查找 / 写入（不变）
// ============================================================

func (r *SyncRepo) FindTransactionByClientUUID(familyID uint, clientUUID string) (*model.Transaction, error) {
	var tx model.Transaction
	err := r.db.Where("family_id = ? AND client_uuid = ?", familyID, clientUUID).First(&tx).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &tx, err
}

func (r *SyncRepo) FindTodoByClientUUID(familyID uint, clientUUID string) (*model.Todo, error) {
	var t model.Todo
	err := r.db.Where("family_id = ? AND client_uuid = ?", familyID, clientUUID).First(&t).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &t, err
}

func (r *SyncRepo) CreateTransaction(tx *model.Transaction) error { return r.db.Create(tx).Error }
func (r *SyncRepo) UpdateTransaction(tx *model.Transaction) error { return r.db.Save(tx).Error }
func (r *SyncRepo) SoftDeleteTransaction(id uint) error {
	return r.db.Delete(&model.Transaction{}, id).Error
}

func (r *SyncRepo) CreateTodo(t *model.Todo) error { return r.db.Create(t).Error }
func (r *SyncRepo) UpdateTodo(t *model.Todo) error { return r.db.Save(t).Error }
func (r *SyncRepo) SoftDeleteTodo(id uint) error {
	return r.db.Delete(&model.Todo{}, id).Error
}

func (r *SyncRepo) FindAccountByID(familyID, id uint) (*model.Account, error) {
	var acc model.Account
	err := r.db.Where("family_id = ?", familyID).First(&acc, id).Error
	return &acc, err
}

func (r *SyncRepo) UpdateAccount(acc *model.Account) error {
	return r.db.Save(acc).Error
}
