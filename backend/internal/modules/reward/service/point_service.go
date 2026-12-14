package service

import (
	"errors"

	"family-planner/backend/internal/model"
	"family-planner/backend/internal/shared/contract"
)

type PointService struct {
	pointRepo    contract.PointRepository
	settingsRepo contract.FamilySettingsRepository
}

func NewPointService(p contract.PointRepository, s contract.FamilySettingsRepository) *PointService {
	return &PointService{pointRepo: p, settingsRepo: s}
}

// GetDefaultPoints 获取家庭默认分值
func (s *PointService) GetDefaultPoints(familyID uint) int {
	settings, err := s.settingsRepo.Ensure(familyID)
	if err != nil {
		return 1
	}
	return settings.DefaultPointsPerTodo
}

// UpdateDefaultPoints 更新默认分值
func (s *PointService) UpdateDefaultPoints(familyID uint, points int) error {
	settings, err := s.settingsRepo.Ensure(familyID)
	if err != nil {
		return err
	}
	if points < 0 {
		points = 0
	}
	settings.DefaultPointsPerTodo = points
	return s.settingsRepo.Update(settings)
}

// AwardPoints 给待办发放积分（幂等）
func (s *PointService) AwardPoints(familyID uint, todo *model.Todo) error {
	// 已发过则跳过
	if todo.PointsAwarded {
		return nil
	}
	has, err := s.pointRepo.HasLogForTodo(todo.ID)
	if err != nil {
		return err
	}
	if has {
		return nil
	}
	points := todo.PointsPerCompletion
	if points <= 0 {
		return nil
	}
	log := &model.RewardPointLog{
		FamilyID:    familyID,
		ChildUserID: todo.AssigneeID,
		TodoID:      todo.ID,
		TemplateID:  todo.TemplateID,
		Points:      points,
		Title:       todo.Title,
	}
	return s.pointRepo.CreateLog(log)
}

// RevokePoints 撤销某待办的积分
func (s *PointService) RevokePoints(familyID uint, todo *model.Todo) error {
	return s.pointRepo.DeleteLogsForTodo(todo.ID)
}

// GetBalance 获取孩子的总积分
func (s *PointService) GetBalance(familyID, childUserID uint) (int, error) {
	return s.pointRepo.GetBalance(familyID, childUserID)
}

// GetLogs 获取积分流水
func (s *PointService) GetLogs(familyID, childUserID uint, limit int) ([]model.RewardPointLog, error) {
	return s.pointRepo.ListLogs(familyID, childUserID, limit)
}

// DeductPoints 扣积分（宠物兑换/喂食用）
func (s *PointService) DeductPoints(familyID, userID uint, amount int, reason string) error {
	if amount <= 0 {
		return nil
	}
	balance, err := s.GetBalance(familyID, userID)
	if err != nil {
		return err
	}
	if balance < amount {
		return errors.New("积分不足")
	}
	return s.pointRepo.CreateLog(&model.RewardPointLog{
		FamilyID:    familyID,
		ChildUserID: userID,
		Points:      -amount,
		Title:       reason,
	})
}

// AddPoints 加积分（宠物升级奖励用）TODO: 该功能是否必要，因为积分是基于TODO完成的，宠物部分应该是不参与积分增加的。
func (s *PointService) AddPoints(familyID, userID uint, amount int, reason string) error {
	if amount <= 0 {
		return nil
	}
	return s.pointRepo.CreateLog(&model.RewardPointLog{
		FamilyID:    familyID,
		ChildUserID: userID,
		Points:      amount,
		Title:       reason,
	})
}
