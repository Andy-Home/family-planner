package handler

import (
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"family-planner/backend/internal/repository"
	"family-planner/backend/internal/service"

	"github.com/gin-gonic/gin"
)

type TodoHandler struct {
	svc       *service.TodoService
	uploadDir string
}

func NewTodoHandler(svc *service.TodoService, uploadDir string) *TodoHandler {
	return &TodoHandler{svc: svc, uploadDir: uploadDir}
}

// ============ 分类 ============

type CategoryReq struct {
	Name      string `json:"Name" binding:"required"`
	Color     string `json:"Color"`
	Icon      string `json:"Icon"`
	SortOrder int    `json:"SortOrder"`
}

func (h *TodoHandler) CreateCategory(c *gin.Context) {
	familyID := c.GetUint("family_id")
	var req CategoryReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	cat, err := h.svc.CreateCategory(familyID, service.CategoryReq{
		Name: req.Name, Color: req.Color, Icon: req.Icon, SortOrder: req.SortOrder,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": cat})
}

func (h *TodoHandler) ListCategories(c *gin.Context) {
	familyID := c.GetUint("family_id")
	cats, err := h.svc.ListCategories(familyID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": cats})
}

func (h *TodoHandler) UpdateCategory(c *gin.Context) {
	familyID := c.GetUint("family_id")
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	var req CategoryReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := h.svc.UpdateCategory(familyID, uint(id), service.CategoryReq{
		Name: req.Name, Color: req.Color, Icon: req.Icon, SortOrder: req.SortOrder,
	}); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "更新成功"})
}

func (h *TodoHandler) DeleteCategory(c *gin.Context) {
	familyID := c.GetUint("family_id")
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	if err := h.svc.DeleteCategory(familyID, uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "删除成功"})
}

// ============ 标签 ============

type TagReq struct {
	Name  string `json:"Name" binding:"required"`
	Color string `json:"Color"`
}

func (h *TodoHandler) CreateTag(c *gin.Context) {
	familyID := c.GetUint("family_id")
	var req TagReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	tag, err := h.svc.CreateTag(familyID, req.Name, req.Color)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": tag})
}

func (h *TodoHandler) ListTags(c *gin.Context) {
	familyID := c.GetUint("family_id")
	tags, err := h.svc.ListTags(familyID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": tags})
}

func (h *TodoHandler) DeleteTag(c *gin.Context) {
	familyID := c.GetUint("family_id")
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	if err := h.svc.DeleteTag(familyID, uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "删除成功"})
}

// ============ TODO ============

type CreateTodoReq struct {
	Title               string     `json:"Title" binding:"required"`
	Description         string     `json:"Description"`
	CategoryID          uint       `json:"CategoryID"`
	Priority            int        `json:"Priority"`
	DueDate             *time.Time `json:"DueDate"`
	AssigneeID          uint       `json:"AssigneeID" binding:"required"`
	TagIDs              []uint     `json:"TagIDs"`
	PointsPerCompletion int        `json:"PointsPerCompletion"`
	IsCourseTask        bool       `json:"IsCourseTask"`
	LinkedCourseID      uint       `json:"LinkedCourseID"`
	DefaultNote         string     `json:"DefaultNote"`
}

func (h *TodoHandler) CreateTodo(c *gin.Context) {
	familyID := c.GetUint("family_id")
	userID := c.GetUint("user_id")
	var req CreateTodoReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	todo, err := h.svc.CreateTodo(familyID, userID, service.CreateTodoReq{
		Title:               req.Title,
		Description:         req.Description,
		CategoryID:          req.CategoryID,
		Priority:            req.Priority,
		DueDate:             req.DueDate,
		AssigneeID:          req.AssigneeID,
		TagIDs:              req.TagIDs,
		PointsPerCompletion: req.PointsPerCompletion,
		IsCourseTask:        req.IsCourseTask,
		LinkedCourseID:      req.LinkedCourseID,
		DefaultNote:         req.DefaultNote,
	})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": todo})
}

