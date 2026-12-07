package handler

import (
	"net/http"
	"strconv"

	"family-planner/backend/internal/modules/workout/dto"
	"family-planner/backend/internal/modules/workout/service"
	"family-planner/backend/internal/util"

	"github.com/gin-gonic/gin"
)

type WorkoutPlanHandler struct {
	svc     *service.WorkoutPlanService
	syncSvc *service.WorkoutPlanSyncService
}

func NewWorkoutPlanHandler(svc *service.WorkoutPlanService, syncSvc *service.WorkoutPlanSyncService) *WorkoutPlanHandler {
	return &WorkoutPlanHandler{svc: svc, syncSvc: syncSvc}
}

func (h *WorkoutPlanHandler) List(c *gin.Context) {
	familyID := c.GetUint("family_id")
	userID := c.GetUint("user_id")
	includeInactive := c.Query("include_inactive") == "true"

	list, err := h.svc.List(familyID, userID, includeInactive)
	if err != nil {
		util.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	util.Success(c, list)
}

func (h *WorkoutPlanHandler) Get(c *gin.Context) {
	familyID := c.GetUint("family_id")
	id, _ := strconv.Atoi(c.Param("id"))

	plan, err := h.svc.Get(familyID, uint(id))
	if err != nil {
		util.Error(c, http.StatusNotFound, "计划不存在")
		return
	}
	util.Success(c, plan)
}

func (h *WorkoutPlanHandler) Create(c *gin.Context) {
	familyID := c.GetUint("family_id")
	userID := c.GetUint("user_id")

	var req dto.CreateWorkoutPlanReq
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	plan, err := h.svc.Create(familyID, userID, req)
	if err != nil {
		util.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	util.Success(c, plan)
}

func (h *WorkoutPlanHandler) Update(c *gin.Context) {
	familyID := c.GetUint("family_id")
	id, _ := strconv.Atoi(c.Param("id"))

	var req dto.UpdateWorkoutPlanReq
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	if err := h.svc.Update(familyID, uint(id), req); err != nil {
		util.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	util.SuccessMsg(c, "更新成功")
}

func (h *WorkoutPlanHandler) Delete(c *gin.Context) {
	familyID := c.GetUint("family_id")
	id, _ := strconv.Atoi(c.Param("id"))

	if err := h.svc.Delete(familyID, uint(id)); err != nil {
		util.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	util.SuccessMsg(c, "删除成功")
}

func (h *WorkoutPlanHandler) Enqueue(c *gin.Context) {
	familyID := c.GetUint("family_id")
	id, _ := strconv.Atoi(c.Param("id"))
	var req dto.EnqueuePlanReq
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	// 因为这里需要用到 syncSvc，我们在 Handler 结构体里注入它
	if err := h.syncSvc.Enqueue(familyID, uint(id), req.Date); err != nil {
		util.Error(c, http.StatusConflict, err.Error())
		return
	}
	util.SuccessMsg(c, "已排入待办")
}

func (h *WorkoutPlanHandler) RegenerateToday(c *gin.Context) {
	familyID := c.GetUint("family_id")
	id, _ := strconv.Atoi(c.Param("id"))

	if err := h.syncSvc.RegenerateToday(familyID, uint(id)); err != nil {
		util.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	util.SuccessMsg(c, "已重新生成")
}

func (h *WorkoutPlanHandler) SyncTodos(c *gin.Context) {
	familyID := c.GetUint("family_id")
	success, failed := h.syncSvc.SyncTodos(familyID)
	util.Success(c, gin.H{
		"success": success,
		"failed":  failed,
	})
}
