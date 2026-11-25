package service

import (
	"errors"
	"math"

	"family-planner/backend/internal/dto"
	"family-planner/backend/internal/model"
	"family-planner/backend/internal/service/contract"

	"gorm.io/gorm"
)

type FinanceService struct {
	repo contract.FinanceRepository
}

func NewFinanceService(repo contract.FinanceRepository) *FinanceService {
	return &FinanceService{repo: repo}
}

// 辅助：元转分
func yuanToFen(yuan float64) int64 {
	return int64(math.Round(yuan * 100))
}

// ============ 账户 ============

func (s *FinanceService) CreateAccount(familyID uint, req dto.CreateAccountReq) (*model.Account, error) {
	initFen := yuanToFen(req.InitialBalance)
	acc := &model.Account{
		FamilyID:           familyID,
		Name:               req.Name,
		HolderID:           req.HolderID,
		Group:              req.Group,
		CarrierType:        req.CarrierType,
		InitialBalance:     initFen,
		Balance:            initFen, // 初始余额直接等于当前余额
		UnallocatedBalance: initFen,
		AllowOverdraft:     req.AllowOverdraft,
		IsActive:           true,
		Note:               req.Note,
	}
	if err := s.repo.CreateAccount(acc); err != nil {
		return nil, err
	}
	return acc, nil
}

func (s *FinanceService) ListAccounts(familyID uint) ([]model.Account, error) {
	return s.repo.ListAccounts(familyID)
}

// UpdateAccount 更新账户信息
func (s *FinanceService) UpdateAccount(familyID, id uint, req dto.CreateAccountReq) error {
	acc, err := s.repo.FindAccountByID(familyID, id)
	if err != nil {
		return errors.New("账户不存在")
	}
	acc.Name = req.Name
	acc.HolderID = req.HolderID
	acc.Group = req.Group
	acc.CarrierType = req.CarrierType
	acc.AllowOverdraft = req.AllowOverdraft
	acc.Note = req.Note
	// 注意：这里不允许直接改 InitialBalance 或 Balance，必须通过“余额调整”业务
	return s.repo.UpdateAccount(acc)
}

// DeleteAccount 删除账户
func (s *FinanceService) DeleteAccount(familyID, id uint) error {
	_, err := s.repo.FindAccountByID(familyID, id)
	if err != nil {
		return errors.New("账户不存在")
	}
	// 检查是否有关联的流水或计划
	var txCount int64
	s.repo.GetDB().Model(&model.Transaction{}).Where("account_id = ?", id).Count(&txCount)
	if txCount > 0 {
		return errors.New("账户下存在流水记录，无法删除")
	}
	var planCount int64
	s.repo.GetDB().Model(&model.PlanAccountBalance{}).Where("account_id = ? AND amount > 0", id).Count(&planCount)
	if planCount > 0 {
		return errors.New("账户中存在储蓄计划资金分配，请先取出")
	}
	// 软删
	return s.repo.GetDB().Delete(&model.Account{}, id).Error
}

// ============ 交易（收入 / 支出） ============

func (s *FinanceService) CreateTransaction(familyID, userID uint, req dto.CreateTransactionReq) error {
	amountFen := yuanToFen(req.Amount)

	// 开启事务
	return s.repo.GetDB().Transaction(func(tx *gorm.DB) error {
		// 1. 查账户
		var acc model.Account
		if err := tx.Where("family_id = ?", familyID).First(&acc, req.AccountID).Error; err != nil {
			return errors.New("账户不存在")
		}
		if !acc.IsActive {
			return errors.New("账户已停用")
		}

		// 2. 扣减或增加余额
		if req.Type == "expense" {
			// 先创建空流水拿到 ID
			record := &model.Transaction{
				FamilyID: familyID, AccountID: req.AccountID, CategoryID: req.CategoryID,
				Type: req.Type, Amount: amountFen, Date: req.Date, Note: req.Note, CreatorID: userID,
			}
			if err := tx.Create(record).Error; err != nil {
				return err
			}

			// ⬇️ 调用自动释放与资金扣减
			return s.deductFunds(tx, familyID, req.AccountID, amountFen, record.ID)
		} else {
			// 收入逻辑保持不变（增加余额和未分配余额）
			acc.Balance += amountFen
			acc.UnallocatedBalance += amountFen
			tx.Save(&acc)
		}

		// 4. 创建流水
		record := &model.Transaction{
			FamilyID:   familyID,
			AccountID:  req.AccountID,
			CategoryID: req.CategoryID,
			Type:       req.Type,
			Amount:     amountFen,
			Date:       req.Date,
			Note:       req.Note,
			CreatorID:  userID,
		}
		return tx.Create(record).Error
	})
}

