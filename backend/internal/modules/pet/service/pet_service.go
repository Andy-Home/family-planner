package service

import (
	"errors"
	"fmt"
	"time"

	"family-planner/backend/internal/model"
	"family-planner/backend/internal/modules/pet/dto"
	"family-planner/backend/internal/modules/pet/repository"
)

type PointManager interface {
	GetBalance(familyID, userID uint) (int, error)
	DeductPoints(familyID, userID uint, amount int, reason string) error
	AddPoints(familyID, userID uint, amount int, reason string) error
}

type PetService struct {
	repo     *repository.PetRepo
	pointMgr PointManager // ⭐ 复用积分系统
}

func NewPetService(repo *repository.PetRepo, pointMgr PointManager) *PetService {
	return &PetService{repo: repo, pointMgr: pointMgr}
}

// ============ 常量 ============

const (
	FeedCost       = 5  // 喂食扣 5 积分
	FeedHungerGain = 20 // 喂食 +20 饥饿
	PlayMoodGain   = 15 // 玩耍 +15 心情
	PlayExpGain    = 5  // 玩耍 +5 经验
	PlayCooldown   = 1 * time.Hour
)

// ============ 品种 ============

func (s *PetService) ListSpecies() ([]model.PetSpecies, error) {
	return s.repo.ListActiveSpecies()
}

// ============ 宠物 ============

func (s *PetService) GetMyPet(familyID, userID uint) (*dto.PetResp, error) {
	pet, err := s.repo.FindPetByOwner(familyID, userID)
	if err != nil {
		return nil, err
	}
	if pet == nil {
		return nil, nil
	}
	return s.toPetResp(pet), nil
}

func (s *PetService) Adopt(familyID, userID uint, req dto.AdoptPetReq) (*dto.PetResp, error) {
	// 1. 检查是否已有宠物
	existing, _ := s.repo.FindPetByOwner(familyID, userID)
	if existing != nil {
		return nil, errors.New("你已经有宠物了")
	}

	// 2. 检查品种
	species, err := s.repo.FindSpeciesByID(req.SpeciesID)
	if err != nil || species == nil {
		return nil, errors.New("品种不存在")
	}
	if !species.Active {
		return nil, errors.New("该品种已下架")
	}

	// 3. 检查积分
	if species.UnlockCost > 0 {
		balance, err := s.pointMgr.GetBalance(familyID, userID)
		if err != nil {
			return nil, err
		}
		if balance < species.UnlockCost {
			return nil, fmt.Errorf("积分不足，需要 %d 积分", species.UnlockCost)
		}
	}

	// 4. 事务：扣积分 + 创建宠物 + 写日志
	var pet *model.Pet
	err = s.repo.Transaction(func(txRepo *repository.PetRepo) error {
		// 扣积分
		if species.UnlockCost > 0 {
			if err := s.pointMgr.DeductPoints(familyID, userID, species.UnlockCost, "领养宠物"); err != nil {
				return err
			}
		}

		// 创建宠物
		now := time.Now()
		pet = &model.Pet{
			FamilyID:     familyID,
			OwnerUserID:  userID,
			SpeciesID:    species.ID,
			Name:         req.Name,
			Level:        1,
			Exp:          0,
			Hunger:       100,
			Mood:         100,
			LastFedAt:    &now,
			LastPlayedAt: &now,
		}
		if err := txRepo.CreatePet(pet); err != nil {
			return err
		}

		// 写日志
		return txRepo.CreateActionLog(&model.PetActionLog{
			FamilyID:   familyID,
			PetID:      pet.ID,
			UserID:     userID,
			ActionType: "adopt",
			CostPoints: species.UnlockCost,
			Note:       fmt.Sprintf("领养了 %s", species.Name),
		})
	})
	if err != nil {
		return nil, err
	}

	// 重新查询完整数据
	pet, _ = s.repo.FindPetByOwner(familyID, userID)
	return s.toPetResp(pet), nil
}

