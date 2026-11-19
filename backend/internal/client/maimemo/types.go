package maimemo

import "errors"

var (
	ErrTokenInvalid = errors.New("maimemo token invalid")
	ErrRateLimited  = errors.New("maimemo rate limited")
	ErrServerError  = errors.New("maimemo server error")
)

// 1. 统一的泛型外层包装
type ApiResponse[T any] struct {
	Success bool     `json:"success"`
	Errors  []string `json:"errors"`
	Data    T        `json:"data"`
}

// 为了兼容之前 Client 里的 Success 断言，加上这个方法
func (r *ApiResponse[T]) GetSuccess() bool {
	return r.Success
}

// 2. 独立的内层数据结构
// 记录查询的 Data 结构
type StudyRecordsData struct {
	Count   int64         `json:"count"`
	Records []StudyRecord `json:"records"`
}

// 今日新词的 Data 结构
type TodayItemsData struct {
	Items []StudyRecord `json:"today_items"`
}

// 3. 基础单词结构（⚠️ 重点：字段名必须和墨墨返回一致）
type StudyRecord struct {
	VocabularyID string `json:"voc_id"`       // 大部分情况是 voc_id
	Spelling     string `json:"voc_spelling"` // 大部分情况是 voc_spelling
	Status       string `json:"first_response"`
}

// 4. 请求参数（⚠️ 重点修复：翻页参数改为 last_index）
type QueryStudyRecordsReq struct {
	AsCount   bool   `json:"as_count"`
	Limit     int    `json:"limit,omitempty"`
	LastIndex string `json:"last_index,omitempty"` // 墨墨通常用游标翻页
}

// TodayItemsReq 获取今日学习单词的请求体
type TodayItemsReq struct {
	Limit      int  `json:"limit,omitempty"`
	IsNew      bool `json:"is_new,omitempty"`
	IsFinished bool `json:"is_finished,omitempty"` // 使用指针以便区分“不传”和“传false”
}
