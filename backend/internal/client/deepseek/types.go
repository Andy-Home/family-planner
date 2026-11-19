package deepseek

// 请求参数
type ChatCompletionReq struct {
	Model          string    `json:"model"`
	Messages       []Message `json:"messages"`
	ResponseFormat *Format   `json:"response_format,omitempty"`
	Temperature    float64   `json:"temperature,omitempty"`
}

type Message struct {
	Role    string `json:"role"` // system / user / assistant
	Content string `json:"content"`
}

type Format struct {
	Type string `json:"type"` // text / json_object
}

// 响应结构
type ChatCompletionResp struct {
	ID      string `json:"id"`
	Choices []struct {
		Index   int     `json:"index"`
		Message Message `json:"message"`
	} `json:"choices"`
	Error *struct {
		Message string `json:"message"`
		Type    string `json:"type"`
	} `json:"error,omitempty"`
}
