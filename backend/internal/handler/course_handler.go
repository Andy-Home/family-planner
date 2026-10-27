package handler

import (
	"net/http"
	"strconv"

	"family-planner/backend/internal/dto"
	"family-planner/backend/internal/service"
	"family-planner/backend/internal/util"

	"github.com/gin-gonic/gin"
)

type CourseHandler struct{ svc *service.CourseService }

func NewCourseHandler(svc *service.CourseService) *CourseHandler {
	return &CourseHandler{svc: svc}
}

// ============ 课程 ============

func (h *CourseHandler) Create(c *gin.Context) {
	familyID := c.GetUint("family_id")
	var req dto.CreateCourseReq
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	// 推荐做法：Service 层接受 DTO，由 Service 组装 Model
	// 如果暂不修改 Service，这里先将 DTO 组装为 Model，但绝不直接 Bind Model
	courses, err := h.svc.Create(familyID, dto.CreateCourseReq{
		ChildUserID:  req.ChildUserID,
		CourseName:   req.CourseName,
		TotalHours:   req.TotalHours,
		PricePerHour: req.PricePerHour,
		TotalPrice:   req.TotalPrice,
		Teacher:      req.Teacher,
		Location:     req.Location,
	})
	if err != nil {
		util.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	util.Success(c, courses)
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
	courseType := c.Query("type")

	courses, err := h.svc.ListWithFilter(familyID, childUserID, remainingFilter, courseType)
	if err != nil {
		util.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	util.Success(c, courses)
}

func (h *CourseHandler) ListByFamily(c *gin.Context) {
	familyID := c.GetUint("family_id")
	courses, err := h.svc.ListByFamily(familyID)
	if err != nil {
		util.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	util.Success(c, courses)
}

func (h *CourseHandler) Get(c *gin.Context) {
	familyID := c.GetUint("family_id")
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		util.Error(c, http.StatusBadRequest, "invalid id")
		return
	}
	course, err := h.svc.GetByID(familyID, uint(id))
	if err != nil {
		util.Error(c, http.StatusNotFound, "课程不存在")
		return
	}
	util.Success(c, course)
}

func (h *CourseHandler) Update(c *gin.Context) {
	familyID := c.GetUint("family_id")
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		util.Error(c, http.StatusBadRequest, "invalid id")
		return
	}

	var req dto.UpdateCourseReq
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	if err := h.svc.Update(familyID, uint(id), dto.UpdateCourseReq{
		CourseName:  req.CourseName,
		Teacher:     req.Teacher,
		Location:    req.Location,
		PeriodStart: req.PeriodStart,
		PeriodEnd:   req.PeriodEnd,
	}); err != nil {
		util.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	util.SuccessMsg(c, "更新成功")
}

func (h *CourseHandler) Delete(c *gin.Context) {
	familyID := c.GetUint("family_id")
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		util.Error(c, http.StatusBadRequest, "invalid id")
		return
	}
	if err := h.svc.Delete(familyID, uint(id)); err != nil {
		util.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	util.SuccessMsg(c, "删除成功")
}

func (h *CourseHandler) Restore(c *gin.Context) {
	familyID := c.GetUint("family_id")
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		util.Error(c, http.StatusBadRequest, "invalid id")
		return
	}
	if err := h.svc.RestoreCourse(familyID, uint(id)); err != nil {
		util.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	util.SuccessMsg(c, "恢复成功")
}

func (h *CourseHandler) ForceDelete(c *gin.Context) {
	familyID := c.GetUint("family_id")
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		util.Error(c, http.StatusBadRequest, "invalid id")
		return
	}
	if err := h.svc.ForceDeleteCourse(familyID, uint(id)); err != nil {
		util.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	util.SuccessMsg(c, "已永久删除")
}

func (h *CourseHandler) BatchCreate(c *gin.Context) {
	familyID := c.GetUint("family_id")
	var req dto.BatchCreateCourseReq
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	courses, err := h.svc.BatchCreate(familyID, dto.BatchCreateCourseReq{
		ChildUserIDs: req.ChildUserIDs,
		CourseName:   req.CourseName,
		CourseType:   req.CourseType,
		TotalHours:   req.TotalHours,
		TotalPrice:   req.TotalPrice,
		PricePerHour: req.PricePerHour,
		PeriodStart:  req.PeriodStart,
		PeriodEnd:    req.PeriodEnd,
		Teacher:      req.Teacher,
		Location:     req.Location,
	})
	if err != nil {
		util.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	util.Success(c, courses)
}

// ============ 课时操作 ============

func (h *CourseHandler) AddHours(c *gin.Context) {
	familyID := c.GetUint("family_id")
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		util.Error(c, http.StatusBadRequest, "invalid id")
		return
	}
	var req dto.AddHoursReq
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.svc.AddHours(familyID, uint(id), req.AddAmount, req.TransType, req.PaidAmount, req.Note, req.TransactionDate); err != nil {
		util.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	util.SuccessMsg(c, "增加成功")
}

func (h *CourseHandler) ConsumeHours(c *gin.Context) {
	familyID := c.GetUint("family_id")
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		util.Error(c, http.StatusBadRequest, "invalid id")
		return
	}
	var req dto.ConsumeReq
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.svc.ConsumeHours(familyID, uint(id), req.ConsumeAmount, req.Note, req.TransactionDate); err != nil {
		util.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	util.SuccessMsg(c, "消耗成功")
}

// ============ 交易记录 ============

func (h *CourseHandler) GetTransactions(c *gin.Context) {
	familyID := c.GetUint("family_id")
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		util.Error(c, http.StatusBadRequest, "invalid id")
		return
	}
	txs, err := h.svc.GetTransactions(familyID, uint(id))
	if err != nil {
		util.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	util.Success(c, txs)
}

func (h *CourseHandler) UpdateTransaction(c *gin.Context) {
	familyID := c.GetUint("family_id")
	courseID, err1 := strconv.Atoi(c.Param("id"))
	txID, err2 := strconv.Atoi(c.Param("txId"))
	if err1 != nil || err2 != nil {
		util.Error(c, http.StatusBadRequest, "invalid id")
		return
	}
	var req dto.UpdateTransactionReq
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	t, err := util.ParseDateTime(req.TransactionDate)
	if err != nil {
		util.Error(c, http.StatusBadRequest, "invalid date")
		return
	}
	if err := h.svc.UpdateTransaction(familyID, uint(courseID), uint(txID), req.ChangeAmount, req.TransactionType, t, req.Note, req.PaidAmount); err != nil {
		util.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	util.SuccessMsg(c, "更新成功")
}

func (h *CourseHandler) DeleteTransaction(c *gin.Context) {
	familyID := c.GetUint("family_id")
	courseID, err1 := strconv.Atoi(c.Param("id"))
	txID, err2 := strconv.Atoi(c.Param("txId"))
	if err1 != nil || err2 != nil {
		util.Error(c, http.StatusBadRequest, "invalid id")
		return
	}
	if err := h.svc.DeleteTransaction(familyID, uint(courseID), uint(txID)); err != nil {
		util.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	util.SuccessMsg(c, "删除成功")
}

func (h *CourseHandler) RestoreTransaction(c *gin.Context) {
	familyID := c.GetUint("family_id")
	courseID, err1 := strconv.Atoi(c.Param("id"))
	txID, err2 := strconv.Atoi(c.Param("txId"))
	if err1 != nil || err2 != nil {
		util.Error(c, http.StatusBadRequest, "invalid id")
		return
	}
	if err := h.svc.RestoreTransaction(familyID, uint(courseID), uint(txID)); err != nil {
		util.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	util.SuccessMsg(c, "恢复成功")
}

// ============ 周期卡打卡 ============
func (h *CourseHandler) CheckIn(c *gin.Context) {
	familyID := c.GetUint("family_id")
	userID := c.GetUint("user_id")
	courseID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		util.Error(c, http.StatusBadRequest, "invalid id")
		return
	}

	var req dto.CheckInReq
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	// 直接传 req，不再做时间解析
	visit, err := h.svc.CheckIn(familyID, userID, uint(courseID), req)
	if err != nil {
		util.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	util.Success(c, visit)
}

func (h *CourseHandler) ListVisits(c *gin.Context) {
	familyID := c.GetUint("family_id")
	courseID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		util.Error(c, http.StatusBadRequest, "invalid id")
		return
	}
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "100"))
	list, err := h.svc.ListVisits(familyID, uint(courseID), limit)
	if err != nil {
		util.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	util.Success(c, list)
}

func (h *CourseHandler) DeleteVisit(c *gin.Context) {
	familyID := c.GetUint("family_id")
	courseID, err1 := strconv.Atoi(c.Param("id"))
	visitID, err2 := strconv.Atoi(c.Param("visitId"))
	if err1 != nil || err2 != nil {
		util.Error(c, http.StatusBadRequest, "invalid id")
		return
	}
	if err := h.svc.DeleteVisit(familyID, uint(courseID), uint(visitID)); err != nil {
		util.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	util.SuccessMsg(c, "已取消打卡")
}

func (h *CourseHandler) GetVisitStats(c *gin.Context) {
	familyID := c.GetUint("family_id")
	courseID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		util.Error(c, http.StatusBadRequest, "invalid id")
		return
	}
	stats, err := h.svc.GetVisitStats(familyID, uint(courseID))
	if err != nil {
		util.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	util.Success(c, stats)
}
