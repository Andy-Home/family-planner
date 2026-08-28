package handler

import (
    "net/http"
    "strconv"
    "family-planner/backend/internal/service"
    "github.com/gin-gonic/gin"
)

type ChildHandler struct {
    svc *service.ChildService
}

func NewChildHandler(svc *service.ChildService) *ChildHandler {
    return &ChildHandler{svc: svc}
}

type CreateChildReq struct {
    Name string `json:"Name" binding:"required"`
}

// Create 创建孩子
func (h *ChildHandler) Create(c *gin.Context) {
    var req CreateChildReq
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    child, err := h.svc.CreateChild(req.Name)
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    c.JSON(http.StatusOK, gin.H{"code": 0, "data": child})
}

// List 获取所有孩子
func (h *ChildHandler) List(c *gin.Context) {
    children, err := h.svc.GetAllChildren()
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    c.JSON(http.StatusOK, gin.H{"code": 0, "data": children})
}

// Delete 删除孩子
func (h *ChildHandler) Delete(c *gin.Context) {
    idStr := c.Param("id")
    id, err := strconv.Atoi(idStr)
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
        return
    }
    if err := h.svc.DeleteChild(uint(id)); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    c.JSON(http.StatusOK, gin.H{"code": 0, "message": "deleted"})
}