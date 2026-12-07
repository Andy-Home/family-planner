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

	// 家长可拉取全部；孩子只能拉 Todo / 奖励相关
	isParent := role == "parent" || role == "admin"

	anyMore := false

	if isParent {
		accs, _, accDel, more, err := s.repo.PullAccounts(familyID, since, limit)
		if err != nil {
			return nil, err
		}
		resp.Changes["accounts"] = dto.EntityChanges{Created: toIfaceSlice(accs), Deleted: accDel}
		anyMore = anyMore || more

		cats, _, catDel, more, err := s.repo.PullCategories(familyID, since, limit)
		if err != nil {
			return nil, err
		}
		resp.Changes["categories"] = dto.EntityChanges{Created: toIfaceSlice(cats), Deleted: catDel}
		anyMore = anyMore || more

		txns, _, txnDel, more, err := s.repo.PullTransactions(familyID, since, limit)
		if err != nil {
			return nil, err
		}
		resp.Changes["transactions"] = dto.EntityChanges{Created: toIfaceSlice(txns), Deleted: txnDel}
		anyMore = anyMore || more

		tfs, _, tfDel, more, err := s.repo.PullTransfers(familyID, since, limit)
		if err != nil {
			return nil, err
		}
		resp.Changes["transfers"] = dto.EntityChanges{Created: toIfaceSlice(tfs), Deleted: tfDel}
		anyMore = anyMore || more

		plans, _, planDel, more, err := s.repo.PullPlans(familyID, since, limit)
		if err != nil {
			return nil, err
		}
		resp.Changes["plans"] = dto.EntityChanges{Created: toIfaceSlice(plans), Deleted: planDel}
		anyMore = anyMore || more
	}

	// 双端共享
	todos, _, todoDel, more, err := s.repo.PullTodos(familyID, since, limit)
	if err != nil {
		return nil, err
	}
	resp.Changes["todos"] = dto.EntityChanges{Created: toIfaceSlice(todos), Deleted: todoDel}
	anyMore = anyMore || more

	tags, _, tagDel, more, err := s.repo.PullTodoTags(familyID, since, limit)
	if err != nil {
		return nil, err
	}
	resp.Changes["todo_tags"] = dto.EntityChanges{Created: toIfaceSlice(tags), Deleted: tagDel}
	anyMore = anyMore || more

	todoCats, _, todoCatDel, more, err := s.repo.PullTodoCategories(familyID, since, limit)
	if err != nil {
		return nil, err
	}
	resp.Changes["todo_categories"] = dto.EntityChanges{Created: toIfaceSlice(todoCats), Deleted: todoCatDel}
	anyMore = anyMore || more

	tpls, _, tplDel, more, err := s.repo.PullTodoTemplates(familyID, since, limit)
	if err != nil {
		return nil, err
	}
	resp.Changes["todo_templates"] = dto.EntityChanges{Created: toIfaceSlice(tpls), Deleted: tplDel}
	anyMore = anyMore || more

	credits, _, creditDel, more, err := s.repo.PullRewardCredits(familyID, since, limit)
	if err != nil {
		return nil, err
	}
	resp.Changes["reward_credits"] = dto.EntityChanges{Created: toIfaceSlice(credits), Deleted: creditDel}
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
		existing.Note = incoming.Note
		existing.Amount = incoming.Amount
		existing.Date = incoming.Date
		existing.CategoryID = incoming.CategoryID
		existing.UpdaterID = userID

		if err := s.repo.UpdateTransaction(existing); err != nil {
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
