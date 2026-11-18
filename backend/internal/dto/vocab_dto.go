package dto

// SaveMaimemoTokenReq 保存 Token
type SaveMaimemoTokenReq struct {
	Token string `json:"token" binding:"required"`
}

// GenerateArticleReq 生成短文
type GenerateArticleReq struct {
	Theme       string `json:"theme" binding:"required"`
	TargetLevel string `json:"target_level" binding:"required"`
}

// WordStatsResp 词汇统计
type WordStatsResp struct {
	TotalLearned  int64  `json:"total_learned"`
	Recent7dCount int64  `json:"recent_7d_count"`
	TodayNewCount int64  `json:"today_new_count"`
	LastSyncedAt  string `json:"last_synced_at"`
}

// SaveMaimemoTokenResp 保存 Token 响应
type SaveMaimemoTokenResp struct {
	Configured  bool   `json:"configured"`
	MaskedToken string `json:"masked_token"`
	UpdatedAt   string `json:"updated_at"`
}

// MaimemoTokenStatusResp Token 状态响应
type MaimemoTokenStatusResp struct {
	Configured     bool   `json:"configured"`
	MaskedToken    string `json:"masked_token"`
	UpdatedAt      string `json:"updated_at"`
	LastVerifiedAt string `json:"last_verified_at"`
	TokenInvalid   bool   `json:"token_invalid"`
}
