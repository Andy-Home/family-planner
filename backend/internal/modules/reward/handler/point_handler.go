package handler

import (
	"net/http"
	"strconv"

	"family-planner/backend/internal/modules/reward/dto"
	"family-planner/backend/internal/modules/reward/service"
	"family-planner/backend/internal/util"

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
		util.Error(c, http.StatusBadRequest, "缺少 child_user_id")
		return
	}
	childID, err := strconv.Atoi(childIDStr)
	if err != nil {
		util.Error(c, http.StatusBadRequest, "invalid child_user_id")
		return
	}
	balance, err := h.svc.GetBalance(familyID, uint(childID))
	if err != nil {
		util.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	util.Success(c, gin.H{"Balance": balance})
}

func (h *PointHandler) GetLogs(c *gin.Context) {
	familyID := c.GetUint("family_id")
	childIDStr := c.Query("child_user_id")
	if childIDStr == "" {
		util.Error(c, http.StatusBadRequest, "缺少 child_user_id")
		return
	}
	childID, err := strconv.Atoi(childIDStr)
	if err != nil {
		util.Error(c, http.StatusBadRequest, "invalid child_user_id")
		return
	}
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))
	logs, err := h.svc.GetLogs(familyID, uint(childID), limit)
	if err != nil {
		util.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	util.Success(c, logs)
}

func (h *PointHandler) GetSettings(c *gin.Context) {
	familyID := c.GetUint("family_id")
	defaultPoints := h.svc.GetDefaultPoints(familyID)
	util.Success(c, gin.H{"DefaultPointsPerTodo": defaultPoints})
}

func (h *PointHandler) UpdateSettings(c *gin.Context) {
	familyID := c.GetUint("family_id")
	var req dto.UpdateSettingsReq
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.svc.UpdateDefaultPoints(familyID, req.DefaultPointsPerTodo); err != nil {
		util.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	util.SuccessMsg(c, "更新成功")
}
