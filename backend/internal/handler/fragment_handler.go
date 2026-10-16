package handler

import (
	"net/http"
	"strconv"

	"family-planner/backend/internal/service"

	"github.com/gin-gonic/gin"
)

type FragmentHandler struct{ svc *service.FragmentService }

func NewFragmentHandler(svc *service.FragmentService) *FragmentHandler {
	return &FragmentHandler{svc: svc}
}

// ============ 碎片类型 ============

type FragmentTypeReq struct {
	Name    string `json:"Name" binding:"required"`
	Icon    string `json:"Icon"`
	IconURL string `json:"IconURL"`
	Color   string `json:"Color"`
}

func (h *FragmentHandler) CreateType(c *gin.Context) {
	familyID := c.GetUint("family_id")
	var req FragmentTypeReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	t, err := h.svc.CreateType(familyID, service.FragmentTypeReq{
		Name: req.Name, Icon: req.Icon, IconURL: req.IconURL, Color: req.Color,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": t})
}

func (h *FragmentHandler) ListTypes(c *gin.Context) {
	familyID := c.GetUint("family_id")
	list, err := h.svc.ListTypes(familyID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": list})
}

func (h *FragmentHandler) UpdateType(c *gin.Context) {
	familyID := c.GetUint("family_id")
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	var req FragmentTypeReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := h.svc.UpdateType(familyID, uint(id), service.FragmentTypeReq{
		Name: req.Name, Icon: req.Icon, IconURL: req.IconURL, Color: req.Color,
	}); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "更新成功"})
}

func (h *FragmentHandler) DeleteType(c *gin.Context) {
	familyID := c.GetUint("family_id")
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	if err := h.svc.DeleteType(familyID, uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "删除成功"})
}

// ============ 碎片规则 ============

type FragmentRuleReq struct {
	TodoTemplateID      uint `json:"TodoTemplateID" binding:"required"`
	FragmentTypeID      uint `json:"FragmentTypeID" binding:"required"`
	AmountPerCompletion int  `json:"AmountPerCompletion"`
}

func (h *FragmentHandler) CreateRule(c *gin.Context) {
	familyID := c.GetUint("family_id")
	var req FragmentRuleReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	rule, err := h.svc.CreateRule(familyID, service.FragmentRuleReq{
		TodoTemplateID:      req.TodoTemplateID,
		FragmentTypeID:      req.FragmentTypeID,
		AmountPerCompletion: req.AmountPerCompletion,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": rule})
}

func (h *FragmentHandler) ListRules(c *gin.Context) {
	familyID := c.GetUint("family_id")
	list, err := h.svc.ListRules(familyID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": list})
}

func (h *FragmentHandler) UpdateRule(c *gin.Context) {
	familyID := c.GetUint("family_id")
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	var req FragmentRuleReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := h.svc.UpdateRule(familyID, uint(id), service.FragmentRuleReq{
		TodoTemplateID:      req.TodoTemplateID,
		FragmentTypeID:      req.FragmentTypeID,
		AmountPerCompletion: req.AmountPerCompletion,
	}); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "更新成功"})
}

func (h *FragmentHandler) DeleteRule(c *gin.Context) {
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

// ============ 余额与流水 ============

func (h *FragmentHandler) GetBalances(c *gin.Context) {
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
	balances, err := h.svc.GetBalances(familyID, uint(childID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": balances})
}

func (h *FragmentHandler) GetLogs(c *gin.Context) {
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
	typeID, _ := strconv.Atoi(c.DefaultQuery("type_id", "0"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))
	logs, err := h.svc.GetLogs(familyID, uint(childID), uint(typeID), limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": logs})
}

type AwardManualReq struct {
	ChildUserID    uint   `json:"ChildUserID" binding:"required"`
	FragmentTypeID uint   `json:"FragmentTypeID" binding:"required"`
	Amount         int    `json:"Amount" binding:"required"`
	Note           string `json:"Note"`
}

func (h *FragmentHandler) AwardManual(c *gin.Context) {
	familyID := c.GetUint("family_id")
	adminID := c.GetUint("user_id")
	var req AwardManualReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	log, err := h.svc.AwardManual(familyID, adminID, req.ChildUserID, req.FragmentTypeID, req.Amount, req.Note)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": log})
}
