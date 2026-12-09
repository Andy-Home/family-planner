package service

import (
	"encoding/json"
	"errors"
	"time"

	"family-planner/backend/internal/model"
	"family-planner/backend/internal/modules/sync/dto"
	"family-planner/backend/internal/shared/contract"

	"gorm.io/gorm"
)

type SyncService struct {
	repo contract.SyncRepository
}

func NewSyncService(repo contract.SyncRepository) *SyncService {
	return &SyncService{repo: repo}
}

const (
	DefaultLimit = 500
	MaxLimit     = 1000
)

// ============ 拉取 ============

func (s *SyncService) PullChanges(familyID uint, role string, since time.Time, limit int) (*dto.SyncPullResp, error) {
	if limit <= 0 || limit > MaxLimit {
		limit = DefaultLimit
	}

	resp := &dto.SyncPullResp{
		ServerTime: time.Now(),
		Changes:    map[string]dto.EntityChanges{},
		HasMore:    false,
	}

	isParent := role == "parent" || role == "admin"
	anyMore := false

	// ============ 家长专属 ============
	if isParent {
		accCreated, accUpdated, accDel, more, err := s.repo.PullAccounts(familyID, since, limit)
		if err != nil {
			return nil, err
		}
		resp.Changes["accounts"] = dto.EntityChanges{
			Created: toIfaceSlice(accCreated),
			Updated: toIfaceSlice(accUpdated),
			Deleted: accDel,
		}
		anyMore = anyMore || more

		catCreated, catUpdated, catDel, more, err := s.repo.PullCategories(familyID, since, limit)
		if err != nil {
			return nil, err
		}
		resp.Changes["categories"] = dto.EntityChanges{
			Created: toIfaceSlice(catCreated),
			Updated: toIfaceSlice(catUpdated),
			Deleted: catDel,
		}
		anyMore = anyMore || more

		txnCreated, txnUpdated, txnDel, more, err := s.repo.PullTransactions(familyID, since, limit)
		if err != nil {
			return nil, err
		}
		resp.Changes["transactions"] = dto.EntityChanges{
			Created: toIfaceSlice(txnCreated),
			Updated: toIfaceSlice(txnUpdated),
			Deleted: txnDel,
		}
		anyMore = anyMore || more

		tfCreated, tfUpdated, tfDel, more, err := s.repo.PullTransfers(familyID, since, limit)
		if err != nil {
			return nil, err
		}
		resp.Changes["transfers"] = dto.EntityChanges{
			Created: toIfaceSlice(tfCreated),
			Updated: toIfaceSlice(tfUpdated),
			Deleted: tfDel,
		}
		anyMore = anyMore || more

		planCreated, planUpdated, planDel, more, err := s.repo.PullPlans(familyID, since, limit)
		if err != nil {
			return nil, err
		}
		resp.Changes["plans"] = dto.EntityChanges{
			Created: toIfaceSlice(planCreated),
			Updated: toIfaceSlice(planUpdated),
			Deleted: planDel,
		}
		anyMore = anyMore || more
	}

	// ============ 双端共享 ============
	todoCreated, todoUpdated, todoDel, more, err := s.repo.PullTodos(familyID, since, limit)
	if err != nil {
		return nil, err
	}
	resp.Changes["todos"] = dto.EntityChanges{
		Created: toIfaceSlice(todoCreated),
		Updated: toIfaceSlice(todoUpdated),
		Deleted: todoDel,
	}
	anyMore = anyMore || more

	tagCreated, tagUpdated, tagDel, more, err := s.repo.PullTodoTags(familyID, since, limit)
	if err != nil {
		return nil, err
	}
	resp.Changes["todo_tags"] = dto.EntityChanges{
		Created: toIfaceSlice(tagCreated),
		Updated: toIfaceSlice(tagUpdated),
		Deleted: tagDel,
	}
	anyMore = anyMore || more

	todoCatCreated, todoCatUpdated, todoCatDel, more, err := s.repo.PullTodoCategories(familyID, since, limit)
	if err != nil {
		return nil, err
	}
	resp.Changes["todo_categories"] = dto.EntityChanges{
		Created: toIfaceSlice(todoCatCreated),
		Updated: toIfaceSlice(todoCatUpdated),
		Deleted: todoCatDel,
	}
	anyMore = anyMore || more

	tplCreated, tplUpdated, tplDel, more, err := s.repo.PullTodoTemplates(familyID, since, limit)
	if err != nil {
		return nil, err
	}
	resp.Changes["todo_templates"] = dto.EntityChanges{
		Created: toIfaceSlice(tplCreated),
		Updated: toIfaceSlice(tplUpdated),
		Deleted: tplDel,
	}
	anyMore = anyMore || more

	creditCreated, creditUpdated, creditDel, more, err := s.repo.PullRewardCredits(familyID, since, limit)
	if err != nil {
		return nil, err
	}
	resp.Changes["reward_credits"] = dto.EntityChanges{
		Created: toIfaceSlice(creditCreated),
		Updated: toIfaceSlice(creditUpdated),
		Deleted: creditDel,
	}
	anyMore = anyMore || more

	resp.HasMore = anyMore
	resp.NextSince = resp.ServerTime
	return resp, nil
}

