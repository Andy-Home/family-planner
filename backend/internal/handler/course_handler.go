package handler

import (
	"net/http"
	"strconv"
	"time"

	"family-planner/backend/internal/model"
	"family-planner/backend/internal/service"

	"github.com/gin-gonic/gin"
)

type CourseHandler struct{ svc *service.CourseService }

func NewCourseHandler(svc *service.CourseService) *CourseHandler {
	return &CourseHandler{svc: svc}
}

type CreateCourseReq struct {
	ChildUserID  uint    `json:"ChildUserID" binding:"required"`
	CourseName   string  `json:"CourseName" binding:"required"`
	TotalHours   float64 `json:"TotalHours" binding:"required"`
	PricePerHour float64 `json:"PricePerHour"`
	TotalPrice   float64 `json:"TotalPrice"`
	Teacher      string  `json:"Teacher"`
	Location     string  `json:"Location"`
}

func (h *CourseHandler) Create(c *gin.Context) {
	familyID := c.GetUint("family_id")
	var req CreateCourseReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	course := &model.Course{
		ChildUserID:  req.ChildUserID,
		CourseName:   req.CourseName,
		TotalHours:   req.TotalHours,
		PricePerHour: req.PricePerHour,
		TotalPrice:   req.TotalPrice,
		Teacher:      req.Teacher,
		Location:     req.Location,
	}
	if err := h.svc.Create(familyID, course); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": course})
}

func (h *CourseHandler) List(c *gin.Context) {
	familyID := c.GetUint("family_id")

	var childUserID uint
	if s := c.Query("child_user_id"); s != "" {
		if id, err := strconv.Atoi(s); err == nil {
			childUserID = uint(id)
		}
	}
	remainingFilter := c.Query("remaining")
	courseType := c.Query("type") // hourly / period / all

	courses, err := h.svc.ListWithFilter(familyID, childUserID, remainingFilter, courseType)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": courses})
}

// ListByFamily 全部课程（待确认页用）
func (h *CourseHandler) ListByFamily(c *gin.Context) {
	familyID := c.GetUint("family_id")
	courses, err := h.svc.ListByFamily(familyID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": courses})
}

func (h *CourseHandler) Get(c *gin.Context) {
	familyID := c.GetUint("family_id")
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	course, err := h.svc.GetByID(familyID, uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "课程不存在"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": course})
}

func (h *CourseHandler) Update(c *gin.Context) {
	familyID := c.GetUint("family_id")
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	var course model.Course
	if err := c.ShouldBindJSON(&course); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	course.ID = uint(id)
	if err := h.svc.Update(familyID, &course); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": course})
}

func (h *CourseHandler) Delete(c *gin.Context) {
	familyID := c.GetUint("family_id")
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	if err := h.svc.Delete(familyID, uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "删除成功"})
}

func (h *CourseHandler) Restore(c *gin.Context) {
	familyID := c.GetUint("family_id")
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	if err := h.svc.RestoreCourse(familyID, uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "恢复成功"})
}

func (h *CourseHandler) ForceDelete(c *gin.Context) {
	familyID := c.GetUint("family_id")
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	if err := h.svc.ForceDeleteCourse(familyID, uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "已永久删除"})
}

type AddHoursReq struct {
	AddAmount       float64 `json:"AddAmount" binding:"required"`
	TransType       string  `json:"TransType" binding:"required"`
	PaidAmount      float64 `json:"PaidAmount"`
	Note            string  `json:"Note"`
	TransactionDate string  `json:"TransactionDate"`
}

func (h *CourseHandler) AddHours(c *gin.Context) {
	familyID := c.GetUint("family_id")
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	var req AddHoursReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := h.svc.AddHours(familyID, uint(id), req.AddAmount, req.TransType, req.PaidAmount, req.Note, req.TransactionDate); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "增加成功"})
}

type ConsumeReq struct {
	ConsumeAmount   float64 `json:"ConsumeAmount" binding:"required"`
	Note            string  `json:"Note"`
	TransactionDate string  `json:"TransactionDate"`
}

func (h *CourseHandler) ConsumeHours(c *gin.Context) {
	familyID := c.GetUint("family_id")
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	var req ConsumeReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := h.svc.ConsumeHours(familyID, uint(id), req.ConsumeAmount, req.Note, req.TransactionDate); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "消耗成功"})
}

func (h *CourseHandler) GetTransactions(c *gin.Context) {
	familyID := c.GetUint("family_id")
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	txs, err := h.svc.GetTransactions(familyID, uint(id))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": txs})
}

type UpdateTransactionReq struct {
	ChangeAmount    float64 `json:"ChangeAmount" binding:"required"`
	TransactionType string  `json:"TransactionType" binding:"required"`
	TransactionDate string  `json:"TransactionDate"`
	Note            string  `json:"Note"`
	PaidAmount      float64 `json:"PaidAmount"`
}

