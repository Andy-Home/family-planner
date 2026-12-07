package handler

import (
	"net/http"
	"strconv"

	"family-planner/backend/internal/modules/course/dto"
	"family-planner/backend/internal/modules/course/service"
	"family-planner/backend/internal/util"

	"github.com/gin-gonic/gin"
)

type PendingConsumptionHandler struct {
	svc *service.PendingConsumptionService
}

func NewPendingConsumptionHandler(svc *service.PendingConsumptionService) *PendingConsumptionHandler {
	return &PendingConsumptionHandler{svc: svc}
}

func (h *PendingConsumptionHandler) List(c *gin.Context) {
	familyID := c.GetUint("family_id")
	status := c.DefaultQuery("status", "pending")
	list, err := h.svc.List(familyID, status)
	if err != nil {
		util.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	util.Success(c, list)
}

func (h *PendingConsumptionHandler) CountPending(c *gin.Context) {
	familyID := c.GetUint("family_id")
	count, err := h.svc.CountPending(familyID)
	if err != nil {
		util.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	util.Success(c, gin.H{"Count": count})
}

func (h *PendingConsumptionHandler) Update(c *gin.Context) {
	familyID := c.GetUint("family_id")
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		util.Error(c, http.StatusBadRequest, "invalid id")
		return
	}
	var req dto.UpdatePendingReq
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.svc.Update(familyID, uint(id), req); err != nil {
		util.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	util.SuccessMsg(c, "已更新")
}

func (h *PendingConsumptionHandler) Confirm(c *gin.Context) {
	familyID := c.GetUint("family_id")
	adminID := c.GetUint("user_id")
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		util.Error(c, http.StatusBadRequest, "invalid id")
		return
	}
	if err := h.svc.Confirm(familyID, adminID, uint(id)); err != nil {
		util.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	util.SuccessMsg(c, "已确认")
}

func (h *PendingConsumptionHandler) Reject(c *gin.Context) {
	familyID := c.GetUint("family_id")
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		util.Error(c, http.StatusBadRequest, "invalid id")
		return
	}
	if err := h.svc.Reject(familyID, uint(id)); err != nil {
		util.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	util.SuccessMsg(c, "已拒绝")
}
