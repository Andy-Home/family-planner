package handler

import (
	"net/http"

	"family-planner/backend/internal/modules/content/dto"
	"family-planner/backend/internal/modules/content/service"
	"family-planner/backend/internal/util"

	"github.com/gin-gonic/gin"
)

type VocabHandler struct {
	svc *service.VocabService
}

func NewVocabHandler(svc *service.VocabService) *VocabHandler {
	return &VocabHandler{svc: svc}
}

// SaveToken POST /settings/maimemo-token
func (h *VocabHandler) SaveToken(c *gin.Context) {
	userID := c.GetUint("user_id")

	var req dto.SaveMaimemoTokenReq
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	resp, err := h.svc.SaveToken(c.Request.Context(), userID, req)
	if err != nil {
		util.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	util.Success(c, resp)
}

// GetTokenStatus GET /settings/maimemo-token/status
func (h *VocabHandler) GetTokenStatus(c *gin.Context) {
	userID := c.GetUint("user_id")
	resp, err := h.svc.GetTokenStatus(userID)
	if err != nil {
		util.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	util.Success(c, resp)
}

// VerifyToken POST /settings/maimemo-token/verify
func (h *VocabHandler) VerifyToken(c *gin.Context) {
	userID := c.GetUint("user_id")
	if err := h.svc.VerifyToken(c.Request.Context(), userID); err != nil {
		util.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	util.SuccessMsg(c, "连接成功")
}

// SyncFull POST /sync/full
func (h *VocabHandler) SyncFull(c *gin.Context) {
	userID := c.GetUint("user_id")
	resp, err := h.svc.SyncFull(c.Request.Context(), userID)
	if err != nil {
		util.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	util.Success(c, resp)
}

// SyncToday POST /sync/today
func (h *VocabHandler) SyncToday(c *gin.Context) {
	userID := c.GetUint("user_id")
	count, err := h.svc.SyncToday(c.Request.Context(), userID)
	if err != nil {
		util.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	util.Success(c, gin.H{"synced": count})
}

// GetStats GET /words/stats
func (h *VocabHandler) GetStats(c *gin.Context) {
	userID := c.GetUint("user_id")
	stats, err := h.svc.GetStats(userID)
	if err != nil {
		util.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	util.Success(c, stats)
}
