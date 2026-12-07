package handler

import (
	"net/http"
	"strconv"

	"family-planner/backend/internal/modules/workout/dto"
	"family-planner/backend/internal/modules/workout/service"
	"family-planner/backend/internal/util"

	"github.com/gin-gonic/gin"
)

type WorkoutHandler struct{ svc *service.WorkoutService }

func NewWorkoutHandler(svc *service.WorkoutService) *WorkoutHandler {
	return &WorkoutHandler{svc: svc}
}

func getReadAll(c *gin.Context) bool {
	permsAny, ok := c.Get("permissions")
	if !ok {
		return false
	}
	perms, ok := permsAny.(map[string]bool)
	if !ok {
		return false
	}
	return perms[util.PermWorkoutReadAll]
}

func (h *WorkoutHandler) Create(c *gin.Context) {
	familyID := c.GetUint("family_id")
	userID := c.GetUint("user_id")

	var req dto.CreateWorkoutReq // ⬅️ 使用 dto
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	session, err := h.svc.CreateSession(familyID, userID, req)
	if err != nil {
		util.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	util.Success(c, session)
}

func (h *WorkoutHandler) List(c *gin.Context) {
	familyID := c.GetUint("family_id")
	userID := c.GetUint("user_id")
	readAll := getReadAll(c)
	start := c.DefaultQuery("start", "2000-01-01")
	end := c.DefaultQuery("end", "2099-12-31")

	sessions, err := h.svc.GetSessions(familyID, userID, readAll, start, end)
	if err != nil {
		util.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	util.Success(c, sessions)
}

func (h *WorkoutHandler) Get(c *gin.Context) {
	familyID := c.GetUint("family_id")
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		util.Error(c, http.StatusBadRequest, "invalid id")
		return
	}
	session, err := h.svc.GetSession(familyID, uint(id))
	if err != nil {
		util.Error(c, http.StatusNotFound, "记录不存在")
		return
	}
	util.Success(c, session)
}

func (h *WorkoutHandler) Update(c *gin.Context) {
	familyID := c.GetUint("family_id")
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		util.Error(c, http.StatusBadRequest, "invalid id")
		return
	}

	var req dto.UpdateWorkoutReq // ⬅️ 使用 dto
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	if err := h.svc.UpdateSession(familyID, uint(id), req); err != nil {
		util.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	util.SuccessMsg(c, "更新成功")
}

func (h *WorkoutHandler) Delete(c *gin.Context) {
	familyID := c.GetUint("family_id")
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		util.Error(c, http.StatusBadRequest, "invalid id")
		return
	}
	if err := h.svc.DeleteSession(familyID, uint(id)); err != nil {
		util.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	util.SuccessMsg(c, "删除成功")
}

func (h *WorkoutHandler) Trend(c *gin.Context) {
	familyID := c.GetUint("family_id")
	userID := c.GetUint("user_id")
	readAll := getReadAll(c)
	exercise := c.Query("exercise")
	if exercise == "" {
		util.Error(c, http.StatusBadRequest, "缺少 exercise 参数")
		return
	}
	points, err := h.svc.GetTrend(familyID, userID, readAll, exercise)
	if err != nil {
		util.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	util.Success(c, points)
}

func (h *WorkoutHandler) GetMaxLevels(c *gin.Context) {
	familyID := c.GetUint("family_id")
	userID := c.GetUint("user_id")
	readAll := getReadAll(c)

	levels, err := h.svc.GetMaxLevels(familyID, userID, readAll)
	if err != nil {
		util.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	util.Success(c, levels)
}

func (h *WorkoutHandler) GetLastSets(c *gin.Context) {
	familyID := c.GetUint("family_id")
	userID := c.GetUint("user_id")
	exercise := c.Query("exercise")
	if exercise == "" {
		util.Error(c, http.StatusBadRequest, "缺少 exercise 参数")
		return
	}

	sets, err := h.svc.GetLastSets(familyID, userID, exercise)
	if err != nil {
		util.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	util.Success(c, sets)
}
