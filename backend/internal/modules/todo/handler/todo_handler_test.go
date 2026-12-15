package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"family-planner/backend/internal/model"
	courseservice "family-planner/backend/internal/modules/course/service"
	petservice "family-planner/backend/internal/modules/pet/service"
	rewardservice "family-planner/backend/internal/modules/reward/service"
	"family-planner/backend/internal/modules/todo/dto"
	"family-planner/backend/internal/modules/todo/service"
	"family-planner/backend/internal/testutil"
	"family-planner/backend/internal/util"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// setupTodoRouter 组装一个可用的 Gin 路由：
//   - 注入鉴权中间件模拟（family_id=1, user_id=1）
//   - 注册 CreateTodo / CreateTemplate 路由
//   - 使用全 Fake 依赖，无需真实 DB
func setupTodoRouter(t *testing.T) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)

	fakeTodoRepo := testutil.NewFakeTodoRepo()
	fakeItemRepo := testutil.NewFakeTodoItemRepo()
	fakeUserRepo := testutil.NewFakeUserRepo()
	fakePointRepo := &testutil.FakePointRepo{}
	fakeFragRepo := &testutil.FakeFragmentRepo{}
	fakePendingRepo := &testutil.FakePendingConsumptionRepo{}
	fakeSettingsRepo := &testutil.FakeFamilySettingsRepo{}
	fakeWorkoutRepo := &testutil.FakeWorkoutRepo{}

	// 预置 ID=2 的孩子（承接创建请求里的 AssigneeID）
	u := &model.User{FamilyID: 1, DisplayName: "测试孩子"}
	u.ID = 2
	fakeUserRepo.Users[2] = u

	pointSvc := rewardservice.NewPointService(fakePointRepo, fakeSettingsRepo)
	fragSvc := rewardservice.NewFragmentService(fakeFragRepo)
	pendingSvc := courseservice.NewPendingConsumptionService(fakePendingRepo, nil, nil, nil)
	petSvc := petservice.NewPetService(nil, pointSvc)
	todoSvc := service.NewTodoService(
		fakeTodoRepo, fakeUserRepo, pointSvc, fragSvc, pendingSvc, fakeItemRepo, fakeWorkoutRepo, testutil.NewFakeWorkoutPlanRepo(), petSvc,
	)

	todoHandler := NewTodoHandler(todoSvc, "./uploads")

	r := gin.New()
	// 模拟 JWT 中间件注入的上下文
	r.Use(func(c *gin.Context) {
		c.Set("family_id", uint(1))
		c.Set("user_id", uint(1))
		c.Next()
	})

	r.POST("/todos", todoHandler.CreateTodo)
	r.POST("/todos/templates", todoHandler.CreateTemplate)

	return r
}

// TestCreateTodo_Success 验证 POST /todos 完整链路：
//   - JSON 参数能正确绑定到 DTO
//   - 响应体是统一的 { code: 0, data: Todo } 包装
//   - 返回的 Todo 字段与请求一致
//
// 这是前端最核心的调用入口，一旦契约变了前端全线崩。
func TestCreateTodo_Success(t *testing.T) {
	r := setupTodoRouter(t)

	// 准备请求体
	payload := dto.CreateTodoReq{
		Title:               "这是一个测试任务",
		Description:         "测试描述",
		Priority:            3,
		AssigneeID:          2,
		PointsPerCompletion: 10,
	}
	body, _ := json.Marshal(payload)
	req, _ := http.NewRequest(http.MethodPost, "/todos", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	// 执行
	r.ServeHTTP(w, req)

	// 断言 HTTP 层
	assert.Equal(t, http.StatusOK, w.Code, "创建成功应返回 200")

	// 断言业务层响应结构
	var resp struct {
		Code int        `json:"code"`
		Data model.Todo `json:"data"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))

	assert.Equal(t, 0, resp.Code, "业务成功码为 0")
	assert.Equal(t, "这是一个测试任务", resp.Data.Title)
	assert.Equal(t, 3, resp.Data.Priority)
	assert.Equal(t, 10, resp.Data.PointsPerCompletion)
	assert.Equal(t, uint(2), resp.Data.AssigneeID)
	assert.NotZero(t, resp.Data.ID, "创建成功后应分配 ID")
}

// TestCreateTodo_ValidationError 验证参数校验：
// Title 和 AssigneeID 缺失时都返回 400，且错误信息指向缺失字段。
// 业务规则：这两个字段是必填，任何缺失都必须在入口拒绝。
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
			wantMsg: "Title",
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

			// 断言
			assert.Equal(t, http.StatusBadRequest, w.Code, "参数校验失败应返回 400")
			var resp util.Response
			_ = json.Unmarshal(w.Body.Bytes(), &resp)
			assert.Contains(t, resp.Message, tt.wantMsg, "错误信息应指向缺失字段")
		})
	}
}

// TestCreateTodo_InvalidAssignee 验证承担人必须是家庭内的有效用户。
// 业务规则：不能把待办指派给不存在的人，否则后续完成/积分发放会全链路失败。
func TestCreateTodo_InvalidAssignee(t *testing.T) {
	r := setupTodoRouter(t)

	// 准备：AssigneeID=999 在 Fake 里不存在
	payload := dto.CreateTodoReq{
		Title:      "测试任务",
		AssigneeID: 999,
	}
	body, _ := json.Marshal(payload)
	req, _ := http.NewRequest(http.MethodPost, "/todos", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	// 断言
	assert.Equal(t, http.StatusBadRequest, w.Code)
	var resp util.Response
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	assert.Contains(t, resp.Message, "承担人无效", "指派给不存在的人必须被拒绝")
}
