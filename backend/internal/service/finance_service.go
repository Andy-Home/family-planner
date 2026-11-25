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
		FamilyID:       familyID,
		Name:           req.Name,
		HolderID:       req.HolderID,
		Group:          req.Group,
		CarrierType:    req.CarrierType,
		InitialBalance: initFen,
		Balance:        initFen, // 初始余额直接等于当前余额
		AllowOverdraft: req.AllowOverdraft,
		IsActive:       true,
		Note:           req.Note,
	}
	if err := s.repo.CreateAccount(acc); err != nil {
		return nil, err
	}
	return acc, nil
}

func (s *FinanceService) ListAccounts(familyID uint) ([]model.Account, error) {
	return s.repo.ListAccounts(familyID)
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
		var newBalance int64
		switch req.Type {
		case "income":
			newBalance = acc.Balance + amountFen
		case "expense":
			newBalance = acc.Balance - amountFen
			// 透支校验
			if newBalance < 0 && !acc.AllowOverdraft {
				return errors.New("账户余额不足且不允许透支")
			}
		default:
			return errors.New("无效的交易类型")
		}

		// 3. 更新账户余额
		acc.Balance = newBalance
		if err := tx.Save(&acc).Error; err != nil {
			return err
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
