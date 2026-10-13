package handler

import (
	"net/http"

	"family-planner/backend/internal/service"

	"github.com/gin-gonic/gin"
)

type ApprovalHandler struct {
	pendingSvc *service.PendingConsumptionService
	creditSvc  *service.RewardCreditService
}

func NewApprovalHandler(
	pendingSvc *service.PendingConsumptionService,
	creditSvc *service.RewardCreditService,
) *ApprovalHandler {
	return &ApprovalHandler{pendingSvc: pendingSvc, creditSvc: creditSvc}
}

// GetCount 返回各类待处理数量
func (h *ApprovalHandler) GetCount(c *gin.Context) {
	familyID := c.GetUint("family_id")

	pendingCount, _ := h.pendingSvc.CountPending(familyID)

	creditCounts, _ := h.creditSvc.GetStatusCount(familyID, 0)
	var creditUsed int64
	if creditCounts != nil {
		creditUsed = creditCounts["used"]
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": gin.H{
			"PendingConsumptions": pendingCount,
			"PendingCredits":      creditUsed,
		},
	})
}
