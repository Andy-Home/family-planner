package handler

import (
	"net/http"
	"strconv"

	"family-planner/backend/internal/modules/reward/dto"
	"family-planner/backend/internal/modules/reward/service"
	"family-planner/backend/internal/util"

	"github.com/gin-gonic/gin"
)

type RewardCreditHandler struct{ svc *service.RewardCreditService }

func NewRewardCreditHandler(svc *service.RewardCreditService) *RewardCreditHandler {
	return &RewardCreditHandler{svc: svc}
}

func (h *RewardCreditHandler) CreateRule(c *gin.Context) {
	familyID := c.GetUint("family_id")
	var req dto.RewardRuleReq
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	rule, err := h.svc.CreateRule(familyID, req) // 需修改 Service 签名
	if err != nil {
		util.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	util.Success(c, rule)
}

func (h *RewardCreditHandler) ListRules(c *gin.Context) {
	familyID := c.GetUint("family_id")
	list, err := h.svc.ListRules(familyID)
	if err != nil {
		util.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	util.Success(c, list)
}

func (h *RewardCreditHandler) UpdateRule(c *gin.Context) {
	familyID := c.GetUint("family_id")
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		util.Error(c, http.StatusBadRequest, "invalid id")
		return
	}
	var req dto.RewardRuleReq
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.svc.UpdateRule(familyID, uint(id), req); err != nil {
		util.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	util.SuccessMsg(c, "更新成功")
}

func (h *RewardCreditHandler) DeleteRule(c *gin.Context) {
	familyID := c.GetUint("family_id")
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		util.Error(c, http.StatusBadRequest, "invalid id")
		return
	}
	if err := h.svc.DeleteRule(familyID, uint(id)); err != nil {
		util.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	util.SuccessMsg(c, "删除成功")
}

func (h *RewardCreditHandler) Redeem(c *gin.Context) {
	familyID := c.GetUint("family_id")
	var req dto.RedeemReq
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	result, err := h.svc.Redeem(familyID, req.ChildUserID, req.RuleID)
	if err != nil {
		util.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	util.Success(c, result)
}

func (h *RewardCreditHandler) ListCredits(c *gin.Context) {
	familyID := c.GetUint("family_id")
	childIDStr := c.DefaultQuery("child_user_id", "0")
	childID, _ := strconv.Atoi(childIDStr)
	status := c.DefaultQuery("status", "all")
	list, err := h.svc.ListCredits(familyID, uint(childID), status)
	if err != nil {
		util.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	util.Success(c, list)
}

func (h *RewardCreditHandler) UseCredit(c *gin.Context) {
	familyID := c.GetUint("family_id")
	userID := c.GetUint("user_id")
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		util.Error(c, http.StatusBadRequest, "invalid id")
		return
	}
	if err := h.svc.UseCredit(familyID, userID, uint(id)); err != nil {
		util.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	util.SuccessMsg(c, "已使用")
}

func (h *RewardCreditHandler) ConfirmCredit(c *gin.Context) {
	familyID := c.GetUint("family_id")
	adminID := c.GetUint("user_id")
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		util.Error(c, http.StatusBadRequest, "invalid id")
		return
	}
	if err := h.svc.ConfirmCredit(familyID, adminID, uint(id)); err != nil {
		util.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	util.SuccessMsg(c, "已核销")
}

func (h *RewardCreditHandler) RejectCredit(c *gin.Context) {
	familyID := c.GetUint("family_id")
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		util.Error(c, http.StatusBadRequest, "invalid id")
		return
	}
	if err := h.svc.RejectCredit(familyID, uint(id)); err != nil {
		util.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	util.SuccessMsg(c, "已拒绝")
}

func (h *RewardCreditHandler) GetStatusCount(c *gin.Context) {
	familyID := c.GetUint("family_id")
	childIDStr := c.Query("child_user_id")
	if childIDStr == "" {
		util.Error(c, http.StatusBadRequest, "缺少 child_user_id")
		return
	}
	childID, _ := strconv.Atoi(childIDStr)
	counts, err := h.svc.GetStatusCount(familyID, uint(childID))
	if err != nil {
		util.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	util.Success(c, counts)
}

func (h *RewardCreditHandler) AwardManual(c *gin.Context) {
	familyID := c.GetUint("family_id")
	adminID := c.GetUint("user_id")
	var req dto.AwardManualCreditReq
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	credits, err := h.svc.AwardManual(familyID, adminID, req)
	if err != nil {
		util.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	util.Success(c, gin.H{
		"Count":   len(credits),
		"Credits": credits,
	})
}
