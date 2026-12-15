package service

import (
	"errors"
	"fmt"
	"time"

	"family-planner/backend/internal/model"
	"family-planner/backend/internal/modules/pet/dto"
	"family-planner/backend/internal/modules/pet/repository"
)

// ============ PointManager 接口（只扣不加） ============

type PointManager interface {
	GetBalance(familyID, userID uint) (int, error)
	DeductPoints(familyID, userID uint, amount int, reason string) error
}

// ============ Service ============

const (
	FeedCost       = 5
	FeedHungerGain = 20
	PlayMoodGain   = 15
	PlayExpGain    = 5
	PlayCooldown   = 1 * time.Hour
)

type PetService struct {
	repo     *repository.PetRepo
	pointMgr PointManager
}

func NewPetService(repo *repository.PetRepo, pointMgr PointManager) *PetService {
	return &PetService{repo: repo, pointMgr: pointMgr}
}

// ============ 品种（管理端 + 用户端） ============

func (s *PetService) ListActiveSpecies() ([]model.PetSpecies, error) {
	return s.repo.ListActiveSpecies()
}

func (s *PetService) ListAllSpecies() ([]model.PetSpecies, error) {
	return s.repo.ListAllSpecies()
}

func (s *PetService) CreateSpecies(req dto.CreateSpeciesReq) (*model.PetSpecies, error) {
	existing, _ := s.repo.FindSpeciesByCode(req.Code)
	if existing != nil {
		return nil, errors.New("该 code 已存在")
	}
	species := &model.PetSpecies{
		Code:            req.Code,
		Name:            req.Name,
		Description:     req.Description,
		AnimationConfig: req.AnimationConfig,
		SlotPositions:   req.SlotPositions,
		ThumbnailURL:    req.ThumbnailURL,
		FallbackEmoji:   req.FallbackEmoji,
		UnlockCost:      req.UnlockCost,
		Active:          true,
	}
	if err := s.repo.CreateSpecies(species); err != nil {
		return nil, err
	}
	return species, nil
}

func (s *PetService) UpdateSpecies(id uint, req dto.UpdateSpeciesReq) error {
	species, _ := s.repo.FindSpeciesByID(id)
	if species == nil {
		return errors.New("品种不存在")
	}
	species.Name = req.Name
	species.Description = req.Description
	species.AnimationConfig = req.AnimationConfig
	species.SlotPositions = req.SlotPositions
	species.ThumbnailURL = req.ThumbnailURL
	species.FallbackEmoji = req.FallbackEmoji
	species.UnlockCost = req.UnlockCost
	species.Active = req.Active
	return s.repo.UpdateSpecies(species)
}

func (s *PetService) DeleteSpecies(id uint) error {
	var count int64
	if err := s.repo.CountPetsBySpecies(id, &count); err != nil {
		return fmt.Errorf("检查品种使用情况失败: %w", err)
	}
	if count > 0 {
		return errors.New("有宠物正在使用这个品种，无法删除")
	}
	return s.repo.DeleteSpecies(id)
}

// ============ 装饰（管理端 + 用户端） ============

func (s *PetService) ListAllDecorations() ([]model.PetDecoration, error) {
	return s.repo.ListAllDecorations()
}

func (s *PetService) CreateDecoration(req dto.CreateDecorationReq) (*model.PetDecoration, error) {
	dec := &model.PetDecoration{
		Code:        req.Code,
		Name:        req.Name,
		Category:    req.Category,
		ImageURL:    req.ImageURL,
		UnlockCost:  req.UnlockCost,
		UnlockLevel: req.UnlockLevel,
		Active:      true,
	}
	if err := s.repo.CreateDecoration(dec); err != nil {
		return nil, err
	}
	return dec, nil
}

func (s *PetService) UpdateDecoration(id uint, req dto.UpdateDecorationReq) error {
	dec, _ := s.repo.FindDecorationByID(id)
	if dec == nil {
		return errors.New("装饰不存在")
	}
	dec.Name = req.Name
	dec.Category = req.Category
	dec.ImageURL = req.ImageURL
	dec.UnlockCost = req.UnlockCost
	dec.UnlockLevel = req.UnlockLevel
	dec.Active = req.Active
	return s.repo.UpdateDecoration(dec)
}

