package handler

import (
	"log/slog"
	"net/http"
	"strconv"

	"family-planner/backend/internal/modules/finance/dto"
	"family-planner/backend/internal/modules/finance/service"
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

func (h *FinanceHandler) ListTransactions(c *gin.Context) {
	familyID := c.GetUint("family_id")
	// 从 Query 获取 account_id，如果有就传，没有传 0（0 表示查全部）
	accountIDStr := c.Query("account_id")
	accountID := uint(0)
	if accountIDStr != "" {
		id, err := strconv.Atoi(accountIDStr)
		if err == nil {
			accountID = uint(id)
		}
	}

	list, err := h.svc.ListTransactions(familyID, accountID)
	if err != nil {
		util.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	util.Success(c, list)
}

func (h *FinanceHandler) UpdateTransaction(c *gin.Context) {
	familyID := c.GetUint("family_id")
	userID := c.GetUint("user_id")
	id, _ := strconv.Atoi(c.Param("id"))
	var req dto.UpdateTransactionReq
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.svc.UpdateTransaction(familyID, userID, uint(id), req); err != nil {
		util.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	util.SuccessMsg(c, "修改成功")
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

// 在 finance_handler.go 中
func (h *FinanceHandler) UpdateCategory(c *gin.Context) {
	familyID := c.GetUint("family_id")
	id, _ := strconv.Atoi(c.Param("id"))
	var req dto.UpdateCategoryReq
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.svc.UpdateCategory(familyID, uint(id), req); err != nil {
		util.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	util.SuccessMsg(c, "更新成功")
}

func (h *FinanceHandler) ListCategories(c *gin.Context) {
	familyID := c.GetUint("family_id")
	cats, err := h.svc.ListCategories(familyID)
	if err != nil {
		util.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	// 空家庭：自动 seed 默认分类
	if len(cats) == 0 {
		seeded, seedErr := h.svc.SeedDefaultCategories(familyID)
		if seedErr != nil {
			// 不阻塞用户查询，只记日志
			slog.Warn("[ListCategories] seed 默认分类失败", "familyID", familyID, "err", seedErr)
		} else if seeded {
			// 重新查询，把刚插入的分类返回
			cats, _ = h.svc.ListCategories(familyID)
		}
	}

	util.Success(c, cats)
}

// UpdateAccount PUT /finance/accounts/:id
func (h *FinanceHandler) UpdateAccount(c *gin.Context) {
	familyID := c.GetUint("family_id")
	id, _ := strconv.Atoi(c.Param("id"))
	var req dto.UpdateAccountReq
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Error(c, 400, err.Error())
		return
	}
	if err := h.svc.UpdateAccount(familyID, uint(id), req); err != nil {
		util.Error(c, 400, err.Error())
		return
	}
	util.SuccessMsg(c, "更新成功")
}

// DeleteAccount DELETE /finance/accounts/:id
func (h *FinanceHandler) DeleteAccount(c *gin.Context) {
	familyID := c.GetUint("family_id")
	id, _ := strconv.Atoi(c.Param("id"))
	if err := h.svc.DeleteAccount(familyID, uint(id)); err != nil {
		util.Error(c, 400, err.Error())
		return
	}
	util.SuccessMsg(c, "删除成功")
}

// DeleteCategory DELETE /finance/categories/:id
func (h *FinanceHandler) DeleteCategory(c *gin.Context) {
	familyID := c.GetUint("family_id")
	id, _ := strconv.Atoi(c.Param("id"))
	if err := h.svc.DeleteCategory(familyID, uint(id)); err != nil {
		util.Error(c, 400, err.Error())
		return
	}
	util.SuccessMsg(c, "删除成功")
}

// UpdatePlan PUT /finance/plans/:id
func (h *FinanceHandler) UpdatePlan(c *gin.Context) {
	familyID := c.GetUint("family_id")
	id, _ := strconv.Atoi(c.Param("id"))
	var req dto.UpdatePlanReq
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Error(c, 400, err.Error())
		return
	}
	if err := h.svc.UpdatePlan(familyID, uint(id), req); err != nil {
		util.Error(c, 400, err.Error())
		return
	}
	util.SuccessMsg(c, "更新成功")
}

// WithdrawFromPlan POST /finance/plans/withdraw
func (h *FinanceHandler) WithdrawFromPlan(c *gin.Context) {
	familyID := c.GetUint("family_id")
	var req dto.WithdrawPlanReq
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Error(c, 400, err.Error())
		return
	}
	if err := h.svc.WithdrawFromPlan(familyID, req); err != nil {
		util.Error(c, 400, err.Error())
		return
	}
	util.SuccessMsg(c, "取出成功")
}

// DeleteTransaction DELETE /finance/transactions/:id
func (h *FinanceHandler) DeleteTransaction(c *gin.Context) {
	familyID := c.GetUint("family_id")
	id, _ := strconv.Atoi(c.Param("id"))
	if err := h.svc.DeleteTransaction(familyID, uint(id)); err != nil {
		util.Error(c, 400, err.Error())
		return
	}
	util.SuccessMsg(c, "已删除并冲正资金")
}
