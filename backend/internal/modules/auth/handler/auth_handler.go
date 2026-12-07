package handler

import (
	"net/http"
	"regexp"

	"family-planner/backend/internal/modules/auth/dto"
	"family-planner/backend/internal/modules/auth/service"
	"family-planner/backend/internal/util"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct{ svc *service.AuthService }

func NewAuthHandler(svc *service.AuthService) *AuthHandler { return &AuthHandler{svc: svc} }

var usernamePattern = regexp.MustCompile(`^[a-zA-Z0-9_]{3,50}$`)

func (h *AuthHandler) Register(c *gin.Context) {
	var req dto.RegisterReq // ⬅️ 使用 dto
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	if !usernamePattern.MatchString(req.Username) {
		util.Error(c, http.StatusBadRequest, "用户名只能包含字母、数字、下划线，长度3-50")
		return
	}
	user, token, err := h.svc.Register(req) // ⬅️ 直接传入 req
	if err != nil {
		util.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	util.Success(c, gin.H{
		"Token": token,
		"User":  dto.ToUserResponse(user),
	})
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req dto.LoginReq // ⬅️ 使用 dto
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	user, token, err := h.svc.Login(req.Username, req.Password)
	if err != nil {
		util.Error(c, http.StatusUnauthorized, err.Error())
		return
	}
	util.Success(c, gin.H{
		"Token": token,
		"User":  dto.ToUserResponse(user),
	})
}

func (h *AuthHandler) Me(c *gin.Context) {
	userID := c.GetUint("user_id")
	user, err := h.svc.GetUser(userID)
	if err != nil {
		util.Error(c, http.StatusNotFound, "用户不存在")
		return
	}
	util.Success(c, gin.H{
		"User":        dto.ToUserResponse(user),
		"Permissions": h.svc.GetUserPermissions(user),
	})
}
