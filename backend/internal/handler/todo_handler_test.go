package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"family-planner/backend/internal/dto"
	"family-planner/backend/internal/model"
	"family-planner/backend/internal/service"
	"family-planner/backend/internal/testutil" // ⬅️ 引入 testutil
	"family-planner/backend/internal/util"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// 组装依赖并返回一个可用的 Gin 路由
func setupTodoRouter(t *testing.T) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)

	// 1. 准备 Fake (使用 testutil 包)
	fakeTodoRepo := testutil.NewFakeTodoRepo()
	fakeItemRepo := testutil.NewFakeTodoItemRepo()
	fakeUserRepo := testutil.NewFakeUserRepo()
	fakePointRepo := &testutil.FakePointRepo{}
	fakeFragRepo := &testutil.FakeFragmentRepo{}
	fakePendingRepo := &testutil.FakePendingConsumptionRepo{}
	fakeSettingsRepo := &testutil.FakeFamilySettingsRepo{}
	fakeWorkoutRepo := &testutil.FakeWorkoutRepo{}

	// 2. 注入种子数据（创建待办需要有效的承担人）
	u := &model.User{FamilyID: 1, DisplayName: "测试孩子"}
	u.ID = 2
	fakeUserRepo.Users[2] = u

	// 3. 组装 Service
	pointSvc := service.NewPointService(fakePointRepo, fakeSettingsRepo)
	fragSvc := service.NewFragmentService(fakeFragRepo)
	pendingSvc := service.NewPendingConsumptionService(fakePendingRepo, nil, nil, nil)
	todoSvc := service.NewTodoService(
		fakeTodoRepo, fakeUserRepo, pointSvc, fragSvc, pendingSvc, fakeItemRepo, fakeWorkoutRepo,
	)

	todoHandler := NewTodoHandler(todoSvc, "./uploads")

	// 4. 组装 Router
	r := gin.New()
	r.Use(func(c *gin.Context) {
		c.Set("family_id", uint(1))
		c.Set("user_id", uint(1))
		c.Next()
	})

	r.POST("/todos", todoHandler.CreateTodo)
	r.POST("/todos/templates", todoHandler.CreateTemplate)

	return r
}

// ============ 测试用例 ============

func TestCreateTodo_Success(t *testing.T) {
	r := setupTodoRouter(t)

	payload := dto.CreateTodoReq{
		Title:               "这是一个测试任务",
		Description:         "测试描述",
		Priority:            3,
		AssigneeID:          2, // 假设家庭里有个 ID 为 2 的孩子
		PointsPerCompletion: 10,
	}

	body, _ := json.Marshal(payload)
	req, _ := http.NewRequest(http.MethodPost, "/todos", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	// 1. 断言 HTTP 状态码和业务状态码
	assert.Equal(t, http.StatusOK, w.Code)

	var resp struct {
		Code int        `json:"code"`
		Data model.Todo `json:"data"`
	}
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)

	assert.Equal(t, 0, resp.Code)
	assert.Equal(t, "这是一个测试任务", resp.Data.Title)
	assert.Equal(t, 3, resp.Data.Priority)
	assert.Equal(t, 10, resp.Data.PointsPerCompletion)
	assert.Equal(t, uint(2), resp.Data.AssigneeID)
	assert.NotZero(t, resp.Data.ID) // 确认分配了 ID
}

func TestCreateTodo_ValidationError(t *testing.T) {
	r := setupTodoRouter(t)

	tests := []struct {
		name    string
		payload map[string]interface{}
		wantMsg string
	}{
		{
			name:    "缺少标题",
			payload: map[string]interface{}{"AssigneeID": 2},
			wantMsg: "Title", // Gin 的 binding 错误信息通常包含字段名
		},
		{
			name:    "缺少承担人",
			payload: map[string]interface{}{"Title": "测试任务"},
			wantMsg: "AssigneeID",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			body, _ := json.Marshal(tt.payload)
			req, _ := http.NewRequest(http.MethodPost, "/todos", bytes.NewBuffer(body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()

			r.ServeHTTP(w, req)

			assert.Equal(t, http.StatusBadRequest, w.Code)

			var resp util.Response
			_ = json.Unmarshal(w.Body.Bytes(), &resp)
			assert.Contains(t, resp.Message, tt.wantMsg)
		})
	}
}

func TestCreateTodo_InvalidAssignee(t *testing.T) {
	r := setupTodoRouter(t)

	// 传一个不存在的 AssigneeID
	payload := dto.CreateTodoReq{
		Title:      "测试任务",
		AssigneeID: 999, // Fake 里不存在
	}

	body, _ := json.Marshal(payload)
	req, _ := http.NewRequest(http.MethodPost, "/todos", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)

	var resp util.Response
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	assert.Contains(t, resp.Message, "承担人无效")
}
