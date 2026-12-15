package repository

import (
	"errors"

	"family-planner/backend/internal/model"

	"gorm.io/gorm"
)

type PetRepo struct {
	db *gorm.DB
}

func NewPetRepo(db *gorm.DB) *PetRepo {
	return &PetRepo{db: db}
}

// ============ 品种 ============

func (r *PetRepo) ListActiveSpecies() ([]model.PetSpecies, error) {
	var list []model.PetSpecies
	err := r.db.Where("active = ?", true).Find(&list).Error
	return list, err
}

func (r *PetRepo) ListAllSpecies() ([]model.PetSpecies, error) {
	var list []model.PetSpecies
	err := r.db.Order("id ASC").Find(&list).Error
	return list, err
}

func (r *PetRepo) FindSpeciesByID(id uint) (*model.PetSpecies, error) {
	var s model.PetSpecies
	err := r.db.First(&s, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &s, err
}

func (r *PetRepo) FindSpeciesByCode(code string) (*model.PetSpecies, error) {
	var s model.PetSpecies
	err := r.db.Where("code = ?", code).First(&s).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &s, err
}

func (r *PetRepo) CreateSpecies(s *model.PetSpecies) error {
	return r.db.Create(s).Error
}

func (r *PetRepo) UpdateSpecies(s *model.PetSpecies) error {
	return r.db.Save(s).Error
}

func (r *PetRepo) DeleteSpecies(id uint) error {
	return r.db.Delete(&model.PetSpecies{}, id).Error
}

func (r *PetRepo) CountPetsBySpecies(speciesID uint, count *int64) error {
	return r.db.Model(&model.Pet{}).Where("species_id = ?", speciesID).Count(count).Error
}

// ============ 宠物 ============

func (r *PetRepo) FindPetByOwner(familyID, userID uint) (*model.Pet, error) {
	var p model.Pet
	err := r.db.
		Preload("Species").
		Preload("Equipment").
		Preload("Equipment.Decoration").
		Where("family_id = ? AND owner_user_id = ?", familyID, userID).
		First(&p).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &p, err
}

func (r *PetRepo) FindPetByID(id uint) (*model.Pet, error) {
	var p model.Pet
	err := r.db.
		Preload("Species").
		Preload("Equipment").
		Preload("Equipment.Decoration").
		First(&p, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &p, err
}

func (r *PetRepo) CreatePet(p *model.Pet) error {
	return r.db.Create(p).Error
}

func (r *PetRepo) UpdatePet(p *model.Pet) error {
	return r.db.Save(p).Error
}

// ============ 装饰 ============

func (r *PetRepo) ListActiveDecorations() ([]model.PetDecoration, error) {
	var list []model.PetDecoration
	err := r.db.Where("active = ?", true).Order("category ASC, unlock_cost ASC").Find(&list).Error
	return list, err
}

func (r *PetRepo) ListAllDecorations() ([]model.PetDecoration, error) {
	var list []model.PetDecoration
	err := r.db.Order("category ASC, id ASC").Find(&list).Error
	return list, err
}

func (r *PetRepo) FindDecorationByID(id uint) (*model.PetDecoration, error) {
	var d model.PetDecoration
	err := r.db.First(&d, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &d, err
}

func (r *PetRepo) CreateDecoration(d *model.PetDecoration) error {
	return r.db.Create(d).Error
}

func (r *PetRepo) UpdateDecoration(d *model.PetDecoration) error {
	return r.db.Save(d).Error
}

func (r *PetRepo) DeleteDecoration(id uint) error {
	return r.db.Delete(&model.PetDecoration{}, id).Error
}

func (r *PetRepo) CountInventoryByDecoration(decorationID uint, count *int64) error {
	return r.db.Model(&model.PetInventory{}).Where("decoration_id = ?", decorationID).Count(count).Error
}

// ============ 库存 ============

func (r *PetRepo) ListInventory(familyID, userID uint) ([]model.PetInventory, error) {
	var list []model.PetInventory
	err := r.db.
		Preload("Decoration").
		Where("family_id = ? AND owner_user_id = ?", familyID, userID).
		Find(&list).Error
	return list, err
}

func (r *PetRepo) FindInventoryByDecoration(familyID, userID, decorationID uint) (*model.PetInventory, error) {
	var inv model.PetInventory
	err := r.db.
		Where("family_id = ? AND owner_user_id = ? AND decoration_id = ?", familyID, userID, decorationID).
		First(&inv).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &inv, err
}

func (r *PetRepo) CreateInventory(inv *model.PetInventory) error {
	return r.db.Create(inv).Error
}

// ============ 装备 ============

func (r *PetRepo) FindEquipmentBySlot(petID uint, slot string) (*model.PetEquipment, error) {
	var eq model.PetEquipment
	err := r.db.Where("pet_id = ? AND slot = ?", petID, slot).First(&eq).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &eq, err
}

func (r *PetRepo) CreateEquipment(eq *model.PetEquipment) error {
	return r.db.Create(eq).Error
}

func (r *PetRepo) UpdateEquipment(eq *model.PetEquipment) error {
	return r.db.Save(eq).Error
}

func (r *PetRepo) DeleteEquipmentBySlot(petID uint, slot string) error {
	return r.db.Where("pet_id = ? AND slot = ?", petID, slot).Delete(&model.PetEquipment{}).Error
}

// ============ 日志 ============

func (r *PetRepo) CreateActionLog(log *model.PetActionLog) error {
	return r.db.Create(log).Error
}

func (r *PetRepo) ListActionLogs(petID uint, limit int) ([]model.PetActionLog, error) {
	var list []model.PetActionLog
	err := r.db.Where("pet_id = ?", petID).Order("created_at DESC").Limit(limit).Find(&list).Error
	return list, err
}

// ============ 事务 ============

func (r *PetRepo) Transaction(fn func(txRepo *PetRepo) error) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		return fn(&PetRepo{db: tx})
	})
}

func (r *PetRepo) UpdateAllHungerAndMood() error {
	// 饥饿度：每小时 -5，范围 0~100
	if err := r.db.Exec(`
		UPDATE pets
		SET hunger = LEAST(100, GREATEST(0, 100 - TIMESTAMPDIFF(HOUR, last_fed_at, NOW()) * 5))
		WHERE deleted_at IS NULL AND last_fed_at IS NOT NULL
	`).Error; err != nil {
		return err
	}

	// 心情：每小时 -2，饥饿 < 30 时 -5，范围 0~100
	if err := r.db.Exec(`
		UPDATE pets
		SET mood = LEAST(100, GREATEST(0, 100 - TIMESTAMPDIFF(HOUR, last_played_at, NOW()) *
			CASE WHEN hunger < 30 THEN 5 ELSE 2 END))
		WHERE deleted_at IS NULL AND last_played_at IS NOT NULL
	`).Error; err != nil {
		return err
	}

	return nil
}
