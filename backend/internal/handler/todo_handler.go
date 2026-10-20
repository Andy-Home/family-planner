package handler

import (
	"net/http"
	"strconv"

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

func (h *TodoHandler) CreateCategory(c *gin.Context) {
	familyID := c.GetUint("family_id")
	var req service.CategoryReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	cat, err := h.svc.CreateCategory(familyID, req)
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
	var req service.CategoryReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := h.svc.UpdateCategory(familyID, uint(id), req); err != nil {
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

func (h *TodoHandler) CreateTag(c *gin.Context) {
	familyID := c.GetUint("family_id")
	var req service.TagReq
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

func (h *TodoHandler) UpdateTag(c *gin.Context) {
	familyID := c.GetUint("family_id")
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	var req service.TagReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	tag, err := h.svc.UpdateTag(familyID, uint(id), req.Name, req.Color)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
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

func (h *TodoHandler) CreateTodo(c *gin.Context) {
	familyID := c.GetUint("family_id")
	userID := c.GetUint("user_id")
	var req service.CreateTodoReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	todo, err := h.svc.CreateTodo(familyID, userID, req)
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

	list, err := h.svc.ListTodos(familyID, userID, TodoFilterFromQuery(
		status, view, uint(categoryID), uint(tagID), uint(assigneeID),
		c.Query("start_date"), c.Query("end_date"),
	))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": list})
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

func (h *TodoHandler) UpdateTodo(c *gin.Context) {
	familyID := c.GetUint("family_id")
	userID := c.GetUint("user_id")
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	var req service.UpdateTodoReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := h.svc.UpdateTodo(familyID, userID, uint(id), req); err != nil {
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

type UpdateItemReq struct {
	Title    string `json:"Title"`
	Metadata string `json:"Metadata"`
}

// ToggleItem 切换子任务完成状态
func (h *TodoHandler) ToggleItem(c *gin.Context) {
	familyID := c.GetUint("family_id")
	userID := c.GetUint("user_id")

	todoID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid todo id"})
		return
	}

	itemID, err := strconv.Atoi(c.Param("itemId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid item id"})
		return
	}

	if err := h.svc.ToggleItem(familyID, userID, uint(todoID), uint(itemID)); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "更新成功"})
}

func (h *TodoHandler) UpdateItem(c *gin.Context) {
	familyID := c.GetUint("family_id")
	userID := c.GetUint("user_id")
	todoID, _ := strconv.Atoi(c.Param("id"))
	itemID, _ := strconv.Atoi(c.Param("itemId"))

	var req UpdateItemReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.svc.UpdateItem(familyID, userID, uint(todoID), uint(itemID), req.Title, req.Metadata); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "更新成功"})
}

// ============ 模板 ============

func (h *TodoHandler) CreateTemplate(c *gin.Context) {
	familyID := c.GetUint("family_id")
	userID := c.GetUint("user_id")
	var req service.CreateTemplateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	tpl, todo, err := h.svc.CreateTemplate(familyID, userID, req)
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

func (h *TodoHandler) UpdateTemplate(c *gin.Context) {
	familyID := c.GetUint("family_id")
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	var req service.UpdateTemplateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := h.svc.UpdateTemplate(familyID, uint(id), req); err != nil {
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
	absPath := h.uploadDir + "/" + att.FilePath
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

func TodoFilterFromQuery(status, view string, categoryID, tagID, assigneeID uint, startDate, endDate string) service.TodoFilter {
	return service.TodoFilter{
		Status:     status,
		View:       view,
		CategoryID: categoryID,
		TagID:      tagID,
		AssigneeID: assigneeID,
		StartDate:  startDate,
		EndDate:    endDate,
	}
}
