package handler

import (
	"net/http"
	"strconv"

	"family-planner/backend/internal/service"

	"github.com/gin-gonic/gin"
)

type RewardCreditHandler struct{ svc *service.RewardCreditService }

func NewRewardCreditHandler(svc *service.RewardCreditService) *RewardCreditHandler {
	return &RewardCreditHandler{svc: svc}
}

// ============ 兑换规则 ============

type RuleReq struct {
	FragmentTypeID uint           `json:"FragmentTypeID" binding:"required"`
	RewardName     string         `json:"RewardName" binding:"required"`
	RewardImage    string         `json:"RewardImage"`
	Tiers          []service.Tier `json:"Tiers" binding:"required"`
	Active         bool           `json:"Active"`
}

func (h *RewardCreditHandler) CreateRule(c *gin.Context) {
	familyID := c.GetUint("family_id")
	var req RuleReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	rule, err := h.svc.CreateRule(familyID, service.RuleReq{
		FragmentTypeID: req.FragmentTypeID,
		RewardName:     req.RewardName,
		RewardImage:    req.RewardImage,
		Tiers:          req.Tiers,
		Active:         req.Active,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": rule})
}

func (h *RewardCreditHandler) ListRules(c *gin.Context) {
	familyID := c.GetUint("family_id")
	list, err := h.svc.ListRules(familyID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": list})
}

func (h *RewardCreditHandler) UpdateRule(c *gin.Context) {
	familyID := c.GetUint("family_id")
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	var req RuleReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := h.svc.UpdateRule(familyID, uint(id), service.RuleReq{
		FragmentTypeID: req.FragmentTypeID,
		RewardName:     req.RewardName,
		RewardImage:    req.RewardImage,
		Tiers:          req.Tiers,
		Active:         req.Active,
	}); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "更新成功"})
}

func (h *RewardCreditHandler) DeleteRule(c *gin.Context) {
	familyID := c.GetUint("family_id")
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	if err := h.svc.DeleteRule(familyID, uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "删除成功"})
}

// ============ 兑换 ============

type RedeemReq struct {
	RuleID      uint `json:"RuleID" binding:"required"`
	ChildUserID uint `json:"ChildUserID" binding:"required"`
}

func (h *RewardCreditHandler) Redeem(c *gin.Context) {
	familyID := c.GetUint("family_id")
	var req RedeemReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	result, err := h.svc.Redeem(familyID, req.ChildUserID, req.RuleID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": result})
}

// ============ 券 ============

func (h *RewardCreditHandler) ListCredits(c *gin.Context) {
	familyID := c.GetUint("family_id")
	childIDStr := c.DefaultQuery("child_user_id", "0")
	childID, _ := strconv.Atoi(childIDStr)
	status := c.DefaultQuery("status", "all")
	list, err := h.svc.ListCredits(familyID, uint(childID), status)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": list})
}

func (h *RewardCreditHandler) UseCredit(c *gin.Context) {
	familyID := c.GetUint("family_id")
	userID := c.GetUint("user_id")
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	if err := h.svc.UseCredit(familyID, userID, uint(id)); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "已使用"})
}

func (h *RewardCreditHandler) ConfirmCredit(c *gin.Context) {
	familyID := c.GetUint("family_id")
	adminID := c.GetUint("user_id")
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	if err := h.svc.ConfirmCredit(familyID, adminID, uint(id)); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "已核销"})
}

func (h *RewardCreditHandler) RejectCredit(c *gin.Context) {
	familyID := c.GetUint("family_id")
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	if err := h.svc.RejectCredit(familyID, uint(id)); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "已拒绝"})
}

func (h *RewardCreditHandler) GetStatusCount(c *gin.Context) {
	familyID := c.GetUint("family_id")
	childIDStr := c.Query("child_user_id")
	if childIDStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "缺少 child_user_id"})
		return
	}
	childID, _ := strconv.Atoi(childIDStr)
	counts, err := h.svc.GetStatusCount(familyID, uint(childID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": counts})
}

type AwardManualCreditReq struct {
	ChildUserID uint   `json:"ChildUserID" binding:"required"`
	RuleID      uint   `json:"RuleID"`
	RewardName  string `json:"RewardName"`
	RewardImage string `json:"RewardImage"`
	Count       int    `json:"Count" binding:"required,min=1"`
	Note        string `json:"Note"`
}

func (h *RewardCreditHandler) AwardManual(c *gin.Context) {
	familyID := c.GetUint("family_id")
	adminID := c.GetUint("user_id")
	var req AwardManualCreditReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	credits, err := h.svc.AwardManual(familyID, adminID, service.AwardManualReq{
		ChildUserID: req.ChildUserID,
		RuleID:      req.RuleID,
		RewardName:  req.RewardName,
		RewardImage: req.RewardImage,
		Count:       req.Count,
		Note:        req.Note,
	})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": gin.H{
		"Count":   len(credits),
		"Credits": credits,
	}})
}
