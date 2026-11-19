package handler

import (
	"net/http"

	"family-planner/backend/internal/dto"
	"family-planner/backend/internal/service"
	"family-planner/backend/internal/util"

	"github.com/gin-gonic/gin"
)

type ArticleHandler struct {
	svc *service.ArticleService
}

func NewArticleHandler(svc *service.ArticleService) *ArticleHandler {
	return &ArticleHandler{svc: svc}
}

func (h *ArticleHandler) Generate(c *gin.Context) {
	userID := c.GetUint("user_id")
	var req dto.GenerateArticleReq
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	resp, err := h.svc.Generate(c.Request.Context(), userID, req)
	if err != nil {
		util.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	util.Success(c, resp)
}