func (s *PetService) DeleteDecoration(id uint) error {
	var count int64
	if err := s.repo.CountInventoryByDecoration(id, &count); err != nil {
		return fmt.Errorf("检查装饰使用情况失败: %w", err)
	}
	if count > 0 {
		return errors.New("有用户已拥有这个装饰，无法删除")
	}
	return s.repo.DeleteDecoration(id)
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
	existing, _ := s.repo.FindPetByOwner(familyID, userID)
	if existing != nil {
		return nil, errors.New("你已经有宠物了")
	}

	species, err := s.repo.FindSpeciesByID(req.SpeciesID)
	if err != nil || species == nil {
		return nil, errors.New("品种不存在")
	}
	if !species.Active {
		return nil, errors.New("该品种已下架")
	}

	if species.UnlockCost > 0 {
		balance, err := s.pointMgr.GetBalance(familyID, userID)
		if err != nil {
			return nil, err
		}
		if balance < species.UnlockCost {
			return nil, fmt.Errorf("积分不足，需要 %d 积分", species.UnlockCost)
		}
	}

	var pet *model.Pet
	err = s.repo.Transaction(func(txRepo *repository.PetRepo) error {
		if species.UnlockCost > 0 {
			if err := s.pointMgr.DeductPoints(familyID, userID, species.UnlockCost, "领养宠物"); err != nil {
				return err
			}
		}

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

	balance, err := s.pointMgr.GetBalance(familyID, userID)
	if err != nil {
		return err
	}
	if balance < FeedCost {
		return errors.New("积分不足")
	}

	return s.repo.Transaction(func(txRepo *repository.PetRepo) error {
		if err := s.pointMgr.DeductPoints(familyID, userID, FeedCost, "喂食宠物"); err != nil {
			return err
		}
		pet.Hunger = minInt(100, pet.Hunger+FeedHungerGain)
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

	if pet.LastPlayedAt != nil {
		elapsed := time.Since(*pet.LastPlayedAt)
		if elapsed < PlayCooldown {
			remain := PlayCooldown - elapsed
			return fmt.Errorf("宠物还在休息，%d 分钟后再来", int(remain.Minutes()))
		}
	}

	now := time.Now()
	pet.Mood = minInt(100, pet.Mood+PlayMoodGain)
	pet.LastPlayedAt = &now

	pet.Exp += PlayExpGain
	newLevel := CalcLevel(pet.Exp)
	if newLevel > pet.Level {
		pet.Level = newLevel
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

func (s *PetService) AwardExpForCompletion(familyID, userID uint, exp int) error {
	pet, _ := s.repo.FindPetByOwner(familyID, userID)
	if pet == nil {
		return nil
	}

	pet.Exp += exp
	newLevel := CalcLevel(pet.Exp)
	if newLevel > pet.Level {
		pet.Level = newLevel
	}
	return s.repo.UpdatePet(pet)
}

// PetService
func (s *PetService) RevokeExpForUncompletion(familyID, userID uint, exp int) error {
	pet, _ := s.repo.FindPetByOwner(familyID, userID)
	if pet == nil {
		return nil
	}
	pet.Exp -= exp
	if pet.Exp < 0 {
		pet.Exp = 0
	}
	newLevel := CalcLevel(pet.Exp)
	if newLevel < pet.Level {
		pet.Level = newLevel
	}
	return s.repo.UpdatePet(pet)
}

func (s *PetService) GetLogs(familyID, userID, petID uint) ([]model.PetActionLog, error) {
	if _, err := s.checkPetOwnership(familyID, userID, petID); err != nil {
		return nil, err
	}
	return s.repo.ListActionLogs(petID, 30)
}

// ============ 装饰（用户端） ============

func (s *PetService) ListDecorations(familyID, userID uint) ([]dto.PetDecorationResp, error) {
	decorations, err := s.repo.ListActiveDecorations()
	if err != nil {
		return nil, err
	}

	inventory, _ := s.repo.ListInventory(familyID, userID)
	ownedMap := make(map[uint]bool)
	for _, inv := range inventory {
		ownedMap[inv.DecorationID] = true
	}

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

	existing, _ := s.repo.FindInventoryByDecoration(familyID, userID, decorationID)
	if existing != nil {
		return errors.New("你已经拥有这个装饰了")
	}

	balance, err := s.pointMgr.GetBalance(familyID, userID)
	if err != nil {
		return err
	}
	if balance < decoration.UnlockCost {
		return fmt.Errorf("积分不足，需要 %d 积分", decoration.UnlockCost)
	}

	return s.repo.Transaction(func(txRepo *repository.PetRepo) error {
		if decoration.UnlockCost > 0 {
			if err := s.pointMgr.DeductPoints(familyID, userID, decoration.UnlockCost, "购买宠物装饰"); err != nil {
				return err
			}
		}
		inv := &model.PetInventory{
			FamilyID:     familyID,
			OwnerUserID:  userID,
			DecorationID: decorationID,
		}
		if err := txRepo.CreateInventory(inv); err != nil {
			return err
		}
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

	inv, _ := s.repo.FindInventoryByDecoration(familyID, userID, req.DecorationID)
	if inv == nil {
		return errors.New("你没有这个装饰")
	}

	decoration, _ := s.repo.FindDecorationByID(req.DecorationID)
	if decoration == nil {
		return errors.New("装饰不存在")
	}

	if pet.Level < decoration.UnlockLevel {
		return fmt.Errorf("需要 Lv.%d 才能装备", decoration.UnlockLevel)
	}

	existing, _ := s.repo.FindEquipmentBySlot(petID, decoration.Category)
	if existing != nil {
		existing.DecorationID = req.DecorationID
		return s.repo.UpdateEquipment(existing)
	}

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
		Hunger:       clamp(pet.Hunger, 0, 100),
		Mood:         clamp(pet.Mood, 0, 100),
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
			Active:          pet.Species.Active,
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

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func clamp(v, min, max int) int {
	if v < min {
		return min
	}
	if v > max {
		return max
	}
	return v
}
