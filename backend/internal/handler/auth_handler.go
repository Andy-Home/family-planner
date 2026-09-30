package handler

import (
	"net/http"
	"regexp"

	"family-planner/backend/internal/model"
	"family-planner/backend/internal/service"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct{ svc *service.AuthService }

func NewAuthHandler(svc *service.AuthService) *AuthHandler { return &AuthHandler{svc: svc} }

var usernamePattern = regexp.MustCompile(`^[a-zA-Z0-9_]{3,50}$`)

type RegisterReq struct {
	FamilyName  string `json:"FamilyName" binding:"required"`
	Username    string `json:"Username" binding:"required"`
	Password    string `json:"Password" binding:"required"`
	DisplayName string `json:"DisplayName" binding:"required"`
}

func (h *AuthHandler) Register(c *gin.Context) {
	var req RegisterReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if !usernamePattern.MatchString(req.Username) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "用户名只能包含字母、数字、下划线，长度3-50"})
		return
	}
	user, token, err := h.svc.Register(service.RegisterReq{
		FamilyName:  req.FamilyName,
		Username:    req.Username,
		Password:    req.Password,
		DisplayName: req.DisplayName,
	})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": gin.H{
		"Token": token,
		"User":  sanitizeUser(user),
	}})
}

type LoginReq struct {
	Username string `json:"Username" binding:"required"`
	Password string `json:"Password" binding:"required"`
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req LoginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	user, token, err := h.svc.Login(req.Username, req.Password)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": gin.H{
		"Token": token,
		"User":  sanitizeUser(user),
	}})
}

func (h *AuthHandler) Me(c *gin.Context) {
	userID := c.GetUint("user_id")
	user, err := h.svc.GetUser(userID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "用户不存在"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": gin.H{
		"User":        sanitizeUser(user),
		"Permissions": h.svc.GetUserPermissions(user),
	}})
}

func sanitizeUser(u *model.User) map[string]interface{} {
	if u == nil {
		return nil
	}
	return map[string]interface{}{
		"ID":          u.ID,
		"FamilyID":    u.FamilyID,
		"Username":    u.Username,
		"DisplayName": u.DisplayName,
		"Role":        u.Role,
		"Permissions": u.Permissions,
	}
}
