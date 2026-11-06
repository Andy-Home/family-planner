package handler

import (
	"net/http"
	"strconv"

	"family-planner/backend/internal/dto"
	"family-planner/backend/internal/service"
	"family-planner/backend/internal/util"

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
	var req dto.CategoryReq
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	cat, err := h.svc.CreateCategory(familyID, req)
	if err != nil {
		util.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	util.Success(c, cat)
}

func (h *TodoHandler) ListCategories(c *gin.Context) {
	familyID := c.GetUint("family_id")
	cats, err := h.svc.ListCategories(familyID)
	if err != nil {
		util.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	util.Success(c, cats)
}

func (h *TodoHandler) UpdateCategory(c *gin.Context) {
	familyID := c.GetUint("family_id")
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		util.Error(c, http.StatusBadRequest, "invalid id")
		return
	}
	var req dto.CategoryReq
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.svc.UpdateCategory(familyID, uint(id), req); err != nil {
		util.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	util.SuccessMsg(c, "更新成功")
}

func (h *TodoHandler) DeleteCategory(c *gin.Context) {
	familyID := c.GetUint("family_id")
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		util.Error(c, http.StatusBadRequest, "invalid id")
		return
	}
	if err := h.svc.DeleteCategory(familyID, uint(id)); err != nil {
		util.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	util.SuccessMsg(c, "删除成功")
}

// ============ 标签 ============

func (h *TodoHandler) CreateTag(c *gin.Context) {
	familyID := c.GetUint("family_id")
	var req dto.TagReq
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	tag, err := h.svc.CreateTag(familyID, req.Name, req.Color)
	if err != nil {
		util.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	util.Success(c, tag)
}

func (h *TodoHandler) UpdateTag(c *gin.Context) {
	familyID := c.GetUint("family_id")
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		util.Error(c, http.StatusBadRequest, "invalid id")
		return
	}
	var req dto.TagReq
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	tag, err := h.svc.UpdateTag(familyID, uint(id), req.Name, req.Color)
	if err != nil {
		util.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	util.Success(c, tag)
}

func (h *TodoHandler) ListTags(c *gin.Context) {
	familyID := c.GetUint("family_id")
	tags, err := h.svc.ListTags(familyID)
	if err != nil {
		util.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	util.Success(c, tags)
}

func (h *TodoHandler) DeleteTag(c *gin.Context) {
	familyID := c.GetUint("family_id")
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		util.Error(c, http.StatusBadRequest, "invalid id")
		return
	}
	if err := h.svc.DeleteTag(familyID, uint(id)); err != nil {
		util.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	util.SuccessMsg(c, "删除成功")
}

// ============ TODO ============

func (h *TodoHandler) CreateTodo(c *gin.Context) {
	familyID := c.GetUint("family_id")
	userID := c.GetUint("user_id")
	var req dto.CreateTodoReq
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	todo, err := h.svc.CreateTodo(familyID, userID, req)
	if err != nil {
		util.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	util.Success(c, todo)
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
		util.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	util.Success(c, list)
}

func (h *TodoHandler) GetTodo(c *gin.Context) {
	familyID := c.GetUint("family_id")
	userID := c.GetUint("user_id")
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		util.Error(c, http.StatusBadRequest, "invalid id")
		return
	}
	todo, err := h.svc.GetTodo(familyID, userID, uint(id))
	if err != nil {
		util.Error(c, http.StatusNotFound, err.Error())
		return
	}
	util.Success(c, todo)
}

func (h *TodoHandler) UpdateTodo(c *gin.Context) {
	familyID := c.GetUint("family_id")
	userID := c.GetUint("user_id")
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		util.Error(c, http.StatusBadRequest, "invalid id")
		return
	}
	var req dto.UpdateTodoReq
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.svc.UpdateTodo(familyID, userID, uint(id), req); err != nil {
		util.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	util.SuccessMsg(c, "更新成功")
}

func (h *TodoHandler) DeleteTodo(c *gin.Context) {
	familyID := c.GetUint("family_id")
	userID := c.GetUint("user_id")
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		util.Error(c, http.StatusBadRequest, "invalid id")
		return
	}
	if err := h.svc.DeleteTodo(familyID, userID, uint(id)); err != nil {
		util.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	util.SuccessMsg(c, "删除成功")
}

func (h *TodoHandler) CompleteTodo(c *gin.Context) {
	familyID := c.GetUint("family_id")
	userID := c.GetUint("user_id")
	id, _ := strconv.Atoi(c.Param("id"))

	var req dto.CompleteTodoReq
	_ = c.ShouldBindJSON(&req) // 允许空 Body

	// 统一调用
	if err := h.svc.CompleteTodo(familyID, userID, uint(id), req); err != nil {
		util.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	util.SuccessMsg(c, "已完成")
}

func (h *TodoHandler) UncompleteTodo(c *gin.Context) {
	familyID := c.GetUint("family_id")
	userID := c.GetUint("user_id")
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		util.Error(c, http.StatusBadRequest, "invalid id")
		return
	}
	if err := h.svc.UncompleteTodo(familyID, userID, uint(id)); err != nil {
		util.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	util.SuccessMsg(c, "已取消完成")
}

func (h *TodoHandler) AbandonTodo(c *gin.Context) {
	familyID := c.GetUint("family_id")
	userID := c.GetUint("user_id")
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		util.Error(c, http.StatusBadRequest, "invalid id")
		return
	}
	if err := h.svc.AbandonTodo(familyID, userID, uint(id), true); err != nil {
		util.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	util.SuccessMsg(c, "已放弃")
}

func (h *TodoHandler) UnabandonTodo(c *gin.Context) {
	familyID := c.GetUint("family_id")
	userID := c.GetUint("user_id")
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		util.Error(c, http.StatusBadRequest, "invalid id")
		return
	}
	if err := h.svc.AbandonTodo(familyID, userID, uint(id), false); err != nil {
		util.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	util.SuccessMsg(c, "已恢复")
}

func (h *TodoHandler) ToggleItem(c *gin.Context) {
	familyID := c.GetUint("family_id")
	userID := c.GetUint("user_id")

	todoID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		util.Error(c, http.StatusBadRequest, "invalid todo id")
		return
	}

	itemID, err := strconv.Atoi(c.Param("itemId"))
	if err != nil {
		util.Error(c, http.StatusBadRequest, "invalid item id")
		return
	}

	resp, err := h.svc.ToggleItem(familyID, userID, uint(todoID), uint(itemID))
	if err != nil {
		util.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	util.Success(c, resp)
}

func (h *TodoHandler) UpdateItem(c *gin.Context) {
	familyID := c.GetUint("family_id")
	userID := c.GetUint("user_id")
	todoID, _ := strconv.Atoi(c.Param("id"))
	itemID, _ := strconv.Atoi(c.Param("itemId"))

	var req dto.UpdateItemReq
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	if err := h.svc.UpdateItem(familyID, userID, uint(todoID), uint(itemID), req.Title, req.Metadata); err != nil {
		util.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	util.SuccessMsg(c, "更新成功")
}

func (h *TodoHandler) WorkoutCompletePreview(c *gin.Context) {
	familyID := c.GetUint("family_id")
	id, _ := strconv.Atoi(c.Param("id"))

	resp, err := h.svc.GetWorkoutCompletePreview(familyID, uint(id))
	if err != nil {
		util.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	util.Success(c, resp)
}

// ============ 模板 ============

func (h *TodoHandler) CreateTemplate(c *gin.Context) {
	familyID := c.GetUint("family_id")
	userID := c.GetUint("user_id")
	var req dto.CreateTemplateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	tpl, todo, err := h.svc.CreateTemplate(familyID, userID, req)
	if err != nil {
		util.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	util.Success(c, gin.H{"Template": tpl, "Todo": todo})
}

func (h *TodoHandler) ListTemplates(c *gin.Context) {
	familyID := c.GetUint("family_id")
	list, err := h.svc.ListTemplates(familyID)
	if err != nil {
		util.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	util.Success(c, list)
}

func (h *TodoHandler) UpdateTemplate(c *gin.Context) {
	familyID := c.GetUint("family_id")
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		util.Error(c, http.StatusBadRequest, "invalid id")
		return
	}
	var req dto.UpdateTemplateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.svc.UpdateTemplate(familyID, uint(id), req); err != nil {
		util.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	util.SuccessMsg(c, "更新成功")
}

func (h *TodoHandler) DeleteTemplate(c *gin.Context) {
	familyID := c.GetUint("family_id")
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		util.Error(c, http.StatusBadRequest, "invalid id")
		return
	}
	if err := h.svc.DeleteTemplate(familyID, uint(id)); err != nil {
		util.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	util.SuccessMsg(c, "删除成功")
}

// ============ 附件 ============

func (h *TodoHandler) UploadAttachment(c *gin.Context) {
	familyID := c.GetUint("family_id")
	userID := c.GetUint("user_id")
	todoID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		util.Error(c, http.StatusBadRequest, "invalid id")
		return
	}
	fileHeader, err := c.FormFile("file")
	if err != nil {
		util.Error(c, http.StatusBadRequest, "请选择文件")
		return
	}
	result, err := h.svc.UploadAttachment(familyID, userID, uint(todoID), fileHeader, h.uploadDir)
	if err != nil {
		util.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	util.Success(c, result)
}

func (h *TodoHandler) ListAttachments(c *gin.Context) {
	familyID := c.GetUint("family_id")
	userID := c.GetUint("user_id")
	todoID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		util.Error(c, http.StatusBadRequest, "invalid id")
		return
	}
	list, err := h.svc.ListAttachments(familyID, userID, uint(todoID))
	if err != nil {
		util.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	util.Success(c, list)
}

func (h *TodoHandler) DownloadAttachment(c *gin.Context) {
	familyID := c.GetUint("family_id")
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		util.Error(c, http.StatusBadRequest, "invalid id")
		return
	}
	att, err := h.svc.GetAttachment(familyID, uint(id))
	if err != nil {
		util.Error(c, http.StatusNotFound, "附件不存在")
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
		util.Error(c, http.StatusBadRequest, "invalid id")
		return
	}
	if err := h.svc.DeleteAttachment(familyID, userID, uint(id), h.uploadDir); err != nil {
		util.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	util.SuccessMsg(c, "删除成功")
}

func (h *TodoHandler) ReorderAttachments(c *gin.Context) {
	familyID := c.GetUint("family_id")
	userID := c.GetUint("user_id")
	todoID, _ := strconv.Atoi(c.Param("id"))

	var req dto.ReorderAttachmentsReq
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	if err := h.svc.ReorderAttachments(familyID, userID, uint(todoID), req.AttachmentIDs); err != nil {
		util.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	util.SuccessMsg(c, "排序已更新")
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
