package service

import (
	"errors"
	"sync"

	"family-planner/backend/internal/model"
	"family-planner/backend/internal/modules/finance/dto"
	"family-planner/backend/internal/shared/contract"
)

type FinanceService struct {
	repo contract.FinanceRepository
}

func NewFinanceService(repo contract.FinanceRepository) *FinanceService {
	return &FinanceService{repo: repo}
}

// ============ 账户 ============

func (s *FinanceService) CreateAccount(familyID uint, req dto.CreateAccountReq) (*model.Account, error) {
	acc := &model.Account{
		FamilyID:           familyID,
		Name:               req.Name,
		HolderID:           req.HolderID,
		Group:              req.Group,
		CarrierType:        req.CarrierType,
		InitialBalance:     req.InitialBalance,
		Balance:            req.InitialBalance,
		UnallocatedBalance: req.InitialBalance,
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

func (s *FinanceService) UpdateAccount(familyID, id uint, req dto.UpdateAccountReq) error {
	acc, err := s.repo.FindAccountByID(familyID, id)
	if err != nil {
		return errors.New("账户不存在")
	}

	if req.InitialBalance != nil {
		newInitFen := *req.InitialBalance
		if newInitFen != acc.InitialBalance {
			txCount, _ := s.repo.CountAccountTransactions(id)
			if txCount > 0 {
				return errors.New("账户已有历史流水，无法直接修改初始余额")
			}
			diff := newInitFen - acc.InitialBalance
			acc.InitialBalance += diff
			acc.Balance += diff
			acc.UnallocatedBalance += diff
		}
	}

	acc.Name = req.Name
	acc.HolderID = req.HolderID
	acc.Group = req.Group
	acc.CarrierType = req.CarrierType
	acc.AllowOverdraft = req.AllowOverdraft
	acc.Note = req.Note
	return s.repo.UpdateAccount(acc)
}

func (s *FinanceService) DeleteAccount(familyID, id uint) error {
	txCount, _ := s.repo.CountAccountTransactions(id)
	if txCount > 0 {
		return errors.New("该账户已有流水记录，无法删除")
	}
	planCount, _ := s.repo.CountAccountPlanBalances(id)
	if planCount > 0 {
		return errors.New("该账户还有计划资金，无法删除")
	}
	return s.repo.DeleteAccount(familyID, id)
}

// ============ 分类 ============

func (s *FinanceService) ListCategories(familyID uint) ([]model.TransactionCategory, error) {
	return s.repo.ListCategories(familyID)
}

// ============ 默认分类 seed ============

// seedMu 防止并发首次访问时重复插入
var seedMu sync.Mutex

var defaultIncomeCategories = []model.TransactionCategory{
	{Name: "工资", Type: "income", Icon: "💰", SortOrder: 1},
	{Name: "公积金提取", Type: "income", Icon: "🏦", SortOrder: 2},
	{Name: "红包", Type: "income", Icon: "🧧", SortOrder: 3},
	{Name: "奖金", Type: "income", Icon: "🎁", SortOrder: 4},
	{Name: "理财收益", Type: "income", Icon: "📈", SortOrder: 5},
	{Name: "其他收入", Type: "income", Icon: "💵", SortOrder: 6},
}

var defaultFixedExpenseCategories = []model.TransactionCategory{
	{Name: "房贷", Type: "expense", Icon: "🏠", ExpenseGroup: "fixed", SortOrder: 1},
	{Name: "水费", Type: "expense", Icon: "💧", ExpenseGroup: "fixed", SortOrder: 2},
	{Name: "电费", Type: "expense", Icon: "⚡", ExpenseGroup: "fixed", SortOrder: 3},
	{Name: "燃气费", Type: "expense", Icon: "🔥", ExpenseGroup: "fixed", SortOrder: 4},
	{Name: "物业费", Type: "expense", Icon: "🏢", ExpenseGroup: "fixed", SortOrder: 5},
	{Name: "生活费", Type: "expense", Icon: "🌶️", ExpenseGroup: "fixed", SortOrder: 6},
	{Name: "小区停车费", Type: "expense", Icon: "🅿️", ExpenseGroup: "fixed", SortOrder: 7},
}

var defaultDynamicExpenseCategories = []model.TransactionCategory{
	{Name: "零食", Type: "expense", Icon: "🍿", ExpenseGroup: "dynamic", SortOrder: 1},
	{Name: "饮料", Type: "expense", Icon: "🧋", ExpenseGroup: "dynamic", SortOrder: 2},
	{Name: "出行", Type: "expense", Icon: "🚗", ExpenseGroup: "dynamic", SortOrder: 3},
	{Name: "通勤", Type: "expense", Icon: "🚌", ExpenseGroup: "dynamic", SortOrder: 4},
	{Name: "餐饮", Type: "expense", Icon: "🍜", ExpenseGroup: "dynamic", SortOrder: 5},
	{Name: "购物", Type: "expense", Icon: "🛍️", ExpenseGroup: "dynamic", SortOrder: 6},
	{Name: "娱乐", Type: "expense", Icon: "🎮", ExpenseGroup: "dynamic", SortOrder: 7},
	{Name: "医疗", Type: "expense", Icon: "💊", ExpenseGroup: "dynamic", SortOrder: 8},
	{Name: "教育", Type: "expense", Icon: "📚", ExpenseGroup: "dynamic", SortOrder: 9},
	{Name: "其他支出", Type: "expense", Icon: "📦", ExpenseGroup: "dynamic", SortOrder: 10},
}

// SeedDefaultCategories 给家庭创建默认分类。
// 幂等：已有任何分类则跳过（用户删光了也不会自动补回）。
// 返回 seeded=true 表示实际插入过，调用方可以重新查询。
func (s *FinanceService) SeedDefaultCategories(familyID uint) (bool, error) {
	if familyID == 0 {
		return false, nil
	}

	seedMu.Lock()
	defer seedMu.Unlock()

	count, err := s.repo.CountCategories(familyID)
	if err != nil {
		return false, err
	}
	if count > 0 {
		return false, nil
	}

	cats := make([]model.TransactionCategory, 0, 17)
	for _, c := range defaultIncomeCategories {
		c.FamilyID = familyID
		cats = append(cats, c)
	}
	for _, c := range defaultFixedExpenseCategories {
		c.FamilyID = familyID
		cats = append(cats, c)
	}
	for _, c := range defaultDynamicExpenseCategories {
		c.FamilyID = familyID
		cats = append(cats, c)
	}

	if err := s.repo.CreateCategoriesBatch(cats); err != nil {
		return false, err
	}
	return true, nil
}

func (s *FinanceService) CreateCategory(familyID uint, req dto.CreateCategoryReq) (*model.TransactionCategory, error) {
	cat := &model.TransactionCategory{
		FamilyID:     familyID,
		Name:         req.Name,
		Icon:         req.Icon,
		Type:         req.Type,
		ExpenseGroup: req.ExpenseGroup,
		ParentID:     req.ParentID,
	}
	if err := s.repo.CreateCategory(cat); err != nil {
		return nil, err
	}
	return cat, nil
}

func (s *FinanceService) UpdateCategory(familyID, id uint, req dto.UpdateCategoryReq) error {
	cat, err := s.repo.FindCategoryByID(familyID, id)
	if err != nil {
		return errors.New("分类不存在")
	}
	cat.Name = req.Name
	cat.ExpenseGroup = req.ExpenseGroup
	cat.Icon = req.Icon
	return s.repo.UpdateCategory(cat)
}

func (s *FinanceService) DeleteCategory(familyID, id uint) error {
	txCount, _ := s.repo.CountCategoryTransactions(id)
	if txCount > 0 {
		return errors.New("该分类下已有流水记录，无法删除")
	}
	return s.repo.DeleteCategory(familyID, id)
}

// ============ 交易 (支出 / 收入) ============

func (s *FinanceService) CreateTransaction(familyID, userID uint, req dto.CreateTransactionReq) error {

	return s.repo.Transaction(func(txRepo contract.FinanceRepository) error {
		acc, err := txRepo.FindAccountByID(familyID, req.AccountID)
		if err != nil {
			return errors.New("账户不存在")
		}
		if !acc.IsActive {
			return errors.New("账户已停用")
		}

		record := &model.Transaction{
			FamilyID:   familyID,
			AccountID:  req.AccountID,
			CategoryID: req.CategoryID,
			Type:       req.Type,
			Amount:     req.Amount,
			Date:       req.Date,
			Note:       req.Note,
			CreatorID:  userID,
		}
		if err := txRepo.CreateTransaction(record); err != nil {
			return err
		}

		if req.Type == "income" {
			acc.Balance += req.Amount
			acc.UnallocatedBalance += req.Amount
			return txRepo.UpdateAccount(acc)
		}

		// 如果是支出，触发资金扣减 (包含自动释放计划逻辑)
		return s.deductFunds(txRepo, acc, req.Amount, record.ID)
	})
}

// deductFunds 从账户扣款，包含自动释放储蓄计划逻辑
func (s *FinanceService) deductFunds(txRepo contract.FinanceRepository, acc *model.Account, amount int64, _ uint) error {
	if acc.Balance < amount && !acc.AllowOverdraft {
		return errors.New("账户余额不足且不允许透支")
	}

	needAmount := amount

	// 1. 先扣未分配余额
	if acc.UnallocatedBalance > 0 {
		if acc.UnallocatedBalance >= needAmount {
			acc.UnallocatedBalance -= needAmount
			needAmount = 0
		} else {
			needAmount -= acc.UnallocatedBalance
			acc.UnallocatedBalance = 0
		}
	}

	// 2. 未分配不够，触发计划释放
	if needAmount > 0 {
		planBals, err := txRepo.GetActivePlanBalancesForAccount(acc.ID)
		if err != nil {
			return err
		}

		for _, pb := range planBals {
			if needAmount <= 0 {
				break
			}
			releaseAmt := pb.Amount
			if releaseAmt > needAmount {
				releaseAmt = needAmount
			}

			// 扣减计划分配余额
			pb.Amount -= releaseAmt
			if err := txRepo.SavePlanAccountBalance(&pb); err != nil {
				return err
			}

			// 记录释放流水
			pt := &model.PlanTransaction{
				FamilyID: acc.FamilyID, PlanID: pb.PlanID, AccountID: acc.ID,
				Type: "release", Amount: releaseAmt, Reason: "普通支出触发自动释放",
			}
			if err := txRepo.CreatePlanTransaction(pt); err != nil {
				return err
			}

			needAmount -= releaseAmt
		}
	}

	// 3. 计划释放后依然不够，尝试透支
	if needAmount > 0 {
		if !acc.AllowOverdraft {
			return errors.New("资金不足，且所有计划资金已耗尽，账户不允许透支")
		}
		acc.UnallocatedBalance -= needAmount // 透支部分算作负数未分配
	}

	// 4. 统一扣减真实余额并保存账户
	acc.Balance -= amount
	return txRepo.UpdateAccount(acc)
}

func (s *FinanceService) UpdateTransaction(familyID, userID, id uint, req dto.UpdateTransactionReq) error {
	return s.repo.Transaction(func(txRepo contract.FinanceRepository) error {
		// 1. 查现有交易
		record, err := txRepo.FindTransactionByID(familyID, id)
		if err != nil {
			return errors.New("交易不存在")
		}
		if record.IsReversed {
			return errors.New("该交易已作废，无法修改")
		}

		// 2. 查账户
		acc, err := txRepo.FindAccountByID(familyID, record.AccountID)
		if err != nil {
			return errors.New("账户不存在")
		}

		// 3. 计算金额差异
		diff := req.Amount - record.Amount

		if diff != 0 {
			if record.Type == "income" {
				// 收入改金额：直接调整余额
				acc.Balance += diff
				acc.UnallocatedBalance += diff
				if err := txRepo.UpdateAccount(acc); err != nil {
					return err
				}
			} else {
				// 支出改金额：复杂——需要回退旧金额、扣新金额
				// 简化处理：先把旧金额加回去，再扣新金额
				if err := s.restoreFunds(txRepo, acc, record.Amount); err != nil {
					return err
				}
				if err := s.deductFunds(txRepo, acc, req.Amount, record.ID); err != nil {
					return err
				}
			}
		}

		// 4. 更新交易字段
		record.CategoryID = req.CategoryID
		record.Amount = req.Amount
		record.Date = req.Date
		record.Note = req.Note
		record.UpdaterID = userID
		return txRepo.UpdateTransaction(record)
	})
}

// restoreFunds 回退资金（删除交易时也用这个逻辑）
func (s *FinanceService) restoreFunds(txRepo contract.FinanceRepository, acc *model.Account, amount int64) error {
	acc.Balance += amount
	acc.UnallocatedBalance += amount
	return txRepo.UpdateAccount(acc)
}

// ============ 转账 ============

func (s *FinanceService) CreateTransfer(familyID, userID uint, req dto.CreateTransferReq) error {
	if req.FromAccountID == req.ToAccountID {
		return errors.New("转出和转入账户不能相同")
	}

	return s.repo.Transaction(func(txRepo contract.FinanceRepository) error {
		fromAcc, err := txRepo.FindAccountByID(familyID, req.FromAccountID)
		if err != nil {
			return errors.New("转出账户不存在")
		}
		toAcc, err := txRepo.FindAccountByID(familyID, req.ToAccountID)
		if err != nil {
			return errors.New("转入账户不存在")
		}

		if !fromAcc.IsActive || !toAcc.IsActive {
			return errors.New("账户已停用")
		}

		// 转账严禁透支
		if fromAcc.Balance < req.Amount {
			return errors.New("转出账户余额不足，转账不允许透支")
		}

		// 复用扣款逻辑
		if err := s.deductFunds(txRepo, fromAcc, req.Amount, 0); err != nil {
			return err
		}

		// 转入增加未分配余额
		toAcc.Balance += req.Amount
		toAcc.UnallocatedBalance += req.Amount
		if err := txRepo.UpdateAccount(toAcc); err != nil {
			return err
		}

		tf := &model.Transfer{
			FamilyID:      familyID,
			FromAccountID: req.FromAccountID,
			ToAccountID:   req.ToAccountID,
			Amount:        req.Amount,
			Date:          req.Date,
			Note:          req.Note,
			CreatorID:     userID,
		}
		return txRepo.CreateTransfer(tf)
	})
}

// ============ 流水 ============

func (s *FinanceService) ListTransactions(familyID, accountID uint) ([]model.Transaction, error) {
	return s.repo.ListTransactions(familyID, accountID)
}

func (s *FinanceService) DeleteTransaction(familyID, id uint) error {
	return s.repo.Transaction(func(txRepo contract.FinanceRepository) error {
		record, err := txRepo.FindTransactionByID(familyID, id)
		if err != nil {
			return errors.New("流水不存在")
		}
		if record.IsReversed {
			return errors.New("该流水已作废")
		}

		acc, err := txRepo.FindAccountByID(familyID, record.AccountID)
		if err != nil {
			return err
		}

		// 资金回退
		switch record.Type {
		case "income":
			acc.Balance -= record.Amount
			acc.UnallocatedBalance -= record.Amount
		case "expense":
			acc.Balance += record.Amount
			acc.UnallocatedBalance += record.Amount // 简化：默认退回未分配
		}

		record.IsReversed = true
		if err := txRepo.UpdateTransaction(record); err != nil {
			return err
		}
		return txRepo.UpdateAccount(acc)
	})
}

// ============ 储蓄计划 ============

func (s *FinanceService) CreatePlan(familyID uint, req dto.CreatePlanReq) error {
	plan := &model.SavingsPlan{
		FamilyID:     familyID,
		Name:         req.Name,
		TargetAmount: req.TargetAmount,
		Priority:     req.Priority,
		Status:       "active",
	}
	return s.repo.CreatePlan(plan)
}

func (s *FinanceService) ListPlans(familyID uint) ([]dto.PlanResp, error) {
	// 1. 获取基础计划
	plans, err := s.repo.ListPlans(familyID)
	if err != nil {
		return nil, err
	}

	var result []dto.PlanResp
	for _, p := range plans {
		// 2. 计算当前计划的总额度
		totalFen, _ := s.repo.GetPlanTotalBalance(p.ID)

		// 3. 组装响应数据
		resp := dto.PlanResp{
			ID:             p.ID,
			Name:           p.Name,
			TargetAmount:   p.TargetAmount,
			Priority:       p.Priority,
			Status:         p.Status,
			CurrentBalance: totalFen,
			Progress:       0,
		}

		// 4. 计算进度（如果有目标金额）
		if p.TargetAmount > 0 {
			progress := (float64(totalFen) / float64(p.TargetAmount)) * 100
			// 进度最高显示 100%
			if progress > 100 {
				resp.Progress = 100
			} else {
				resp.Progress = progress
			}
		}

		result = append(result, resp)
	}

	return result, nil
}

func (s *FinanceService) UpdatePlan(familyID, id uint, req dto.UpdatePlanReq) error {
	plan, err := s.repo.FindPlanByID(familyID, id)
	if err != nil {
		return errors.New("计划不存在")
	}
	plan.Name = req.Name
	plan.TargetAmount = req.TargetAmount
	plan.Priority = req.Priority
	return s.repo.UpdatePlan(plan)
}

func (s *FinanceService) DepositToPlan(familyID uint, req dto.DepositPlanReq) error {

	return s.repo.Transaction(func(txRepo contract.FinanceRepository) error {
		acc, err := txRepo.FindAccountByID(familyID, req.AccountID)
		if err != nil {
			return errors.New("账户不存在")
		}
		if acc.UnallocatedBalance < req.Amount {
			return errors.New("未分配余额不足")
		}

		acc.UnallocatedBalance -= req.Amount
		if err := txRepo.UpdateAccount(acc); err != nil {
			return err
		}

		pab, err := txRepo.GetPlanAccountBalance(req.PlanID, req.AccountID)
		if err != nil {
			// 创建新分配
			pab = &model.PlanAccountBalance{
				FamilyID: familyID, PlanID: req.PlanID, AccountID: req.AccountID, Amount: req.Amount,
			}
		} else {
			pab.Amount += req.Amount
		}

		if err := txRepo.SavePlanAccountBalance(pab); err != nil {
			return err
		}

		pt := &model.PlanTransaction{
			FamilyID: familyID, PlanID: req.PlanID, AccountID: req.AccountID,
			Type: "deposit", Amount: req.Amount, Reason: req.Reason,
		}
		return txRepo.CreatePlanTransaction(pt)
	})
}

func (s *FinanceService) WithdrawFromPlan(familyID uint, req dto.WithdrawPlanReq) error {
	return s.repo.Transaction(func(txRepo contract.FinanceRepository) error {
		pab, err := txRepo.GetPlanAccountBalance(req.PlanID, req.AccountID)
		if err != nil || pab.Amount < req.Amount {
			return errors.New("计划在此账户分配余额不足")
		}

		acc, err := txRepo.FindAccountByID(familyID, req.AccountID)
		if err != nil {
			return err
		}

		pab.Amount -= req.Amount
		if err := txRepo.SavePlanAccountBalance(pab); err != nil {
			return err
		}

		acc.UnallocatedBalance += req.Amount
		if err := txRepo.UpdateAccount(acc); err != nil {
			return err
		}

		pt := &model.PlanTransaction{
			FamilyID: familyID, PlanID: req.PlanID, AccountID: req.AccountID,
			Type: "withdraw", Amount: req.Amount, Reason: req.Reason,
		}
		return txRepo.CreatePlanTransaction(pt)
	})
}
