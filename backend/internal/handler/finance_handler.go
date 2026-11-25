package handler

import (
	"net/http"

	"family-planner/backend/internal/dto"
	"family-planner/backend/internal/service"
	"family-planner/backend/internal/util"

	"github.com/gin-gonic/gin"
)

type FinanceHandler struct {
	svc *service.FinanceService
}

func NewFinanceHandler(svc *service.FinanceService) *FinanceHandler {
	return &FinanceHandler{svc: svc}
}

// ============ 账户 ============
func (h *FinanceHandler) CreateAccount(c *gin.Context) {
	familyID := c.GetUint("family_id")
	var req dto.CreateAccountReq
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	acc, err := h.svc.CreateAccount(familyID, req)
	if err != nil {
		util.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	util.Success(c, acc)
}

func (h *FinanceHandler) ListAccounts(c *gin.Context) {
	familyID := c.GetUint("family_id")
	accounts, err := h.svc.ListAccounts(familyID)
	if err != nil {
		util.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	util.Success(c, accounts)
}

// ============ 交易 ============
func (h *FinanceHandler) CreateTransaction(c *gin.Context) {
	familyID := c.GetUint("family_id")
	userID := c.GetUint("user_id")
	var req dto.CreateTransactionReq
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.svc.CreateTransaction(familyID, userID, req); err != nil {
		util.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	util.SuccessMsg(c, "记账成功")
}

// ⬇️ 新增：获取流水记录
func (h *FinanceHandler) ListTransactions(c *gin.Context) {
	familyID := c.GetUint("family_id")
	list, err := h.svc.ListTransactions(familyID)
	if err != nil {
		util.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	util.Success(c, list)
}

// ============ 转账 ============
func (h *FinanceHandler) CreateTransfer(c *gin.Context) {
	familyID := c.GetUint("family_id")
	userID := c.GetUint("user_id")
	var req dto.CreateTransferReq
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.svc.CreateTransfer(familyID, userID, req); err != nil {
		util.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	util.SuccessMsg(c, "转账成功")
}

// ============ 储蓄计划 ============
func (h *FinanceHandler) CreatePlan(c *gin.Context) {
	familyID := c.GetUint("family_id")
	var req dto.CreatePlanReq
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.svc.CreatePlan(familyID, req); err != nil {
		util.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	util.SuccessMsg(c, "计划创建成功")
}

func (h *FinanceHandler) ListPlans(c *gin.Context) {
	familyID := c.GetUint("family_id")
	plans, err := h.svc.ListPlans(familyID)
	if err != nil {
		util.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	util.Success(c, plans)
}

func (h *FinanceHandler) DepositToPlan(c *gin.Context) {
	familyID := c.GetUint("family_id")
	var req dto.DepositPlanReq
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.svc.DepositToPlan(familyID, req); err != nil {
		util.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	util.SuccessMsg(c, "存入成功")
}

func (h *FinanceHandler) CreateCategory(c *gin.Context) {
	familyID := c.GetUint("family_id")
	var req dto.CreateCategoryReq
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	cat, err := h.svc.CreateCategory(familyID, req)
	if err != nil {
		util.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	util.Success(c, cat)
}

func (h *FinanceHandler) ListCategories(c *gin.Context) {
	familyID := c.GetUint("family_id")
	cats, err := h.svc.ListCategories(familyID)
	if err != nil {
		util.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	util.Success(c, cats)
}