func toIfaceSlice[T any](in []T) []interface{} {
	out := make([]interface{}, 0, len(in))
	for _, v := range in {
		out = append(out, v)
	}
	return out
}

// ============ 推送 ============

func (s *SyncService) PushChanges(familyID, userID uint, role string, req dto.SyncPushReq) (*dto.SyncPushResp, error) {
	resp := &dto.SyncPushResp{
		ServerTime: time.Now(),
		Results:    make([]dto.SyncResult, 0, len(req.Changes)),
	}

	isParent := role == "parent" || role == "admin"

	for _, change := range req.Changes {
		// 权限：孩子不能推送 transaction
		if change.EntityType == "transaction" && !isParent {
			resp.Results = append(resp.Results, dto.SyncResult{
				ClientUUID: change.ClientUUID,
				Status:     "error",
				ErrorMsg:   "无权限操作记账数据",
			})
			continue
		}

		var result dto.SyncResult
		var err error

		switch change.EntityType {
		case "transaction":
			result, err = s.processTransaction(familyID, userID, change)
		case "todo":
			result, err = s.processTodo(familyID, userID, change)
		default:
			result = dto.SyncResult{
				ClientUUID: change.ClientUUID,
				Status:     "error",
				ErrorMsg:   "不支持的实体类型",
			}
		}

		if err != nil {
			result.ClientUUID = change.ClientUUID
			result.Status = "error"
			result.ErrorMsg = err.Error()
		}
		resp.Results = append(resp.Results, result)
	}

	return resp, nil
}

// ============ 处理 Transaction ============

func (s *SyncService) processTransaction(familyID, userID uint, change dto.SyncChange) (dto.SyncResult, error) {
	existing, err := s.repo.FindTransactionByClientUUID(familyID, change.ClientUUID)
	if err != nil {
		return dto.SyncResult{}, err
	}

	switch change.Op {
	case "create":
		if existing != nil {
			// 幂等：已存在，直接返回
			return okResult(change.ClientUUID, existing.ID, existing.UpdatedAt), nil
		}

		var tx model.Transaction
		if err := json.Unmarshal(change.Data, &tx); err != nil {
			return dto.SyncResult{}, errors.New("data 解析失败")
		}
		tx.FamilyID = familyID
		tx.CreatorID = userID
		tx.ClientUUID = change.ClientUUID
		tx.ID = 0
		tx.CreatedAt = time.Time{}
		tx.UpdatedAt = time.Time{}
		tx.DeletedAt = gorm.DeletedAt{}

		if err := s.repo.Transaction(func(txRepo contract.SyncRepository) error {
			if err := txRepo.CreateTransaction(&tx); err != nil {
				return err
			}
			// 余额联动：直接复用你的 deductFunds 逻辑会更完整，
			// 这里简化：收入 +，支出 -
			acc, err := txRepo.FindAccountByID(familyID, tx.AccountID)
			if err != nil {
				return errors.New("账户不存在")
			}
			if tx.Type == "income" {
				acc.Balance += tx.Amount
				acc.UnallocatedBalance += tx.Amount
			} else {
				acc.Balance -= tx.Amount
				acc.UnallocatedBalance -= tx.Amount
			}
			return txRepo.UpdateAccount(acc)
		}); err != nil {
			return dto.SyncResult{}, err
		}
		return okResult(change.ClientUUID, tx.ID, tx.UpdatedAt), nil

	case "update":
		if existing == nil {
			return conflictResult(change, nil, "update_delete"), nil
		}
		if existing.DeletedAt.Valid {
			return conflictResult(change, existing, "delete_update"), nil
		}
		if change.BaseVersion != nil && existing.UpdatedAt.After(*change.BaseVersion) {
			return conflictResult(change, existing, "update_update"), nil
		}

		var incoming model.Transaction
		if err := json.Unmarshal(change.Data, &incoming); err != nil {
			return dto.SyncResult{}, errors.New("data 解析失败")
		}

		// 处理金额差异
		if err := s.repo.Transaction(func(txRepo contract.SyncRepository) error {
			// 查账户
			acc, err := txRepo.FindAccountByID(familyID, existing.AccountID)
			if err != nil {
				return errors.New("账户不存在")
			}

			// 计算差异
			diff := incoming.Amount - existing.Amount

			if diff != 0 {
				if existing.Type == "income" {
					acc.Balance += diff
					acc.UnallocatedBalance += diff
				} else {
					// 支出：先回退旧金额，再扣新金额
					// 简化：支出金额差异，直接用 diff 反向调整
					acc.Balance -= diff
					acc.UnallocatedBalance -= diff
				}
				if err := txRepo.UpdateAccount(acc); err != nil {
					return err
				}
			}

			// 更新交易
			existing.CategoryID = incoming.CategoryID
			existing.Amount = incoming.Amount
			existing.Date = incoming.Date
			existing.Note = incoming.Note
			existing.UpdaterID = userID
			return txRepo.UpdateTransaction(existing)
		}); err != nil {
			return dto.SyncResult{}, err
		}
		return okResult(change.ClientUUID, existing.ID, existing.UpdatedAt), nil

	case "delete":
		if existing == nil {
			return okResult(change.ClientUUID, 0, time.Now()), nil // 幂等
		}
		if change.BaseVersion != nil && existing.UpdatedAt.After(*change.BaseVersion) {
			return conflictResult(change, existing, "delete_update"), nil
		}
		if err := s.repo.SoftDeleteTransaction(existing.ID); err != nil {
			return dto.SyncResult{}, err
		}
		return okResult(change.ClientUUID, existing.ID, time.Now()), nil
	}

	return dto.SyncResult{}, errors.New("未知 op")
}

