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

// CreateAccount POST /finance/accounts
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

// ListAccounts GET /finance/accounts
func (h *FinanceHandler) ListAccounts(c *gin.Context) {
	familyID := c.GetUint("family_id")
	accounts, err := h.svc.ListAccounts(familyID)
	if err != nil {
		util.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	util.Success(c, accounts)
}

// ============ 交易 (收入/支出) ============

// CreateTransaction POST /finance/transactions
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

// ============ 转账 ============

// CreateTransfer POST /finance/transfers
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
