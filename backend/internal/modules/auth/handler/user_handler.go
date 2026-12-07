package handler

import (
	"net/http"
	"strconv"

	"family-planner/backend/internal/modules/auth/dto"
	"family-planner/backend/internal/modules/auth/service"
	"family-planner/backend/internal/util"

	"github.com/gin-gonic/gin"
)

type UserHandler struct{ svc *service.UserService }

func NewUserHandler(svc *service.UserService) *UserHandler { return &UserHandler{svc: svc} }

func (h *UserHandler) Create(c *gin.Context) {
	familyID := c.GetUint("family_id")
	var req dto.CreateUserReq // ⬅️ 使用 dto
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	if !usernamePattern.MatchString(req.Username) {
		util.Error(c, http.StatusBadRequest, "用户名只能包含字母、数字、下划线，长度3-50")
		return
	}
	user, err := h.svc.CreateInFamily(familyID, req) // ⬅️ 直接传 req
	if err != nil {
		util.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	util.Success(c, dto.ToUserResponse(user))
}

func (h *UserHandler) List(c *gin.Context) {
	familyID := c.GetUint("family_id")
	roleFilter := c.Query("role")
	users, err := h.svc.ListFamilyUsers(familyID, roleFilter)
	if err != nil {
		util.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	util.Success(c, dto.ToUserResponses(users))
}

func (h *UserHandler) Update(c *gin.Context) {
	familyID := c.GetUint("family_id")
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		util.Error(c, http.StatusBadRequest, "invalid id")
		return
	}
	var req dto.UpdateUserReq // ⬅️ 使用 dto
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	if err := h.svc.UpdateInFamily(familyID, uint(id), req); err != nil { // ⬅️ 直接传 req
		util.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	util.SuccessMsg(c, "更新成功")
}

func (h *UserHandler) Delete(c *gin.Context) {
	familyID := c.GetUint("family_id")
	currentUserID := c.GetUint("user_id")
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		util.Error(c, http.StatusBadRequest, "invalid id")
		return
	}
	if err := h.svc.DeleteInFamily(familyID, uint(id), currentUserID); err != nil {
		util.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	util.SuccessMsg(c, "删除成功")
}
