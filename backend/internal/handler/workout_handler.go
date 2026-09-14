package handler

import (
	"family-planner/backend/internal/model"
	"family-planner/backend/internal/service"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type WorkoutHandler struct {
	svc *service.WorkoutService
}

func NewWorkoutHandler(svc *service.WorkoutService) *WorkoutHandler {
	return &WorkoutHandler{svc: svc}
}

// Create 创建锻炼记录
func (h *WorkoutHandler) Create(c *gin.Context) {
	var session model.WorkoutSession
	if err := c.ShouldBindJSON(&session); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := h.svc.CreateSession(&session); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": session})
}

// List 按日期范围查询
func (h *WorkoutHandler) List(c *gin.Context) {
	start := c.DefaultQuery("start", "")
	end := c.DefaultQuery("end", "")
	sessions, err := h.svc.GetSessions(start, end)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": sessions})
}

// Get 获取单个
func (h *WorkoutHandler) Get(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	session, err := h.svc.GetSession(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "记录不存在"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": session})
}

// Update 更新
func (h *WorkoutHandler) Update(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var session model.WorkoutSession
	if err := c.ShouldBindJSON(&session); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	session.ID = uint(id)
	if err := h.svc.UpdateSession(&session); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "更新成功"})
}

// Delete 删除
func (h *WorkoutHandler) Delete(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	if err := h.svc.DeleteSession(uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "删除成功"})
}

// Trend 单动作趋势
func (h *WorkoutHandler) Trend(c *gin.Context) {
	exercise := c.Query("exercise")
	if exercise == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "缺少 exercise 参数"})
		return
	}
	points, err := h.svc.GetTrend(exercise)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": points})
}

// GetMaxLevels 获取各动作历史最高等级
func (h *WorkoutHandler) GetMaxLevels(c *gin.Context) {
	levels, err := h.svc.GetMaxLevels()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": levels})
}