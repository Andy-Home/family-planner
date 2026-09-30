package handler

import (
	"net/http"
	"strconv"

	"family-planner/backend/internal/service"

	"github.com/gin-gonic/gin"
)

type ChildHandler struct{ svc *service.ChildService }

func NewChildHandler(svc *service.ChildService) *ChildHandler {
	return &ChildHandler{svc: svc}
}

type CreateChildReq struct {
	Name string `json:"Name" binding:"required"`
}

func (h *ChildHandler) Create(c *gin.Context) {
	familyID := c.GetUint("family_id")
	var req CreateChildReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	child, err := h.svc.CreateChild(familyID, req.Name)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": child})
}

func (h *ChildHandler) List(c *gin.Context) {
	familyID := c.GetUint("family_id")
	children, err := h.svc.GetAllChildren(familyID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": children})
}

func (h *ChildHandler) Delete(c *gin.Context) {
	familyID := c.GetUint("family_id")
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	if err := h.svc.DeleteChild(familyID, uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "deleted"})
}
