package dto

import "time"

// ============ 品种 ============

type CreateSpeciesReq struct {
	Code            string `json:"Code" binding:"required"`
	Name            string `json:"Name" binding:"required"`
	Description     string `json:"Description"`
	AnimationConfig string `json:"AnimationConfig" binding:"required"`
	SlotPositions   string `json:"SlotPositions" binding:"required"`
	ThumbnailURL    string `json:"ThumbnailURL"`
	FallbackEmoji   string `json:"FallbackEmoji"`
	UnlockCost      int    `json:"UnlockCost"`
}

type UpdateSpeciesReq struct {
	Name            string `json:"Name"`
	Description     string `json:"Description"`
	AnimationConfig string `json:"AnimationConfig"`
	SlotPositions   string `json:"SlotPositions"`
	ThumbnailURL    string `json:"ThumbnailURL"`
	FallbackEmoji   string `json:"FallbackEmoji"`
	UnlockCost      int    `json:"UnlockCost"`
	Active          bool   `json:"Active"`
}

// ============ 装饰 ============

type CreateDecorationReq struct {
	Code        string `json:"Code" binding:"required"`
	Name        string `json:"Name" binding:"required"`
	Category    string `json:"Category" binding:"required"`
	ImageURL    string `json:"ImageURL" binding:"required"`
	UnlockCost  int    `json:"UnlockCost"`
	UnlockLevel int    `json:"UnlockLevel"`
}

type UpdateDecorationReq struct {
	Name        string `json:"Name"`
	Category    string `json:"Category"`
	ImageURL    string `json:"ImageURL"`
	UnlockCost  int    `json:"UnlockCost"`
	UnlockLevel int    `json:"UnlockLevel"`
	Active      bool   `json:"Active"`
}

// ============ 宠物操作 ============

type AdoptPetReq struct {
	SpeciesID uint   `json:"SpeciesID" binding:"required"`
	Name      string `json:"Name" binding:"required,min=1,max=20"`
}

type RenamePetReq struct {
	Name string `json:"Name" binding:"required,min=1,max=20"`
}

type EquipReq struct {
	DecorationID uint `json:"DecorationID" binding:"required"`
}

type UnequipReq struct {
	Slot string `json:"Slot" binding:"required"`
}

// ============ 响应 ============

type PetResp struct {
	ID           uint               `json:"ID"`
	SpeciesID    uint               `json:"SpeciesID"`
	Name         string             `json:"Name"`
	Level        int                `json:"Level"`
	Exp          int                `json:"Exp"`
	ExpToNext    int                `json:"ExpToNext"`
	Hunger       int                `json:"Hunger"`
	Mood         int                `json:"Mood"`
	LastFedAt    *time.Time         `json:"LastFedAt"`
	LastPlayedAt *time.Time         `json:"LastPlayedAt"`
	Species      *PetSpeciesResp    `json:"Species,omitempty"`
	Equipment    []PetEquipmentResp `json:"Equipment,omitempty"`
}

type PetSpeciesResp struct {
	ID              uint   `json:"ID"`
	Code            string `json:"Code"`
	Name            string `json:"Name"`
	Description     string `json:"Description"`
	AnimationConfig string `json:"AnimationConfig"`
	SlotPositions   string `json:"SlotPositions"`
	ThumbnailURL    string `json:"ThumbnailURL"`
	FallbackEmoji   string `json:"FallbackEmoji"`
	UnlockCost      int    `json:"UnlockCost"`
	Active          bool   `json:"Active"`
}

type PetDecorationResp struct {
	ID          uint   `json:"ID"`
	Code        string `json:"Code"`
	Name        string `json:"Name"`
	Category    string `json:"Category"`
	ImageURL    string `json:"ImageURL"`
	UnlockCost  int    `json:"UnlockCost"`
	UnlockLevel int    `json:"UnlockLevel"`
	Owned       bool   `json:"Owned"`
	Equipped    bool   `json:"Equipped"`
}

type PetInventoryResp struct {
	ID           uint               `json:"ID"`
	DecorationID uint               `json:"DecorationID"`
	Decoration   *PetDecorationResp `json:"Decoration"`
	AcquiredAt   time.Time          `json:"AcquiredAt"`
}

type PetEquipmentResp struct {
	Slot         string             `json:"Slot"`
	DecorationID uint               `json:"DecorationID"`
	Decoration   *PetDecorationResp `json:"Decoration"`
}