func (h *TodoHandler) ListTodos(c *gin.Context) {
	familyID := c.GetUint("family_id")
	userID := c.GetUint("user_id")

	status := c.DefaultQuery("status", "all")
	view := c.DefaultQuery("view", "own")
	categoryID, _ := strconv.Atoi(c.Query("category_id"))
	tagID, _ := strconv.Atoi(c.Query("tag_id"))
	assigneeID, _ := strconv.Atoi(c.Query("assignee_id"))

	filter := repository.TodoFilter{
		Status:     status,
		View:       view,
		CategoryID: uint(categoryID),
		TagID:      uint(tagID),
		AssigneeID: uint(assigneeID),
		StartDate:  c.Query("start_date"),
		EndDate:    c.Query("end_date"),
	}
	todos, err := h.svc.ListTodos(familyID, userID, filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": todos})
}

func (h *TodoHandler) GetTodo(c *gin.Context) {
	familyID := c.GetUint("family_id")
	userID := c.GetUint("user_id")
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	todo, err := h.svc.GetTodo(familyID, userID, uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": todo})
}

type UpdateTodoReq struct {
	Title               *string    `json:"Title"`
	Description         *string    `json:"Description"`
	CategoryID          *uint      `json:"CategoryID"`
	Priority            *int       `json:"Priority"`
	DueDate             *time.Time `json:"DueDate"`
	AssigneeID          *uint      `json:"AssigneeID"`
	TagIDs              []uint     `json:"TagIDs"`
	RepeatType          *string    `json:"RepeatType"`
	RepeatInterval      *int       `json:"RepeatInterval"`
	RepeatDaysOfWeek    *string    `json:"RepeatDaysOfWeek"`
	RepeatDaysOfMonth   *string    `json:"RepeatDaysOfMonth"`
	PointsPerCompletion *int       `json:"PointsPerCompletion"`
	IsCourseTask        *bool      `json:"IsCourseTask"`
	LinkedCourseID      *uint      `json:"LinkedCourseID"`
	DefaultNote         *string    `json:"DefaultNote"`
}

func (h *TodoHandler) UpdateTodo(c *gin.Context) {
	familyID := c.GetUint("family_id")
	userID := c.GetUint("user_id")
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	var req UpdateTodoReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := h.svc.UpdateTodo(familyID, userID, uint(id), service.UpdateTodoReq{
		Title:               req.Title,
		Description:         req.Description,
		CategoryID:          req.CategoryID,
		Priority:            req.Priority,
		DueDate:             req.DueDate,
		AssigneeID:          req.AssigneeID,
		TagIDs:              req.TagIDs,
		RepeatType:          req.RepeatType,
		RepeatInterval:      req.RepeatInterval,
		RepeatDaysOfWeek:    req.RepeatDaysOfWeek,
		RepeatDaysOfMonth:   req.RepeatDaysOfMonth,
		PointsPerCompletion: req.PointsPerCompletion, // 如果已有字段也补上
		IsCourseTask:        req.IsCourseTask,        // 新增
		LinkedCourseID:      req.LinkedCourseID,      // 新增
		DefaultNote:         req.DefaultNote,         // 新增
	}); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "更新成功"})
}

func (h *TodoHandler) DeleteTodo(c *gin.Context) {
	familyID := c.GetUint("family_id")
	userID := c.GetUint("user_id")
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	if err := h.svc.DeleteTodo(familyID, userID, uint(id)); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "删除成功"})
}

func (h *TodoHandler) CompleteTodo(c *gin.Context) {
	familyID := c.GetUint("family_id")
	userID := c.GetUint("user_id")
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	if err := h.svc.CompleteTodo(familyID, userID, uint(id), true); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "已完成"})
}

func (h *TodoHandler) UncompleteTodo(c *gin.Context) {
	familyID := c.GetUint("family_id")
	userID := c.GetUint("user_id")
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	if err := h.svc.CompleteTodo(familyID, userID, uint(id), false); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "已取消完成"})
}

func (h *TodoHandler) AbandonTodo(c *gin.Context) {
	familyID := c.GetUint("family_id")
	userID := c.GetUint("user_id")
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	if err := h.svc.AbandonTodo(familyID, userID, uint(id), true); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "已放弃"})
}

func (h *TodoHandler) UnabandonTodo(c *gin.Context) {
	familyID := c.GetUint("family_id")
	userID := c.GetUint("user_id")
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	if err := h.svc.AbandonTodo(familyID, userID, uint(id), false); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "已恢复"})
}

// ============ 模板 ============

type CreateTemplateReq struct {
	Title               string     `json:"Title" binding:"required"`
	Description         string     `json:"Description"`
	CategoryID          uint       `json:"CategoryID"`
	Priority            int        `json:"Priority"`
	AssigneeID          uint       `json:"AssigneeID" binding:"required"`
	TagIDs              []uint     `json:"TagIDs"`
	RepeatType          string     `json:"RepeatType" binding:"required"`
	RepeatInterval      int        `json:"RepeatInterval"`
	RepeatDaysOfWeek    string     `json:"RepeatDaysOfWeek"`
	RepeatDaysOfMonth   string     `json:"RepeatDaysOfMonth"`
	StartDate           *time.Time `json:"StartDate"`
	PointsPerCompletion int        `json:"PointsPerCompletion"`
	IsCourseTask        bool       `json:"IsCourseTask"`
	LinkedCourseID      uint       `json:"LinkedCourseID"`
	DefaultNote         string     `json:"DefaultNote"`
}

