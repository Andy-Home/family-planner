package handler

import (
	"family-planner/backend/internal/model"
	"family-planner/backend/internal/service"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type CourseHandler struct {
	svc *service.CourseService
}

func NewCourseHandler(svc *service.CourseService) *CourseHandler {
	return &CourseHandler{svc: svc}
}

// Create 创建课程
func (h *CourseHandler) Create(c *gin.Context) {
	var req struct {
		ChildName    string  `binding:"required"`
		CourseName   string  `binding:"required"`
		TotalHours   float64 `binding:"required,gt=0"`
		PricePerHour float64
		TotalPrice   float64
		Teacher      string
		Location     string
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	course := &model.Course{
		ChildName:    req.ChildName,
		CourseName:   req.CourseName,
		TotalHours:   req.TotalHours,
		PricePerHour: req.PricePerHour,
		TotalPrice:   req.TotalPrice,
		Teacher:      req.Teacher,
		Location:     req.Location,
	}
	if err := h.svc.Create(course); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": course})
}

// Get 获取单个课程
func (h *CourseHandler) Get(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	course, err := h.svc.GetByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": course})
}

// ListByChild 根据孩子名获取课程列表
func (h *CourseHandler) ListByChild(c *gin.Context) {
	childName := c.Query("child_name")
	if childName == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "child_name is required"})
		return
	}
	courses, err := h.svc.GetByChild(childName)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": courses})
}

// AddHours 增加课时
func (h *CourseHandler) AddHours(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	var req struct {
		AddAmount       float64 `binding:"required,gt=0"`
		TransType       string  `binding:"required,oneof=add gift"`
		PaidAmount      float64
		Note            string
		TransactionDate string
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := h.svc.AddHours(uint(id), req.AddAmount, req.TransType, req.PaidAmount, req.Note, req.TransactionDate); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	// 返回更新后的课程信息
	course, _ := h.svc.GetByID(uint(id))
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": course})
}

// ConsumeHours 消耗课时
func (h *CourseHandler) ConsumeHours(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	var req struct {
		ConsumeAmount   float64 `binding:"required,gt=0"`
		Note            string
		TransactionDate string
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := h.svc.ConsumeHours(uint(id), req.ConsumeAmount, req.Note, req.TransactionDate); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	course, _ := h.svc.GetByID(uint(id))
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": course})
}

// GetTransactions 获取交易流水
func (h *CourseHandler) GetTransactions(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	txs, err := h.svc.GetTransactions(uint(id))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": txs})
}

// Delete 删除课程
func (h *CourseHandler) Delete(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	if err := h.svc.Delete(uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "deleted"})
}

// Update 更新课程信息
func (h *CourseHandler) Update(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	var req struct {
		CourseName   string
		TotalHours   float64
		PricePerHour float64
		TotalPrice   float64
		Teacher      string
		Location     string
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	course, err := h.svc.GetByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	if req.CourseName != "" {
		course.CourseName = req.CourseName
	}
	if req.TotalHours > 0 {
		// 更新总课时时，注意剩余课时需要同步调整？一般不建议直接改总课时，可以留空或实现复杂逻辑
		// 此处简单处理：只更新其他字段
	}
	if req.PricePerHour > 0 {
		course.PricePerHour = req.PricePerHour
	}
	if req.TotalPrice > 0 {
		course.TotalPrice = req.TotalPrice
	}
	if req.Teacher != "" {
		course.Teacher = req.Teacher
	}
	if req.Location != "" {
		course.Location = req.Location
	}
	if err := h.svc.Update(course); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": course})
}

// Restore 恢复已删除的课程
func (h *CourseHandler) Restore(c *gin.Context) {
    idStr := c.Param("id")
    id, err := strconv.Atoi(idStr)
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
        return
    }

    // 使用 Unscoped 查找包括已删除的记录
    var course model.Course
    if err := h.svc.repo.db.Unscoped().First(&course, id).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "课程不存在"})
        return
    }

    if course.DeletedAt == nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "课程未被删除"})
        return
    }

    // 恢复：将 DeletedAt 置为 nil
    if err := h.svc.repo.db.Unscoped().Model(&course).Update("deleted_at", nil).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }

    c.JSON(http.StatusOK, gin.H{"code": 0, "message": "恢复成功"})
}

// ForceDelete 永久删除课程（物理删除）
func (h *CourseHandler) ForceDelete(c *gin.Context) {
    idStr := c.Param("id")
    id, err := strconv.Atoi(idStr)
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
        return
    }

    // Unscoped 执行真实删除
    if err := h.svc.repo.db.Unscoped().Delete(&model.Course{}, id).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }

    c.JSON(http.StatusOK, gin.H{"code": 0, "message": "已永久删除"})
}