func (s *PetService) Rename(familyID, userID, petID uint, req dto.RenamePetReq) error {
	pet, err := s.checkPetOwnership(familyID, userID, petID)
	if err != nil {
		return err
	}
	pet.Name = req.Name
	return s.repo.UpdatePet(pet)
}

func (s *PetService) Feed(familyID, userID, petID uint) error {
	pet, err := s.checkPetOwnership(familyID, userID, petID)
	if err != nil {
		return err
	}

	if pet.Hunger >= 100 {
		return errors.New("宠物不饿")
	}

	// 检查积分
	balance, err := s.pointMgr.GetBalance(familyID, userID)
	if err != nil {
		return err
	}
	if balance < FeedCost {
		return errors.New("积分不足")
	}

	return s.repo.Transaction(func(txRepo *repository.PetRepo) error {
		// 扣积分
		if err := s.pointMgr.DeductPoints(familyID, userID, FeedCost, "喂食宠物"); err != nil {
			return err
		}

		// 更新宠物
		pet.Hunger = min(100, pet.Hunger+FeedHungerGain)
		now := time.Now()
		pet.LastFedAt = &now
		if err := txRepo.UpdatePet(pet); err != nil {
			return err
		}

		return txRepo.CreateActionLog(&model.PetActionLog{
			FamilyID:   familyID,
			PetID:      petID,
			UserID:     userID,
			ActionType: "feed",
			CostPoints: FeedCost,
		})
	})
}

func (s *PetService) Play(familyID, userID, petID uint) error {
	pet, err := s.checkPetOwnership(familyID, userID, petID)
	if err != nil {
		return err
	}

	// CD 检查
	if pet.LastPlayedAt != nil {
		elapsed := time.Since(*pet.LastPlayedAt)
		if elapsed < PlayCooldown {
			remain := PlayCooldown - elapsed
			return fmt.Errorf("宠物还在休息，%d 分钟后再来", int(remain.Minutes()))
		}
	}

	now := time.Now()
	pet.Mood = min(100, pet.Mood+PlayMoodGain)
	pet.LastPlayedAt = &now

	// 加经验（可能触发升级）
	oldLevel := pet.Level
	pet.Exp += PlayExpGain
	newLevel := CalcLevel(pet.Exp)

	if newLevel > oldLevel {
		pet.Level = newLevel
		// 发升级奖励
		for lv := oldLevel + 1; lv <= newLevel; lv++ {
			reward, _ := s.repo.FindLevelReward(lv)
			if reward != nil && reward.RewardPoints > 0 {
				_ = s.pointMgr.AddPoints(familyID, userID, reward.RewardPoints,
					fmt.Sprintf("宠物升到 Lv.%d", lv))
			}
		}
	}

	if err := s.repo.UpdatePet(pet); err != nil {
		return err
	}

	return s.repo.CreateActionLog(&model.PetActionLog{
		FamilyID:   familyID,
		PetID:      petID,
		UserID:     userID,
		ActionType: "play",
	})
}

// 任务完成时给宠物加经验（供 TodoService 调用）
func (s *PetService) AwardExpForCompletion(familyID, userID uint, exp int) error {
	pet, _ := s.repo.FindPetByOwner(familyID, userID)
	if pet == nil {
		return nil // 没宠物，跳过
	}

	oldLevel := pet.Level
	pet.Exp += exp
	newLevel := CalcLevel(pet.Exp)

	if newLevel > oldLevel {
		pet.Level = newLevel
		for lv := oldLevel + 1; lv <= newLevel; lv++ {
			reward, _ := s.repo.FindLevelReward(lv)
			if reward != nil && reward.RewardPoints > 0 {
				_ = s.pointMgr.AddPoints(familyID, userID, reward.RewardPoints,
					fmt.Sprintf("宠物升到 Lv.%d", lv))
			}
		}
	}

	return s.repo.UpdatePet(pet)
}

