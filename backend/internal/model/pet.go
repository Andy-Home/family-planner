package model

import (
	"time"

	"gorm.io/gorm"
)

// PetSpecies 宠物品种（静态配置）
type PetSpecies struct {
	gorm.Model
	Code        string `gorm:"type:varchar(32);uniqueIndex;not null" json:"Code"`
	Name        string `gorm:"type:varchar(50);not null" json:"Name"`
	Description string `gorm:"type:text" json:"Description"`

	// ⭐ 动画帧配置（JSON）
	// 格式：{"idle": {"frames": 10, "fps": 8, "url": "/pets/cat/idle/"}, "happy": {...}}
	AnimationConfig string `gorm:"type:json;not null" json:"AnimationConfig"`

	// ⭐ 槽位坐标（JSON，每个品种独立）
	// 格式：{"hat": {"top":"5%","left":"50%",...}, ...}
	SlotPositions string `gorm:"type:json;not null" json:"SlotPositions"`

	ThumbnailURL  string `gorm:"type:varchar(500)" json:"ThumbnailURL"`
	FallbackEmoji string `gorm:"type:varchar(20);default:'🐶'" json:"FallbackEmoji"`
	UnlockCost    int    `gorm:"default:0" json:"UnlockCost"`
	Active        bool   `gorm:"default:true" json:"Active"`
}

// Pet 宠物实例（每个孩子一只）
type Pet struct {
	gorm.Model
	FamilyID    uint `gorm:"index;not null" json:"FamilyID"`
	OwnerUserID uint `gorm:"index;not null" json:"OwnerUserID"`
	SpeciesID   uint `gorm:"index;not null" json:"SpeciesID"`

	Name   string `gorm:"type:varchar(50);not null" json:"Name"`
	Level  int    `gorm:"default:1" json:"Level"`
	Exp    int    `gorm:"default:0" json:"Exp"`
	Hunger int    `gorm:"default:100" json:"Hunger"`
	Mood   int    `gorm:"default:100" json:"Mood"`

	LastFedAt    *time.Time `json:"LastFedAt"`
	LastPlayedAt *time.Time `json:"LastPlayedAt"`

	Species   *PetSpecies    `gorm:"foreignKey:SpeciesID" json:"Species,omitempty"`
	Equipment []PetEquipment `gorm:"foreignKey:PetID" json:"Equipment,omitempty"`
}

// PetDecoration 装饰定义（静态配置）
type PetDecoration struct {
	gorm.Model
	Code              string `gorm:"type:varchar(32);uniqueIndex;not null" json:"Code"`
	Name              string `gorm:"type:varchar(50);not null" json:"Name"`
	Category          string `gorm:"type:varchar(32);not null;index" json:"Category"` // hat / glasses / scarf / handheld / background
	ImageURL          string `gorm:"type:varchar(500);not null" json:"ImageURL"`
	UnlockCost        int    `gorm:"default:0" json:"UnlockCost"`
	UnlockLevel       int    `gorm:"default:1" json:"UnlockLevel"`       // 需要多少级才能装备
	CompatibleSpecies string `gorm:"type:json" json:"CompatibleSpecies"` // JSON 数组，空=通用
	Active            bool   `gorm:"default:true" json:"Active"`
}

// PetInventory 用户拥有的装饰
type PetInventory struct {
	gorm.Model
	FamilyID     uint `gorm:"index;not null" json:"FamilyID"`
	OwnerUserID  uint `gorm:"index;not null" json:"OwnerUserID"`
	DecorationID uint `gorm:"index;not null" json:"DecorationID"`

	Decoration *PetDecoration `gorm:"foreignKey:DecorationID" json:"Decoration,omitempty"`
}

// PetEquipment 宠物装备（同槽位只能一个）
type PetEquipment struct {
	gorm.Model
	PetID        uint   `gorm:"index;not null" json:"PetID"`
	DecorationID uint   `gorm:"index;not null" json:"DecorationID"`
	Slot         string `gorm:"type:varchar(32);not null" json:"Slot"`

	Decoration *PetDecoration `gorm:"foreignKey:DecorationID" json:"Decoration,omitempty"`
}

// PetLevelReward 升级奖励配置（静态）
type PetLevelReward struct {
	gorm.Model
	Level        int    `gorm:"uniqueIndex;not null" json:"Level"`
	UnlockSlot   string `gorm:"type:varchar(32)" json:"UnlockSlot"` // 解锁哪个槽位
	RewardPoints int    `gorm:"default:0" json:"RewardPoints"`
	Description  string `gorm:"type:varchar(100)" json:"Description"`
}

// PetActionLog 宠物动作日志
type PetActionLog struct {
	gorm.Model
	FamilyID   uint   `gorm:"index;not null" json:"FamilyID"`
	PetID      uint   `gorm:"index" json:"PetID"`
	UserID     uint   `gorm:"index;not null" json:"UserID"`
	ActionType string `gorm:"type:varchar(32);not null" json:"ActionType"` // adopt / feed / play / buy_decoration / equip
	CostPoints int    `gorm:"default:0" json:"CostPoints"`
	Note       string `gorm:"type:varchar(255)" json:"Note"`
}
