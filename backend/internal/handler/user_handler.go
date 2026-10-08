package handler

import (
	"net/http"
	"strconv"

	"family-planner/backend/internal/service"

	"github.com/gin-gonic/gin"
)

type UserHandler struct{ svc *service.UserService }

func NewUserHandler(svc *service.UserService) *UserHandler { return &UserHandler{svc: svc} }

type CreateUserReq struct {
	Username    string   `json:"Username" binding:"required"`
	Password    string   `json:"Password" binding:"required"`
	DisplayName string   `json:"DisplayName" binding:"required"`
	Role        string   `json:"Role" binding:"required"`
	Permissions []string `json:"Permissions"`
}

func (h *UserHandler) Create(c *gin.Context) {
	familyID := c.GetUint("family_id")
	var req CreateUserReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if !usernamePattern.MatchString(req.Username) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "用户名只能包含字母、数字、下划线，长度3-50"})
		return
	}
	user, err := h.svc.CreateInFamily(familyID, service.CreateUserReq{
		Username:    req.Username,
		Password:    req.Password,
		DisplayName: req.DisplayName,
		Role:        req.Role,
		Permissions: req.Permissions,
	})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": sanitizeUser(user)})
}

func (h *UserHandler) List(c *gin.Context) {
	familyID := c.GetUint("family_id")
	roleFilter := c.Query("role") // 可选
	users, err := h.svc.ListFamilyUsers(familyID, roleFilter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	result := make([]map[string]interface{}, 0, len(users))
	for i := range users {
		result = append(result, sanitizeUser(&users[i]))
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": result})
}

type UpdateUserReq struct {
	DisplayName *string   `json:"DisplayName"`
	Role        *string   `json:"Role"`
	Permissions *[]string `json:"Permissions"`
	Password    *string   `json:"Password"`
}

func (h *UserHandler) Update(c *gin.Context) {
	familyID := c.GetUint("family_id")
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	var req UpdateUserReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := h.svc.UpdateInFamily(familyID, uint(id), service.UpdateUserReq{
		DisplayName: req.DisplayName,
		Role:        req.Role,
		Permissions: req.Permissions,
		Password:    req.Password,
	}); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "更新成功"})
}

func (h *UserHandler) Delete(c *gin.Context) {
	familyID := c.GetUint("family_id")
	currentUserID := c.GetUint("user_id")
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	if err := h.svc.DeleteInFamily(familyID, uint(id), currentUserID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "message": "删除成功"})
}