func (s *FinanceService) ListTransactions(familyID uint) ([]model.Transaction, error) {
	var list []model.Transaction
	err := s.repo.GetDB().Where("family_id = ?", familyID).Order("date DESC, id DESC").Find(&list).Error
	return list, err
}

// deductFunds 从账户扣款，包含自动释放储蓄计划逻辑。
// 必须在事务中调用。
func (s *FinanceService) deductFunds(tx *gorm.DB, familyID, accountID uint, amount int64, transactionID uint) error {
	// 1. 获取账户
	var acc model.Account
	if err := tx.Where("family_id = ?", familyID).First(&acc, accountID).Error; err != nil {
		return errors.New("账户不存在")
	}

	// 2. 判断实际余额是否足够（包括透支）
	if acc.Balance < amount && !acc.AllowOverdraft {
		return errors.New("账户余额不足且不允许透支")
	}

	var sources []model.TransactionSource
	needAmount := amount

	// 3. 先扣减未分配余额
	fromUnallocated := int64(0)
	if acc.UnallocatedBalance > 0 {
		if acc.UnallocatedBalance >= needAmount {
			fromUnallocated = needAmount
			needAmount = 0
		} else {
			fromUnallocated = acc.UnallocatedBalance
			needAmount -= acc.UnallocatedBalance
		}
	}

	if fromUnallocated > 0 {
		sources = append(sources, model.TransactionSource{
			TransactionID: transactionID,
			AccountID:     accountID,
			PlanID:        0,
			Amount:        fromUnallocated,
		})
		acc.UnallocatedBalance -= fromUnallocated
	}

	// 4. 如果未分配余额不够，触发储蓄计划自动释放
	if needAmount > 0 {
		// 查找该账户下关联的、未关闭的计划，按优先级排序
		var planBals []model.PlanAccountBalance
		err := tx.Table("plan_account_balances").
			Joins("JOIN savings_plans ON savings_plans.id = plan_account_balances.plan_id").
			Where("plan_account_balances.account_id = ? AND plan_account_balances.amount > 0 AND savings_plans.status != 'closed'", accountID).
			Order("savings_plans.priority ASC").
			Select("plan_account_balances.*").
			Find(&planBals).Error

		if err != nil {
			return err
		}

		// 依次从计划里抠钱
		for _, pb := range planBals {
			if needAmount <= 0 {
				break
			}

			releaseAmt := int64(0)
			if pb.Amount >= needAmount {
				releaseAmt = needAmount
				needAmount = 0
			} else {
				releaseAmt = pb.Amount
				needAmount -= pb.Amount
			}

			// 扣减计划分配余额
			tx.Model(&model.PlanAccountBalance{}).Where("id = ?", pb.ID).
				Update("amount", gorm.Expr("amount - ?", releaseAmt))

			// 记录资金来源明细
			sources = append(sources, model.TransactionSource{
				TransactionID: transactionID,
				AccountID:     accountID,
				PlanID:        pb.PlanID,
				Amount:        releaseAmt,
			})

			// 生成计划资金释放流水
			tx.Create(&model.PlanTransaction{
				FamilyID: familyID, PlanID: pb.PlanID, AccountID: accountID,
				Type: "release", Amount: releaseAmt, Note: "普通支出自动释放",
			})
		}
	}

	// 5. 如果扣了所有计划还不够，说明必须透支
	if needAmount > 0 {
		if !acc.AllowOverdraft {
			return errors.New("资金不足，且所有计划资金已耗尽，账户不允许透支")
		}
		// 透支的部分，依然算作未分配资金（负数）
		sources = append(sources, model.TransactionSource{
			TransactionID: transactionID, AccountID: accountID, PlanID: 0, Amount: needAmount,
		})
		acc.UnallocatedBalance -= needAmount
	}

	// 6. 保存账户扣款
	acc.Balance -= amount
	if err := tx.Save(&acc).Error; err != nil {
		return err
	}

	// 7. 批量保存资金来源明细
	if len(sources) > 0 {
		return tx.Create(&sources).Error
	}
	return nil
}

// ============ 转账 ============

