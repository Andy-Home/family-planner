package maimemo

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"time"

	"golang.org/x/time/rate"
)

type Client struct {
	baseURL    string
	httpClient *http.Client
	limiter    *rate.Limiter
}

func NewClient(baseURL string) *Client {
	return &Client{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: 20 * time.Second,
		},
		limiter: rate.NewLimiter(rate.Every(500*time.Millisecond), 1),
	}
}

// doRequest 带有重试机制的外层封装
func (c *Client) doRequest(ctx context.Context, token, method, path string, reqBody interface{}, resBody interface{}) error {
	maxRetries := 3
	var lastErr error

	for attempt := 1; attempt <= maxRetries; attempt++ {
		err := c.doSingleRequest(ctx, token, method, path, reqBody, resBody)
		if err == nil {
			return nil // 成功直接返回
		}
		lastErr = err

		// 判断是否需要重试
		if !c.shouldRetry(err) {
			return err // 401/400 等错误直接返回，不浪费时间
		}

		if attempt < maxRetries {
			// 指数退避等待：1s, 2s, 4s...
			backoff := time.Duration(attempt*attempt) * time.Second
			slog.Warn("maimemo request failed, retrying...", "attempt", attempt, "backoff", backoff, "err", err)

			select {
			case <-ctx.Done():
				return ctx.Err() // 上下文被取消（比如客户端断开连接）
			case <-time.After(backoff):
				// 继续下一次循环重试
			}
		}
	}

	return fmt.Errorf("after %d attempts, last error: %w", maxRetries, lastErr)
}

// shouldRetry 判断错误是否属于临时性故障
func (c *Client) shouldRetry(err error) bool {
	// Token 无效、参数错误不重试
	if errors.Is(err, ErrTokenInvalid) {
		return false
	}
	// 限流和服务器内部错误可以重试
	if errors.Is(err, ErrRateLimited) || errors.Is(err, ErrServerError) {
		return true
	}
	// 网络连接超时等也可以重试
	return true
}

// doSingleRequest 真正发起单次 HTTP 请求
func (c *Client) doSingleRequest(ctx context.Context, token, method, path string, reqBody interface{}, resBody interface{}) error {
	if err := c.limiter.Wait(ctx); err != nil {
		return fmt.Errorf("rate limit wait failed: %w", err)
	}

	var bodyReader io.Reader
	if reqBody != nil {
		data, err := json.Marshal(reqBody)
		if err != nil {
			return err
		}
		bodyReader = bytes.NewBuffer(data)
	}

	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, bodyReader)
	if err != nil {
		return err
	}

	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err // 网络错误（如 DNS 错误、超时）
	}
	defer func() {
		if err := resp.Body.Close(); err != nil {
			slog.Error("close response body failed", "err", err)
		}
	}()

	switch resp.StatusCode {
	case http.StatusOK:
		// 正常
	case http.StatusUnauthorized:
		return ErrTokenInvalid
	case http.StatusTooManyRequests:
		return ErrRateLimited
	case http.StatusInternalServerError, http.StatusBadGateway, http.StatusServiceUnavailable, http.StatusGatewayTimeout:
		// ⬇️ 把所有的 5xx 错误统一标为 ErrServerError，以便触发重试
		return fmt.Errorf("%w: status %d", ErrServerError, resp.StatusCode)
	default:
		errBody, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("%w: status %d, body: %s", ErrServerError, resp.StatusCode, string(errBody))
	}

	if err := json.NewDecoder(resp.Body).Decode(resBody); err != nil {
		return fmt.Errorf("decode response failed: %w", err)
	}

	if baseResp, ok := resBody.(interface{ GetSuccess() bool }); ok {
		if !baseResp.GetSuccess() {
			return fmt.Errorf("%w: api returned success=false", ErrServerError)
		}
	}

	return nil
}

// QueryStudyRecordsCount 获取总记录数
func (c *Client) QueryStudyRecordsCount(ctx context.Context, token string) (int64, error) {
	reqBody := QueryStudyRecordsReq{AsCount: true}
	// ⬇️ 使用泛型结构解析
	var resp ApiResponse[StudyRecordsData]
	err := c.doRequest(ctx, token, http.MethodPost, "/study/query_study_records", reqBody, &resp)
	if err != nil {
		return 0, err
	}
	return resp.Data.Count, nil
}

// ⚠️ 这里把 offset 改为了 lastIndex
func (c *Client) QueryStudyRecords(ctx context.Context, token string, limit int, lastIndex string) ([]StudyRecord, string, error) {
	reqBody := QueryStudyRecordsReq{
		AsCount:   false,
		Limit:     limit,
		LastIndex: lastIndex,
	}
	var resp ApiResponse[StudyRecordsData]
	err := c.doRequest(ctx, token, http.MethodPost, "/study/query_study_records", reqBody, &resp)
	if err != nil {
		return nil, "", err
	}

	// 返回记录，以及用于下一次翻页的游标
	nextCursor := ""
	if len(resp.Data.Records) > 0 {
		// 如果墨墨返回的字段里有类似 last_index 的游标，取最后一条的 ID
		nextCursor = resp.Data.Records[len(resp.Data.Records)-1].VocabularyID
	}

	return resp.Data.Records, nextCursor, nil
}

func (c *Client) GetTodayItems(ctx context.Context, token string, limit int) ([]StudyRecord, error) {
	reqBody := TodayItemsReq{
		Limit:      limit,
		IsFinished: true, // 只获取未完成的单词
	}
	var resp ApiResponse[TodayItemsData]
	err := c.doRequest(ctx, token, http.MethodPost, "/study/get_today_items", reqBody, &resp)
	if err != nil {
		return nil, err
	}
	return resp.Data.Items, nil
}