func (h *CourseHandler) UpdateTransaction(c *gin.Context) {
	familyID := c.GetUint("family_id")
	courseID, err1 := strconv.Atoi(c.Param("id"))
	txID, err2 := strconv.Atoi(c.Param("txId"))
	if err1 != nil || err2 != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	var req UpdateTransactionReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	t, err := parseDate(req.TransactionDate)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid date"})
		return
	}
	if err := h.svc.UpdateTransaction(familyID, uint(courseID), uint(txID), req.ChangeAmount, req.TransactionType, t, req.Note, req.PaidAmount); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "更新成功"})
}

func (h *CourseHandler) DeleteTransaction(c *gin.Context) {
	familyID := c.GetUint("family_id")
	courseID, err1 := strconv.Atoi(c.Param("id"))
	txID, err2 := strconv.Atoi(c.Param("txId"))
	if err1 != nil || err2 != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	if err := h.svc.DeleteTransaction(familyID, uint(courseID), uint(txID)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "删除成功"})
}

func (h *CourseHandler) RestoreTransaction(c *gin.Context) {
	familyID := c.GetUint("family_id")
	courseID, err1 := strconv.Atoi(c.Param("id"))
	txID, err2 := strconv.Atoi(c.Param("txId"))
	if err1 != nil || err2 != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	if err := h.svc.RestoreTransaction(familyID, uint(courseID), uint(txID)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "恢复成功"})
}

func parseDate(s string) (time.Time, error) {
	if s == "" {
		return time.Now(), nil
	}
	for _, f := range []string{time.RFC3339, "2006-01-02T15:04", "2006-01-02 15:04", "2006-01-02"} {
		if t, err := time.Parse(f, s); err == nil {
			return t, nil
		}
	}
	return time.Time{}, errInvalidDate
}

var errInvalidDate = &dateError{}

type dateError struct{}

func (e *dateError) Error() string { return "invalid date" }

type BatchCreateCourseReq struct {
	ChildUserIDs []uint     `json:"ChildUserIDs" binding:"required,min=1"`
	CourseName   string     `json:"CourseName" binding:"required"`
	CourseType   string     `json:"CourseType" binding:"required"` // 新增
	TotalHours   float64    `json:"TotalHours"`                    // 去掉 required（周期卡不需要）
	TotalPrice   float64    `json:"TotalPrice"`
	PricePerHour float64    `json:"PricePerHour"`
	PeriodStart  *time.Time `json:"PeriodStart"` // 新增
	PeriodEnd    *time.Time `json:"PeriodEnd"`   // 新增
	Teacher      string     `json:"Teacher"`
	Location     string     `json:"Location"`
}

func (h *CourseHandler) BatchCreate(c *gin.Context) {
	familyID := c.GetUint("family_id")
	var req BatchCreateCourseReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	courses, err := h.svc.BatchCreate(familyID, service.BatchCreateReq{
		ChildUserIDs: req.ChildUserIDs,
		CourseName:   req.CourseName,
		CourseType:   req.CourseType, // 新增
		TotalHours:   req.TotalHours,
		TotalPrice:   req.TotalPrice,
		PricePerHour: req.PricePerHour,
		PeriodStart:  req.PeriodStart, // 新增
		PeriodEnd:    req.PeriodEnd,   // 新增
		Teacher:      req.Teacher,
		Location:     req.Location,
	})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": courses})
}

// ============ 周期卡打卡 ============

type CheckInReq struct {
	VisitDate *time.Time `json:"VisitDate"` // 为空表示今天
	Note      string     `json:"Note"`
}

func (h *CourseHandler) CheckIn(c *gin.Context) {
	familyID := c.GetUint("family_id")
	userID := c.GetUint("user_id")
	courseID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	var req CheckInReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	visitDate := time.Now()
	if req.VisitDate != nil {
		visitDate = *req.VisitDate
	}
	visit, err := h.svc.CheckIn(familyID, userID, uint(courseID), service.CheckInReq{
		VisitDate: visitDate,
		Note:      req.Note,
	})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": visit})
}

func (h *CourseHandler) ListVisits(c *gin.Context) {
	familyID := c.GetUint("family_id")
	courseID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "100"))
	list, err := h.svc.ListVisits(familyID, uint(courseID), limit)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": list})
}

func (h *CourseHandler) DeleteVisit(c *gin.Context) {
	familyID := c.GetUint("family_id")
	courseID, err1 := strconv.Atoi(c.Param("id"))
	visitID, err2 := strconv.Atoi(c.Param("visitId"))
	if err1 != nil || err2 != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	if err := h.svc.DeleteVisit(familyID, uint(courseID), uint(visitID)); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "已取消打卡"})
}

func (h *CourseHandler) GetVisitStats(c *gin.Context) {
	familyID := c.GetUint("family_id")
	courseID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	stats, err := h.svc.GetVisitStats(familyID, uint(courseID))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": stats})
}
