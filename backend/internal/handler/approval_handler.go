package handler

import (
	"family-planner/backend/internal/service"
	"family-planner/backend/internal/util"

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

	util.Success(c, gin.H{
		"PendingConsumptions": pendingCount,
		"PendingCredits":      creditUsed,
	})
}
