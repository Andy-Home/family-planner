package handler

import (
	"net/http"
	"strconv"

	"family-planner/backend/internal/service"

	"github.com/gin-gonic/gin"
)

type PointHandler struct{ svc *service.PointService }

func NewPointHandler(svc *service.PointService) *PointHandler {
	return &PointHandler{svc: svc}
}

// GetBalance 获取积分余额
func (h *PointHandler) GetBalance(c *gin.Context) {
	familyID := c.GetUint("family_id")
	childIDStr := c.Query("child_user_id")
	if childIDStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "缺少 child_user_id"})
		return
	}
	childID, err := strconv.Atoi(childIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid child_user_id"})
		return
	}
	balance, err := h.svc.GetBalance(familyID, uint(childID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": gin.H{"Balance": balance}})
}

// GetLogs 获取积分流水
func (h *PointHandler) GetLogs(c *gin.Context) {
	familyID := c.GetUint("family_id")
	childIDStr := c.Query("child_user_id")
	if childIDStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "缺少 child_user_id"})
		return
	}
	childID, err := strconv.Atoi(childIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid child_user_id"})
		return
	}
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))
	logs, err := h.svc.GetLogs(familyID, uint(childID), limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": logs})
}

// GetSettings 获取家庭设置
func (h *PointHandler) GetSettings(c *gin.Context) {
	familyID := c.GetUint("family_id")
	defaultPoints := h.svc.GetDefaultPoints(familyID)
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": gin.H{
		"DefaultPointsPerTodo": defaultPoints,
	}})
}

type UpdateSettingsReq struct {
	DefaultPointsPerTodo int `json:"DefaultPointsPerTodo"`
}

// UpdateSettings 更新家庭设置（admin）
func (h *PointHandler) UpdateSettings(c *gin.Context) {
	familyID := c.GetUint("family_id")
	var req UpdateSettingsReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := h.svc.UpdateDefaultPoints(familyID, req.DefaultPointsPerTodo); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "更新成功"})
}
