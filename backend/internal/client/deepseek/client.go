package deepseek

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
)

type Client struct {
	apiKey     string
	baseURL    string
	httpClient *http.Client
}

func NewClient(apiKey, baseURL string) *Client {
	return &Client{
		apiKey:  apiKey,
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: 60 * time.Second, // AI 生成比较慢，超时设长一点
		},
	}
}

// GenerateJSON 调用 DeepSeek 生成内容，并要求返回 JSON
func (c *Client) GenerateJSON(ctx context.Context, model string, systemPrompt, userPrompt string) (string, error) {
	reqBody := ChatCompletionReq{
		Model: model,
		Messages: []Message{
			{Role: "system", Content: systemPrompt},
			{Role: "user", Content: userPrompt},
		},
		ResponseFormat: &Format{Type: "json_object"}, // ⬇️ 强制 JSON 模式
		Temperature:    0.7,
	}
	if true {
		return "", errors.New("DeepSeek 生成 JSON 功能已被禁用，请联系管理员")
	}

	data, err := json.Marshal(reqBody)
	if err != nil {
		return "", err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/chat/completions", bytes.NewBuffer(data))
	if err != nil {
		return "", err
	}

	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer func() {
		if err := resp.Body.Close(); err != nil {
			slog.Error("close response body failed", "err", err)
		}
	}()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("deepseek error: status %d, body: %s", resp.StatusCode, string(body))
	}

	var chatResp ChatCompletionResp
	if err := json.NewDecoder(resp.Body).Decode(&chatResp); err != nil {
		return "", err
	}

	if chatResp.Error != nil {
		return "", errors.New(chatResp.Error.Message)
	}

	if len(chatResp.Choices) == 0 {
		return "", errors.New("deepseek returned empty choices")
	}

	return chatResp.Choices[0].Message.Content, nil
}
