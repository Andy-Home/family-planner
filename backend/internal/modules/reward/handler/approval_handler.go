package handler

import (
	"family-planner/backend/internal/modules/reward/service"
	"family-planner/backend/internal/util"

	"github.com/gin-gonic/gin"
)

// PendingConsumptionCounter 定义审批页面需要的待确认消费查询能力。
type PendingConsumptionCounter interface {
	CountPending(familyID uint) (int64, error)
}

type ApprovalHandler struct {
	pendingSvc PendingConsumptionCounter
	creditSvc  *service.RewardCreditService
}

func NewApprovalHandler(
	pendingSvc PendingConsumptionCounter,
	creditSvc *service.RewardCreditService,
) *ApprovalHandler {
	return &ApprovalHandler{
		pendingSvc: pendingSvc,
		creditSvc:  creditSvc,
	}
}

// GetCount 返回各类待处理数量。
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