func (s *PetService) GetLogs(familyID, userID, petID uint) ([]model.PetActionLog, error) {
	if _, err := s.checkPetOwnership(familyID, userID, petID); err != nil {
		return nil, err
	}
	return s.repo.ListActionLogs(petID, 30)
}

// ============ 装饰 ============

func (s *PetService) ListDecorations(familyID, userID uint) ([]dto.PetDecorationResp, error) {
	decorations, err := s.repo.ListActiveDecorations()
	if err != nil {
		return nil, err
	}

	// 用户的库存
	inventory, _ := s.repo.ListInventory(familyID, userID)
	ownedMap := make(map[uint]bool)
	for _, inv := range inventory {
		ownedMap[inv.DecorationID] = true
	}

	// 用户宠物的装备
	pet, _ := s.repo.FindPetByOwner(familyID, userID)
	equippedMap := make(map[uint]bool)
	if pet != nil {
		for _, eq := range pet.Equipment {
			equippedMap[eq.DecorationID] = true
		}
	}

	result := make([]dto.PetDecorationResp, 0, len(decorations))
	for _, d := range decorations {
		result = append(result, dto.PetDecorationResp{
			ID:          d.ID,
			Code:        d.Code,
			Name:        d.Name,
			Category:    d.Category,
			ImageURL:    d.ImageURL,
			UnlockCost:  d.UnlockCost,
			UnlockLevel: d.UnlockLevel,
			Owned:       ownedMap[d.ID],
			Equipped:    equippedMap[d.ID],
		})
	}
	return result, nil
}

func (s *PetService) BuyDecoration(familyID, userID, decorationID uint) error {
	decoration, err := s.repo.FindDecorationByID(decorationID)
	if err != nil || decoration == nil {
		return errors.New("装饰不存在")
	}
	if !decoration.Active {
		return errors.New("装饰已下架")
	}

	// 检查是否已拥有
	existing, _ := s.repo.FindInventoryByDecoration(familyID, userID, decorationID)
	if existing != nil {
		return errors.New("你已经拥有这个装饰了")
	}

	// 检查积分
	balance, err := s.pointMgr.GetBalance(familyID, userID)
	if err != nil {
		return err
	}
	if balance < decoration.UnlockCost {
		return fmt.Errorf("积分不足，需要 %d 积分", decoration.UnlockCost)
	}

	return s.repo.Transaction(func(txRepo *repository.PetRepo) error {
		// 扣积分
		if decoration.UnlockCost > 0 {
			if err := s.pointMgr.DeductPoints(familyID, userID, decoration.UnlockCost, "购买宠物装饰"); err != nil {
				return err
			}
		}

		// 加库存
		inv := &model.PetInventory{
			FamilyID:     familyID,
			OwnerUserID:  userID,
			DecorationID: decorationID,
		}
		if err := txRepo.CreateInventory(inv); err != nil {
			return err
		}

		// 写日志
		return txRepo.CreateActionLog(&model.PetActionLog{
			FamilyID:   familyID,
			UserID:     userID,
			ActionType: "buy_decoration",
			CostPoints: decoration.UnlockCost,
			Note:       fmt.Sprintf("购买装饰 %s", decoration.Name),
		})
	})
}

func (s *PetService) GetInventory(familyID, userID uint) ([]dto.PetInventoryResp, error) {
	inventory, err := s.repo.ListInventory(familyID, userID)
	if err != nil {
		return nil, err
	}

	result := make([]dto.PetInventoryResp, 0, len(inventory))
	for _, inv := range inventory {
		item := dto.PetInventoryResp{
			ID:           inv.ID,
			DecorationID: inv.DecorationID,
			AcquiredAt:   inv.CreatedAt,
		}
		if inv.Decoration != nil {
			item.Decoration = &dto.PetDecorationResp{
				ID:          inv.Decoration.ID,
				Code:        inv.Decoration.Code,
				Name:        inv.Decoration.Name,
				Category:    inv.Decoration.Category,
				ImageURL:    inv.Decoration.ImageURL,
				UnlockCost:  inv.Decoration.UnlockCost,
				UnlockLevel: inv.Decoration.UnlockLevel,
				Owned:       true,
			}
		}
		result = append(result, item)
	}
	return result, nil
}

