package contract

import (
	"time"

	"family-planner/backend/internal/model"
)

type SyncRepository interface {
	// 拉取：查询某家庭某时间以来的变更
	PullAccounts(familyID uint, since time.Time, limit int) (created, updated []model.Account, deleted []string, hasMore bool, err error)
	PullCategories(familyID uint, since time.Time, limit int) (created, updated []model.TransactionCategory, deleted []string, hasMore bool, err error)
	PullTransactions(familyID uint, since time.Time, limit int) (created, updated []model.Transaction, deleted []string, hasMore bool, err error)
	PullTransfers(familyID uint, since time.Time, limit int) (created, updated []model.Transfer, deleted []string, hasMore bool, err error)
	PullPlans(familyID uint, since time.Time, limit int) (created, updated []model.SavingsPlan, deleted []string, hasMore bool, err error)
	PullTodos(familyID uint, since time.Time, limit int) (created, updated []model.Todo, deleted []string, hasMore bool, err error)
	PullTodoTags(familyID uint, since time.Time, limit int) (created, updated []model.TodoTag, deleted []string, hasMore bool, err error)
	PullTodoCategories(familyID uint, since time.Time, limit int) (created, updated []model.TodoCategory, deleted []string, hasMore bool, err error)
	PullTodoTemplates(familyID uint, since time.Time, limit int) (created, updated []model.TodoTemplate, deleted []string, hasMore bool, err error)
	PullRewardCredits(familyID uint, since time.Time, limit int) (created, updated []model.RewardCredit, deleted []string, hasMore bool, err error)

	// 推送：按 ClientUUID 查现有记录
	FindTransactionByClientUUID(familyID uint, clientUUID string) (*model.Transaction, error)
	FindTodoByClientUUID(familyID uint, clientUUID string) (*model.Todo, error)

	// 复用现有 Repo 的能力（新建、更新、软删）
	Transaction(fn func(txRepo SyncRepository) error) error
	CreateTransaction(tx *model.Transaction) error
	UpdateTransaction(tx *model.Transaction) error
	SoftDeleteTransaction(id uint) error

	CreateTodo(t *model.Todo) error
	UpdateTodo(t *model.Todo) error
	SoftDeleteTodo(id uint) error

	// 事务内使用（用于记账的余额联动）
	FindAccountByID(familyID, id uint) (*model.Account, error)
	UpdateAccount(acc *model.Account) error
}
