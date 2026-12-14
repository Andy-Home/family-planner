package handler

import (
	"net/http"
	"strconv"

	"family-planner/backend/internal/modules/pet/dto"
	"family-planner/backend/internal/modules/pet/service"
	"family-planner/backend/internal/util"

	"github.com/gin-gonic/gin"
)

type PetHandler struct {
	svc *service.PetService
}

func NewPetHandler(svc *service.PetService) *PetHandler {
	return &PetHandler{svc: svc}
}

// GET /api/v1/pet/species
func (h *PetHandler) ListSpecies(c *gin.Context) {
	list, err := h.svc.ListSpecies()
	if err != nil {
		util.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	util.Success(c, list)
}

// GET /api/v1/pet
func (h *PetHandler) GetMyPet(c *gin.Context) {
	familyID := c.GetUint("family_id")
	userID := c.GetUint("user_id")

	pet, err := h.svc.GetMyPet(familyID, userID)
	if err != nil {
		util.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	if pet == nil {
		util.Error(c, http.StatusNotFound, "还没有宠物")
		return
	}
	util.Success(c, pet)
}

// POST /api/v1/pet/adopt
func (h *PetHandler) Adopt(c *gin.Context) {
	familyID := c.GetUint("family_id")
	userID := c.GetUint("user_id")

	var req dto.AdoptPetReq
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	pet, err := h.svc.Adopt(familyID, userID, req)
	if err != nil {
		util.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	util.Success(c, pet)
}

// PATCH /api/v1/pet/:id
func (h *PetHandler) Rename(c *gin.Context) {
	familyID := c.GetUint("family_id")
	userID := c.GetUint("user_id")
	id, _ := strconv.Atoi(c.Param("id"))

	var req dto.RenamePetReq
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	if err := h.svc.Rename(familyID, userID, uint(id), req); err != nil {
		util.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	util.SuccessMsg(c, "已改名")
}

// POST /api/v1/pet/:id/feed
func (h *PetHandler) Feed(c *gin.Context) {
	familyID := c.GetUint("family_id")
	userID := c.GetUint("user_id")
	id, _ := strconv.Atoi(c.Param("id"))

	if err := h.svc.Feed(familyID, userID, uint(id)); err != nil {
		util.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	util.SuccessMsg(c, "喂食成功")
}

// POST /api/v1/pet/:id/play
func (h *PetHandler) Play(c *gin.Context) {
	familyID := c.GetUint("family_id")
	userID := c.GetUint("user_id")
	id, _ := strconv.Atoi(c.Param("id"))

	if err := h.svc.Play(familyID, userID, uint(id)); err != nil {
		util.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	util.SuccessMsg(c, "玩耍成功")
}

// GET /api/v1/pet/:id/logs
func (h *PetHandler) GetLogs(c *gin.Context) {
	familyID := c.GetUint("family_id")
	userID := c.GetUint("user_id")
	id, _ := strconv.Atoi(c.Param("id"))

	logs, err := h.svc.GetLogs(familyID, userID, uint(id))
	if err != nil {
		util.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	util.Success(c, logs)
}

// GET /api/v1/pet/decorations
func (h *PetHandler) ListDecorations(c *gin.Context) {
	familyID := c.GetUint("family_id")
	userID := c.GetUint("user_id")

	list, err := h.svc.ListDecorations(familyID, userID)
	if err != nil {
		util.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	util.Success(c, list)
}

// POST /api/v1/pet/decorations/:id/buy
func (h *PetHandler) BuyDecoration(c *gin.Context) {
	familyID := c.GetUint("family_id")
	userID := c.GetUint("user_id")
	id, _ := strconv.Atoi(c.Param("id"))

	if err := h.svc.BuyDecoration(familyID, userID, uint(id)); err != nil {
		util.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	util.SuccessMsg(c, "购买成功")
}

// GET /api/v1/pet/inventory
func (h *PetHandler) GetInventory(c *gin.Context) {
	familyID := c.GetUint("family_id")
	userID := c.GetUint("user_id")

	list, err := h.svc.GetInventory(familyID, userID)
	if err != nil {
		util.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	util.Success(c, list)
}

// POST /api/v1/pet/:id/equip
func (h *PetHandler) Equip(c *gin.Context) {
	familyID := c.GetUint("family_id")
	userID := c.GetUint("user_id")
	id, _ := strconv.Atoi(c.Param("id"))

	var req dto.EquipReq
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	if err := h.svc.Equip(familyID, userID, uint(id), req); err != nil {
		util.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	util.SuccessMsg(c, "已装备")
}

// POST /api/v1/pet/:id/unequip
func (h *PetHandler) Unequip(c *gin.Context) {
	familyID := c.GetUint("family_id")
	userID := c.GetUint("user_id")
	id, _ := strconv.Atoi(c.Param("id"))

	var req dto.UnequipReq
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	if err := h.svc.Unequip(familyID, userID, uint(id), req); err != nil {
		util.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	util.SuccessMsg(c, "已卸下")
}