// ============ 装备 ============

func (s *PetService) Equip(familyID, userID, petID uint, req dto.EquipReq) error {
	pet, err := s.checkPetOwnership(familyID, userID, petID)
	if err != nil {
		return err
	}

	// 检查库存
	inv, _ := s.repo.FindInventoryByDecoration(familyID, userID, req.DecorationID)
	if inv == nil {
		return errors.New("你没有这个装饰")
	}

	decoration, _ := s.repo.FindDecorationByID(req.DecorationID)
	if decoration == nil {
		return errors.New("装饰不存在")
	}

	// 检查等级
	if pet.Level < decoration.UnlockLevel {
		return fmt.Errorf("需要 Lv.%d 才能装备", decoration.UnlockLevel)
	}

	// 同槽位先卸下
	existing, _ := s.repo.FindEquipmentBySlot(petID, decoration.Category)
	if existing != nil {
		existing.DecorationID = req.DecorationID
		return s.repo.UpdateEquipment(existing)
	}

	// 新装备
	return s.repo.CreateEquipment(&model.PetEquipment{
		PetID:        petID,
		DecorationID: req.DecorationID,
		Slot:         decoration.Category,
	})
}

func (s *PetService) Unequip(familyID, userID, petID uint, req dto.UnequipReq) error {
	if _, err := s.checkPetOwnership(familyID, userID, petID); err != nil {
		return err
	}
	return s.repo.DeleteEquipmentBySlot(petID, req.Slot)
}

// ============ 辅助 ============

func (s *PetService) checkPetOwnership(familyID, userID, petID uint) (*model.Pet, error) {
	pet, err := s.repo.FindPetByID(petID)
	if err != nil || pet == nil {
		return nil, errors.New("宠物不存在")
	}
	if pet.FamilyID != familyID || pet.OwnerUserID != userID {
		return nil, errors.New("无权操作")
	}
	return pet, nil
}

func (s *PetService) toPetResp(pet *model.Pet) *dto.PetResp {
	if pet == nil {
		return nil
	}

	resp := &dto.PetResp{
		ID:           pet.ID,
		SpeciesID:    pet.SpeciesID,
		Name:         pet.Name,
		Level:        pet.Level,
		Exp:          pet.Exp,
		ExpToNext:    ExpToNextLevel(pet.Level),
		Hunger:       pet.Hunger,
		Mood:         pet.Mood,
		LastFedAt:    pet.LastFedAt,
		LastPlayedAt: pet.LastPlayedAt,
	}

	if pet.Species != nil {
		resp.Species = &dto.PetSpeciesResp{
			ID:              pet.Species.ID,
			Code:            pet.Species.Code,
			Name:            pet.Species.Name,
			Description:     pet.Species.Description,
			AnimationConfig: pet.Species.AnimationConfig,
			SlotPositions:   pet.Species.SlotPositions,
			ThumbnailURL:    pet.Species.ThumbnailURL,
			FallbackEmoji:   pet.Species.FallbackEmoji,
			UnlockCost:      pet.Species.UnlockCost,
		}
	}

	for _, eq := range pet.Equipment {
		item := dto.PetEquipmentResp{
			Slot:         eq.Slot,
			DecorationID: eq.DecorationID,
		}
		if eq.Decoration != nil {
			item.Decoration = &dto.PetDecorationResp{
				ID:       eq.Decoration.ID,
				Name:     eq.Decoration.Name,
				Category: eq.Decoration.Category,
				ImageURL: eq.Decoration.ImageURL,
			}
		}
		resp.Equipment = append(resp.Equipment, item)
	}

	return resp
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