func (s *FinanceService) CreateTransfer(familyID, userID uint, req dto.CreateTransferReq) error {
	if req.FromAccountID == req.ToAccountID {
		return errors.New("转出和转入账户不能相同")
	}
	amountFen := yuanToFen(req.Amount)

	return s.repo.GetDB().Transaction(func(tx *gorm.DB) error {
		var fromAcc, toAcc model.Account

		// 查转出
		if err := tx.Where("family_id = ?", familyID).First(&fromAcc, req.FromAccountID).Error; err != nil {
			return errors.New("转出账户不存在")
		}
		// 查转入
		if err := tx.Where("family_id = ?", familyID).First(&toAcc, req.ToAccountID).Error; err != nil {
			return errors.New("转入账户不存在")
		}

		if !fromAcc.IsActive || !toAcc.IsActive {
			return errors.New("账户已停用")
		}

		// 转账严禁透支
		if fromAcc.Balance < amountFen {
			return errors.New("转出账户余额不足，转账不允许透支")
		}

		// 扣转出
		fromAcc.Balance -= amountFen
		if err := tx.Save(&fromAcc).Error; err != nil {
			return err
		}

		// 加转入
		toAcc.Balance += amountFen
		if err := tx.Save(&toAcc).Error; err != nil {
			return err
		}

		// 创建转账记录
		tf := &model.Transfer{
			FamilyID:      familyID,
			FromAccountID: req.FromAccountID,
			ToAccountID:   req.ToAccountID,
			Amount:        amountFen,
			Date:          req.Date,
			Note:          req.Note,
			CreatorID:     userID,
		}
		return tx.Create(tf).Error
	})
}

// CreatePlan 创建储蓄计划
func (s *FinanceService) CreatePlan(familyID uint, req dto.CreatePlanReq) error {
	targetFen := yuanToFen(req.TargetAmount)
	plan := &model.SavingsPlan{
		FamilyID:     familyID,
		Name:         req.Name,
		TargetAmount: targetFen,
		Priority:     req.Priority,
		Status:       "active",
	}
	return s.repo.GetDB().Create(plan).Error
}

// ListPlans 查询计划列表
func (s *FinanceService) ListPlans(familyID uint) ([]model.SavingsPlan, error) {
	var plans []model.SavingsPlan
	err := s.repo.GetDB().Where("family_id = ?", familyID).Order("priority ASC").Find(&plans).Error
	return plans, err
}

// DepositToPlan 存入计划（从未分配余额转移）
func (s *FinanceService) DepositToPlan(familyID uint, req dto.DepositPlanReq) error {
	amountFen := yuanToFen(req.Amount)

	return s.repo.GetDB().Transaction(func(tx *gorm.DB) error {
		var acc model.Account
		if err := tx.Where("family_id = ?", familyID).First(&acc, req.AccountID).Error; err != nil {
			return errors.New("账户不存在")
		}

		// 检查未分配余额
		if acc.UnallocatedBalance < amountFen {
			return errors.New("账户未分配余额不足，请先确认资金池")
		}

		// 1. 扣减账户未分配余额
		acc.UnallocatedBalance -= amountFen
		if err := tx.Save(&acc).Error; err != nil {
			return err
		}

		// 2. 增加计划的账户分配余额
		var pab model.PlanAccountBalance
		err := tx.Where("plan_id = ? AND account_id = ?", req.PlanID, req.AccountID).First(&pab).Error
		switch err {
		case gorm.ErrRecordNotFound:
			pab = model.PlanAccountBalance{
				FamilyID: familyID, PlanID: req.PlanID, AccountID: req.AccountID, Amount: amountFen,
			}
			if err := tx.Create(&pab).Error; err != nil {
				return err
			}
		case nil:
			pab.Amount += amountFen
			if err := tx.Save(&pab).Error; err != nil {
				return err
			}
		default:
			return err
		}

		// 3. 记录存取流水
		pt := &model.PlanTransaction{
			FamilyID: familyID, PlanID: req.PlanID, AccountID: req.AccountID,
			Type: "deposit", Amount: amountFen, Note: req.Note,
		}
		return tx.Create(pt).Error
	})
}

func (s *FinanceService) CreateCategory(familyID uint, req dto.CreateCategoryReq) (*model.TransactionCategory, error) {
	cat := &model.TransactionCategory{
		FamilyID:     familyID,
		Name:         req.Name,
		Type:         req.Type,
		ExpenseGroup: req.ExpenseGroup,
		ParentID:     req.ParentID,
	}
	if err := s.repo.CreateCategory(cat); err != nil {
		return nil, err
	}
	return cat, nil
}

func (s *FinanceService) ListCategories(familyID uint) ([]model.TransactionCategory, error) {
	return s.repo.ListCategories(familyID)
}

func (s *FinanceService) DeleteCategory(familyID, id uint) error {
	// 检查是否有交易占用
	var txCount int64
	s.repo.GetDB().Model(&model.Transaction{}).Where("category_id = ?", id).Count(&txCount)
	if txCount > 0 {
		return errors.New("该分类下已有收支记录，无法删除")
	}
	return s.repo.GetDB().Where("family_id = ?", familyID).Delete(&model.TransactionCategory{}, id).Error
}
