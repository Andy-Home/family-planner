package handler

import (
	"context"
	"net/http"
	"time"

	"family-planner/backend/internal/modules/content/dto"
	"family-planner/backend/internal/modules/content/service"
	"family-planner/backend/internal/util"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type ArticleHandler struct {
	svc *service.ArticleService
}

func NewArticleHandler(svc *service.ArticleService) *ArticleHandler {
	return &ArticleHandler{svc: svc}
}

// Generate POST /vocab/generate
func (h *ArticleHandler) Generate(c *gin.Context) {
	userID := c.GetUint("user_id")
	var req dto.GenerateArticleReq
	if err := c.ShouldBindJSON(&req); err != nil {
		util.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	// 1. 生成唯一 TaskID
	taskID := uuid.New().String()

	// 2. 尝试创建任务（拦截并发）
	if err := service.GlobalTaskManager.CreateTask(userID, taskID); err != nil {
		util.Error(c, http.StatusTooManyRequests, err.Error())
		return
	}

	// 3. 启动后台 Goroutine 执行生成
	go func() {
		service.GlobalTaskManager.UpdateTask(taskID, service.StatusProcessing, nil, "")

		// 这里用 context.Background() 因为我们脱离了 HTTP 请求的生命周期
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
		defer cancel()

		resp, err := h.svc.Generate(ctx, userID, req)
		if err != nil {
			service.GlobalTaskManager.UpdateTask(taskID, service.StatusFailed, nil, err.Error())
			return
		}

		service.GlobalTaskManager.UpdateTask(taskID, service.StatusSuccess, resp, "")
	}()

	// 4. 立刻返回 202 Accepted 和 TaskID
	c.JSON(http.StatusAccepted, util.Response{
		Code: 0,
		Data: gin.H{"task_id": taskID},
	})
}

// GetTaskStatus GET /vocab/tasks/:id
func (h *ArticleHandler) GetTaskStatus(c *gin.Context) {
	taskID := c.Param("id")
	task, ok := service.GlobalTaskManager.GetTask(taskID)
	if !ok {
		util.Error(c, http.StatusNotFound, "任务不存在")
		return
	}

	// 组装返回
	c.JSON(http.StatusOK, util.Response{
		Code: 0,
		Data: task,
	})
}
