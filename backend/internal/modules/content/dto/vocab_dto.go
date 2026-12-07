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

// SyncResultResp 同步结果
type SyncResultResp struct {
	Total int64 `json:"total"` // 同步后数据库里的总词数
	Added int64 `json:"added"` // 本次新增的单词数
}

// ArticleResp 生成短文响应与详情
type ArticleResp struct {
	ID                  uint     `json:"id"`
	Article             string   `json:"article"`
	Translation         string   `json:"translation"`
	NewWords            []string `json:"new_words"`
	BackgroundWords     []string `json:"background_words"`
	UsedNewWords        []string `json:"used_new_words"`
	UsedBackgroundWords []string `json:"used_background_words"`
	Theme               string   `json:"theme"`
	TargetLevel         string   `json:"target_level"`
	CreatedAt           string   `json:"created_at"`
}

// ArticleListResp 历史列表响应
type ArticleListResp struct {
	ID        uint   `json:"id"`
	Theme     string `json:"theme"`
	Summary   string `json:"summary"`
	CreatedAt string `json:"created_at"`
}
