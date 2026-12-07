package handler

import (
	"net/http"
	"strconv"

	"family-planner/backend/internal/modules/reward/dto"
	"family-planner/backend/internal/modules/reward/service"
	"family-planner/backend/internal/util"

	"github.com/gin-gonic/gin"
)

type FragmentHandler struct{ svc *service.FragmentService }

func NewFragmentHandler(svc *service.FragmentService) *FragmentHandler {
	return &FragmentHandler{svc: svc}
}

// ============ 碎片类型 ============

func (h *FragmentHandler) CreateType(c *gin.Context) {
	familyID := c.GetUint("family_id")
	var req dto.FragmentTypeReq
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	t, err := h.svc.CreateType(familyID, req) // ⬅️ 直接传 req
	if err != nil {
		util.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	util.Success(c, t)
}

func (h *FragmentHandler) ListTypes(c *gin.Context) {
	familyID := c.GetUint("family_id")
	list, err := h.svc.ListTypes(familyID)
	if err != nil {
		util.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	util.Success(c, list)
}

func (h *FragmentHandler) UpdateType(c *gin.Context) {
	familyID := c.GetUint("family_id")
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		util.Error(c, http.StatusBadRequest, "invalid id")
		return
	}
	var req dto.FragmentTypeReq
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.svc.UpdateType(familyID, uint(id), req); err != nil {
		util.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	util.SuccessMsg(c, "更新成功")
}

func (h *FragmentHandler) DeleteType(c *gin.Context) {
	familyID := c.GetUint("family_id")
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		util.Error(c, http.StatusBadRequest, "invalid id")
		return
	}
	if err := h.svc.DeleteType(familyID, uint(id)); err != nil {
		util.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	util.SuccessMsg(c, "删除成功")
}

// ============ 碎片规则 ============

func (h *FragmentHandler) CreateRule(c *gin.Context) {
	familyID := c.GetUint("family_id")
	var req dto.FragmentRuleReq
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	rule, err := h.svc.CreateRule(familyID, req)
	if err != nil {
		util.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	util.Success(c, rule)
}

func (h *FragmentHandler) ListRules(c *gin.Context) {
	familyID := c.GetUint("family_id")
	list, err := h.svc.ListRules(familyID)
	if err != nil {
		util.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	util.Success(c, list)
}

func (h *FragmentHandler) UpdateRule(c *gin.Context) {
	familyID := c.GetUint("family_id")
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		util.Error(c, http.StatusBadRequest, "invalid id")
		return
	}
	var req dto.FragmentRuleReq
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

func (h *FragmentHandler) DeleteRule(c *gin.Context) {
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

// ============ 余额与流水 ============

func (h *FragmentHandler) GetBalances(c *gin.Context) {
	familyID := c.GetUint("family_id")
	childIDStr := c.Query("child_user_id")
	if childIDStr == "" {
		util.Error(c, http.StatusBadRequest, "缺少 child_user_id")
		return
	}
	childID, err := strconv.Atoi(childIDStr)
	if err != nil {
		util.Error(c, http.StatusBadRequest, "invalid child_user_id")
		return
	}
	balances, err := h.svc.GetBalances(familyID, uint(childID))
	if err != nil {
		util.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	util.Success(c, balances)
}

func (h *FragmentHandler) GetLogs(c *gin.Context) {
	familyID := c.GetUint("family_id")
	childIDStr := c.Query("child_user_id")
	if childIDStr == "" {
		util.Error(c, http.StatusBadRequest, "缺少 child_user_id")
		return
	}
	childID, err := strconv.Atoi(childIDStr)
	if err != nil {
		util.Error(c, http.StatusBadRequest, "invalid child_user_id")
		return
	}
	typeID, _ := strconv.Atoi(c.DefaultQuery("type_id", "0"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))
	logs, err := h.svc.GetLogs(familyID, uint(childID), uint(typeID), limit)
	if err != nil {
		util.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	util.Success(c, logs)
}

func (h *FragmentHandler) AwardManual(c *gin.Context) {
	familyID := c.GetUint("family_id")
	adminID := c.GetUint("user_id")
	var req dto.AwardManualReq
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	log, err := h.svc.AwardManual(familyID, adminID, req.ChildUserID, req.FragmentTypeID, req.Amount, req.Note)
	if err != nil {
		util.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	util.Success(c, log)
}