func (h *TodoHandler) CreateTemplate(c *gin.Context) {
	familyID := c.GetUint("family_id")
	userID := c.GetUint("user_id")
	var req CreateTemplateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	tpl, todo, err := h.svc.CreateTemplate(familyID, userID, service.CreateTemplateReq{
		Title:               req.Title,
		Description:         req.Description,
		CategoryID:          req.CategoryID,
		Priority:            req.Priority,
		AssigneeID:          req.AssigneeID,
		TagIDs:              req.TagIDs,
		RepeatType:          req.RepeatType,
		RepeatInterval:      req.RepeatInterval,
		RepeatDaysOfWeek:    req.RepeatDaysOfWeek,
		RepeatDaysOfMonth:   req.RepeatDaysOfMonth,
		StartDate:           req.StartDate,
		PointsPerCompletion: req.PointsPerCompletion,
		IsCourseTask:        req.IsCourseTask,
		LinkedCourseID:      req.LinkedCourseID,
		DefaultNote:         req.DefaultNote,
	})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": gin.H{"Template": tpl, "Todo": todo}})
}

func (h *TodoHandler) ListTemplates(c *gin.Context) {
	familyID := c.GetUint("family_id")
	list, err := h.svc.ListTemplates(familyID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": list})
}

type UpdateTemplateReq struct {
	Title               *string `json:"Title"`
	Description         *string `json:"Description"`
	CategoryID          *uint   `json:"CategoryID"`
	Priority            *int    `json:"Priority"`
	AssigneeID          *uint   `json:"AssigneeID"`
	TagIDs              []uint  `json:"TagIDs"`
	RepeatType          *string `json:"RepeatType"`
	RepeatInterval      *int    `json:"RepeatInterval"`
	Active              *bool   `json:"Active"`
	PointsPerCompletion *int    `json:"PointsPerCompletion"`
	IsCourseTask        *bool   `json:"IsCourseTask"`
	LinkedCourseID      *uint   `json:"LinkedCourseID"`
	DefaultNote         *string `json:"DefaultNote"`
}

func (h *TodoHandler) UpdateTemplate(c *gin.Context) {
	familyID := c.GetUint("family_id")
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	var req UpdateTemplateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := h.svc.UpdateTemplate(familyID, uint(id), service.UpdateTemplateReq{
		Title:               req.Title,
		Description:         req.Description,
		CategoryID:          req.CategoryID,
		Priority:            req.Priority,
		AssigneeID:          req.AssigneeID,
		TagIDs:              req.TagIDs,
		RepeatType:          req.RepeatType,
		RepeatInterval:      req.RepeatInterval,
		Active:              req.Active,
		IsCourseTask:        req.IsCourseTask,
		LinkedCourseID:      req.LinkedCourseID,
		DefaultNote:         req.DefaultNote,
		PointsPerCompletion: req.PointsPerCompletion,
	}); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "更新成功"})
}

func (h *TodoHandler) DeleteTemplate(c *gin.Context) {
	familyID := c.GetUint("family_id")
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	if err := h.svc.DeleteTemplate(familyID, uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "删除成功"})
}

// ============ 附件 ============

func (h *TodoHandler) UploadAttachment(c *gin.Context) {
	familyID := c.GetUint("family_id")
	userID := c.GetUint("user_id")
	todoID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	fileHeader, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请选择文件"})
		return
	}
	result, err := h.svc.UploadAttachment(familyID, userID, uint(todoID), fileHeader, h.uploadDir)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": result})
}

func (h *TodoHandler) ListAttachments(c *gin.Context) {
	familyID := c.GetUint("family_id")
	userID := c.GetUint("user_id")
	todoID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	list, err := h.svc.ListAttachments(familyID, userID, uint(todoID))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": list})
}

func (h *TodoHandler) DownloadAttachment(c *gin.Context) {
	familyID := c.GetUint("family_id")
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	att, err := h.svc.GetAttachment(familyID, uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "附件不存在"})
		return
	}
	absPath := filepath.Join(h.uploadDir, att.FilePath)
	if _, err := os.Stat(absPath); os.IsNotExist(err) {
		c.JSON(http.StatusNotFound, gin.H{"error": "文件已丢失"})
		return
	}
	c.Header("Content-Type", att.MimeType)
	c.FileAttachment(absPath, att.FileName)
}

func (h *TodoHandler) DeleteAttachment(c *gin.Context) {
	familyID := c.GetUint("family_id")
	userID := c.GetUint("user_id")
	id, err := strconv.Atoi(c.Param("aid"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	if err := h.svc.DeleteAttachment(familyID, userID, uint(id), h.uploadDir); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "删除成功"})
}
