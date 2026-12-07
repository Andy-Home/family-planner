package handler

import (
	"net/http"
	"time"

	"family-planner/backend/internal/modules/sync/dto"
	"family-planner/backend/internal/modules/sync/service"
	"family-planner/backend/internal/util"

	"github.com/gin-gonic/gin"
)

type SyncHandler struct {
	svc *service.SyncService
}

func NewSyncHandler(svc *service.SyncService) *SyncHandler {
	return &SyncHandler{svc: svc}
}

// GET /api/v1/sync/changes?since=<RFC3339>&limit=500
func (h *SyncHandler) Pull(c *gin.Context) {
	familyID := c.GetUint("family_id")
	role := c.GetString("role")

	sinceStr := c.Query("since")
	var since time.Time
	if sinceStr != "" {
		t, err := time.Parse(time.RFC3339, sinceStr)
		if err != nil {
			util.Error(c, http.StatusBadRequest, "since 格式错误，应为 RFC3339")
			return
		}
		since = t
	} else {
		since = time.Time{} // 零值 → 拉取全部
	}

	resp, err := h.svc.PullChanges(familyID, role, since, 0)
	if err != nil {
		util.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	util.Success(c, resp)
}

// POST /api/v1/sync/push
func (h *SyncHandler) Push(c *gin.Context) {
	familyID := c.GetUint("family_id")
	userID := c.GetUint("user_id")
	role := c.GetString("role")

	var req dto.SyncPushReq
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	resp, err := h.svc.PushChanges(familyID, userID, role, req)
	if err != nil {
		util.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	util.Success(c, resp)
}
