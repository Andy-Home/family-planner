package maimemo

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/time/rate"
)

// setupMockServer 创建一个模拟的墨墨 API 服务器
func setupMockServer(t *testing.T, handler http.HandlerFunc) (*Client, func()) {
	server := httptest.NewServer(handler)
	client := NewClient(server.URL)
	// 为了测试速度，我们将限流器的间隔改小（比如 10ms），避免测试跑得太慢
	client.limiter = rate.NewLimiter(rate.Every(10*time.Millisecond), 1)

	return client, func() {
		server.Close()
	}
}

func TestQueryStudyRecordsCount(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		client, teardown := setupMockServer(t, func(w http.ResponseWriter, r *http.Request) {
			assert.Equal(t, "Bearer test-token", r.Header.Get("Authorization"))
			assert.Equal(t, "/study/query_study_records", r.URL.Path)

			var req QueryStudyRecordsReq
			_ = json.NewDecoder(r.Body).Decode(&req)
			assert.True(t, req.AsCount)

			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{
				"success": true,
				"data": { "count": 1200 }
			}`))
		})
		defer teardown()

		count, err := client.QueryStudyRecordsCount(context.Background(), "test-token")
		require.NoError(t, err)
		assert.Equal(t, int64(1200), count)
	})

	t.Run("401 Unauthorized", func(t *testing.T) {
		client, teardown := setupMockServer(t, func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusUnauthorized)
		})
		defer teardown()

		_, err := client.QueryStudyRecordsCount(context.Background(), "invalid-token")
		assert.Error(t, err)
		assert.True(t, errors.Is(err, ErrTokenInvalid))
	})

	t.Run("429 Too Many Requests", func(t *testing.T) {
		client, teardown := setupMockServer(t, func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusTooManyRequests)
		})
		defer teardown()

		_, err := client.QueryStudyRecordsCount(context.Background(), "test-token")
		assert.Error(t, err)
		assert.True(t, errors.Is(err, ErrRateLimited))
	})

	t.Run("Business Error (success=false)", func(t *testing.T) {
		client, teardown := setupMockServer(t, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"success": false, "errors": ["internal error"]}`))
		})
		defer teardown()

		_, err := client.QueryStudyRecordsCount(context.Background(), "test-token")
		assert.Error(t, err)
		assert.True(t, errors.Is(err, ErrServerError))
	})
}

func TestQueryStudyRecords(t *testing.T) {
	t.Run("Success with pagination", func(t *testing.T) {
		client, teardown := setupMockServer(t, func(w http.ResponseWriter, r *http.Request) {
			var req QueryStudyRecordsReq
			_ = json.NewDecoder(r.Body).Decode(&req)

			// ⬇️ 验证分页参数：现在使用的是 last_index
			assert.False(t, req.AsCount)
			assert.Equal(t, 100, req.Limit)
			assert.Equal(t, "cursor_abc", req.LastIndex)

			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			// ⬇️ 注意字段名改为了 voc_id 和 voc_spelling
			_, _ = w.Write([]byte(`{
				"success": true,
				"data": {
					"records": [
						{"voc_id": "v1", "voc_spelling": "apple", "status": "learned"},
						{"voc_id": "v2", "voc_spelling": "banana", "status": "learning"}
					]
				}
			}`))
		})
		defer teardown()

		// ⬇️ 注意签名和返回值变为了 (records, nextCursor, error)
		records, nextCursor, err := client.QueryStudyRecords(context.Background(), "test-token", 100, "cursor_abc")
		require.NoError(t, err)
		assert.Len(t, records, 2)
		assert.Equal(t, "apple", records[0].Spelling)
		assert.Equal(t, "banana", records[1].Spelling)
		assert.Equal(t, "v2", nextCursor) // 游标应该是最后一条记录的 ID
	})
}

func TestGetTodayItems(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		client, teardown := setupMockServer(t, func(w http.ResponseWriter, r *http.Request) {
			assert.Equal(t, "/study/get_today_items", r.URL.Path)

			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{
				"success": true,
				"data": {
					"items": [
						{"voc_id": "v3", "voc_spelling": "cherry", "status": "new"}
					]
				}
			}`))
		})
		defer teardown()

		items, err := client.GetTodayItems(context.Background(), "test-token", 200)
		require.NoError(t, err)
		assert.Len(t, items, 1)
		assert.Equal(t, "cherry", items[0].Spelling)
	})
}

func TestRateLimiter(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"success": true}`))
	}))
	defer server.Close()

	client := NewClient(server.URL)
	client.limiter = rate.NewLimiter(rate.Every(100*time.Millisecond), 1)

	ctx := context.Background()
	start := time.Now()

	// 连续发起 3 次请求
	_ = client.doRequest(ctx, "token", http.MethodPost, "/test", nil, &ApiResponse[StudyRecordsData]{})
	_ = client.doRequest(ctx, "token", http.MethodPost, "/test", nil, &ApiResponse[StudyRecordsData]{})
	_ = client.doRequest(ctx, "token", http.MethodPost, "/test", nil, &ApiResponse[StudyRecordsData]{})

	elapsed := time.Since(start)
	assert.GreaterOrEqual(t, elapsed.Milliseconds(), int64(200), "限流器没有起作用，请求没有排队")
}