// ============ 处理 Todo ============

func (s *SyncService) processTodo(familyID, userID uint, change dto.SyncChange) (dto.SyncResult, error) {
	existing, err := s.repo.FindTodoByClientUUID(familyID, change.ClientUUID)
	if err != nil {
		return dto.SyncResult{}, err
	}

	switch change.Op {
	case "create":
		if existing != nil {
			return okResult(change.ClientUUID, existing.ID, existing.UpdatedAt), nil
		}
		var t model.Todo
		if err := json.Unmarshal(change.Data, &t); err != nil {
			return dto.SyncResult{}, errors.New("data 解析失败")
		}
		t.FamilyID = familyID
		t.CreatorID = userID
		t.ClientUUID = change.ClientUUID
		t.ID = 0
		t.CreatedAt = time.Time{}
		t.UpdatedAt = time.Time{}
		t.DeletedAt = gorm.DeletedAt{}

		if err := s.repo.CreateTodo(&t); err != nil {
			return dto.SyncResult{}, err
		}
		return okResult(change.ClientUUID, t.ID, t.UpdatedAt), nil

	case "update":
		if existing == nil {
			return conflictResult(change, nil, "update_delete"), nil
		}
		if existing.DeletedAt.Valid {
			return conflictResult(change, existing, "delete_update"), nil
		}
		if change.BaseVersion != nil && existing.UpdatedAt.After(*change.BaseVersion) {
			return conflictResult(change, existing, "update_update"), nil
		}

		var incoming model.Todo
		if err := json.Unmarshal(change.Data, &incoming); err != nil {
			return dto.SyncResult{}, errors.New("data 解析失败")
		}
		// 只允许修改用户可编辑的字段
		existing.Title = incoming.Title
		existing.Description = incoming.Description
		existing.Completed = incoming.Completed
		existing.Abandoned = incoming.Abandoned
		existing.DueDate = incoming.DueDate
		existing.Priority = incoming.Priority
		existing.CategoryID = incoming.CategoryID

		if err := s.repo.UpdateTodo(existing); err != nil {
			return dto.SyncResult{}, err
		}
		return okResult(change.ClientUUID, existing.ID, existing.UpdatedAt), nil

	case "delete":
		if existing == nil {
			return okResult(change.ClientUUID, 0, time.Now()), nil
		}
		if change.BaseVersion != nil && existing.UpdatedAt.After(*change.BaseVersion) {
			return conflictResult(change, existing, "delete_update"), nil
		}
		if err := s.repo.SoftDeleteTodo(existing.ID); err != nil {
			return dto.SyncResult{}, err
		}
		return okResult(change.ClientUUID, existing.ID, time.Now()), nil
	}

	return dto.SyncResult{}, errors.New("未知 op")
}

// ============ 工具 ============

func okResult(uuid string, serverID uint, updatedAt time.Time) dto.SyncResult {
	return dto.SyncResult{
		ClientUUID:      uuid,
		Status:          "ok",
		ServerID:        &serverID,
		ServerUpdatedAt: &updatedAt,
	}
}

func conflictResult(change dto.SyncChange, existing interface{}, conflictType string) dto.SyncResult {
	var serverData json.RawMessage
	if existing != nil {
		b, _ := json.Marshal(existing)
		serverData = b
	}
	return dto.SyncResult{
		ClientUUID:   change.ClientUUID,
		Status:       "conflict",
		ConflictType: conflictType,
		ServerData:   serverData,
		ClientData:   change.Data,
	}
}
