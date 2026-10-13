package handler

import (
	"net/http"
	"strconv"

	"family-planner/backend/internal/service"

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
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": list})
}

func (h *PendingConsumptionHandler) CountPending(c *gin.Context) {
	familyID := c.GetUint("family_id")
	count, err := h.svc.CountPending(familyID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": gin.H{"Count": count}})
}

type UpdateReq struct {
	CourseID uint    `json:"CourseID"`
	Amount   float64 `json:"Amount"`
	Note     string  `json:"Note"`
}

func (h *PendingConsumptionHandler) Update(c *gin.Context) {
	familyID := c.GetUint("family_id")
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	var req UpdateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := h.svc.Update(familyID, uint(id), service.UpdatePendingReq{
		CourseID: req.CourseID,
		Amount:   req.Amount,
		Note:     req.Note,
	}); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "已更新"})
}

func (h *PendingConsumptionHandler) Confirm(c *gin.Context) {
	familyID := c.GetUint("family_id")
	adminID := c.GetUint("user_id")
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	if err := h.svc.Confirm(familyID, adminID, uint(id)); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "已确认"})
}

func (h *PendingConsumptionHandler) Reject(c *gin.Context) {
	familyID := c.GetUint("family_id")
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	if err := h.svc.Reject(familyID, uint(id)); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "已拒绝"})
}
