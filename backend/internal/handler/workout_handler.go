package handler

import (
	"net/http"
	"strconv"

	"family-planner/backend/internal/model"
	"family-planner/backend/internal/service"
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
	perms := permsAny.(map[string]bool)
	return perms[util.PermWorkoutReadAll]
}

func (h *WorkoutHandler) Create(c *gin.Context) {
	familyID := c.GetUint("family_id")
	userID := c.GetUint("user_id")
	var session model.WorkoutSession
	if err := c.ShouldBindJSON(&session); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	session.FamilyID = familyID
	session.UserID = userID
	if err := h.svc.CreateSession(&session); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": session})
}

func (h *WorkoutHandler) List(c *gin.Context) {
	familyID := c.GetUint("family_id")
	userID := c.GetUint("user_id")
	readAll := getReadAll(c)
	start := c.DefaultQuery("start", "2000-01-01")
	end := c.DefaultQuery("end", "2099-12-31")
	sessions, err := h.svc.GetSessions(familyID, userID, readAll, start, end)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": sessions})
}

func (h *WorkoutHandler) Get(c *gin.Context) {
	familyID := c.GetUint("family_id")
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	session, err := h.svc.GetSession(familyID, uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "记录不存在"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": session})
}

func (h *WorkoutHandler) Update(c *gin.Context) {
	familyID := c.GetUint("family_id")
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	var session model.WorkoutSession
	if err := c.ShouldBindJSON(&session); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	session.ID = uint(id)
	session.FamilyID = familyID
	if err := h.svc.UpdateSession(&session); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "更新成功"})
}

func (h *WorkoutHandler) Delete(c *gin.Context) {
	familyID := c.GetUint("family_id")
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	if err := h.svc.DeleteSession(familyID, uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "删除成功"})
}

func (h *WorkoutHandler) Trend(c *gin.Context) {
	familyID := c.GetUint("family_id")
	userID := c.GetUint("user_id")
	readAll := getReadAll(c)
	exercise := c.Query("exercise")
	if exercise == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "缺少 exercise 参数"})
		return
	}
	points, err := h.svc.GetTrend(familyID, userID, readAll, exercise)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": points})
}

func (h *WorkoutHandler) GetMaxLevels(c *gin.Context) {
	familyID := c.GetUint("family_id")
	userID := c.GetUint("user_id")
	readAll := getReadAll(c)
	levels, err := h.svc.GetMaxLevels(familyID, userID, readAll)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": levels})
}

// GetLastSets 获取上一次同动作记录
func (h *WorkoutHandler) GetLastSets(c *gin.Context) {
	familyID := c.GetUint("family_id")
	userID := c.GetUint("user_id")
	exercise := c.Query("exercise")
	if exercise == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "缺少 exercise 参数"})
		return
	}

	sets, err := h.svc.GetLastSets(familyID, userID, exercise)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": sets})
}
