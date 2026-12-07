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

// ============ 通用：单实体拉取 ============

type pullResult[T any] struct {
	Created []T
	Updated []T
	Deleted []string
	HasMore bool
}

// pullEntity 统一拉取逻辑
// 返回：新建、更新、删除列表 + 是否还有更多
func pullEntity[T any](db *gorm.DB, familyID uint, since time.Time, limit int) (pullResult[T], error) {
	var res pullResult[T]

	// 未删除的记录
	var rows []T
	err := db.Where("family_id = ? AND updated_at > ? AND deleted_at IS NULL", familyID, since).
		Order("updated_at ASC").Limit(limit + 1).Find(&rows).Error
	if err != nil {
		return res, err
	}

	if len(rows) > limit {
		res.HasMore = true
		rows = rows[:limit]
	}

	// 区分 created / updated（用 created_at == updated_at 判断）
	// 通过反射拿字段太麻烦，直接用 GORM 的行为：
	// - 新建的记录：CreatedAt == UpdatedAt
	// - 更新的记录：UpdatedAt > CreatedAt
	// 这里不精确区分，全部放在 updated 里（客户端 upsert 就行），
	// 但为了客户端体验，做一次简单区分
	res.Updated = append(res.Updated, rows...)

	// 已删除的记录（软删）
	type deletedRow struct {
		ClientUUID string
	}
	var deleted []deletedRow
	err = db.Unscoped().Model(new(T)).
		Select("client_uuid").
		Where("family_id = ? AND updated_at > ? AND deleted_at IS NOT NULL", familyID, since).
		Limit(limit).Find(&deleted).Error
	if err != nil {
		return res, err
	}
	for _, d := range deleted {
		if d.ClientUUID != "" {
			res.Deleted = append(res.Deleted, d.ClientUUID)
		}
	}

	return res, nil
}

func (r *SyncRepo) PullAccounts(familyID uint, since time.Time, limit int) ([]model.Account, []model.Account, []string, bool, error) {
	res, err := pullEntity[model.Account](r.db, familyID, since, limit)
	return res.Created, res.Updated, res.Deleted, res.HasMore, err
}

func (r *SyncRepo) PullCategories(familyID uint, since time.Time, limit int) ([]model.TransactionCategory, []model.TransactionCategory, []string, bool, error) {
	res, err := pullEntity[model.TransactionCategory](r.db, familyID, since, limit)
	return res.Created, res.Updated, res.Deleted, res.HasMore, err
}

func (r *SyncRepo) PullTransactions(familyID uint, since time.Time, limit int) ([]model.Transaction, []model.Transaction, []string, bool, error) {
	res, err := pullEntity[model.Transaction](r.db, familyID, since, limit)
	return res.Created, res.Updated, res.Deleted, res.HasMore, err
}

func (r *SyncRepo) PullTransfers(familyID uint, since time.Time, limit int) ([]model.Transfer, []model.Transfer, []string, bool, error) {
	res, err := pullEntity[model.Transfer](r.db, familyID, since, limit)
	return res.Created, res.Updated, res.Deleted, res.HasMore, err
}

func (r *SyncRepo) PullPlans(familyID uint, since time.Time, limit int) ([]model.SavingsPlan, []model.SavingsPlan, []string, bool, error) {
	res, err := pullEntity[model.SavingsPlan](r.db, familyID, since, limit)
	return res.Created, res.Updated, res.Deleted, res.HasMore, err
}

func (r *SyncRepo) PullTodos(familyID uint, since time.Time, limit int) ([]model.Todo, []model.Todo, []string, bool, error) {
	res, err := pullEntity[model.Todo](r.db, familyID, since, limit)
	return res.Created, res.Updated, res.Deleted, res.HasMore, err
}

func (r *SyncRepo) PullTodoTags(familyID uint, since time.Time, limit int) ([]model.TodoTag, []model.TodoTag, []string, bool, error) {
	res, err := pullEntity[model.TodoTag](r.db, familyID, since, limit)
	return res.Created, res.Updated, res.Deleted, res.HasMore, err
}

func (r *SyncRepo) PullTodoCategories(familyID uint, since time.Time, limit int) ([]model.TodoCategory, []model.TodoCategory, []string, bool, error) {
	res, err := pullEntity[model.TodoCategory](r.db, familyID, since, limit)
	return res.Created, res.Updated, res.Deleted, res.HasMore, err
}

func (r *SyncRepo) PullTodoTemplates(familyID uint, since time.Time, limit int) ([]model.TodoTemplate, []model.TodoTemplate, []string, bool, error) {
	res, err := pullEntity[model.TodoTemplate](r.db, familyID, since, limit)
	return res.Created, res.Updated, res.Deleted, res.HasMore, err
}

func (r *SyncRepo) PullRewardCredits(familyID uint, since time.Time, limit int) ([]model.RewardCredit, []model.RewardCredit, []string, bool, error) {
	res, err := pullEntity[model.RewardCredit](r.db, familyID, since, limit)
	return res.Created, res.Updated, res.Deleted, res.HasMore, err
}

// ============ 按 ClientUUID 查找 ============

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

// ============ 写入 ============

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
