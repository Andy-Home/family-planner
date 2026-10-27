package dto

// FragmentTypeReq 碎片类型请求
type FragmentTypeReq struct {
	Name    string `json:"Name" binding:"required"`
	Icon    string `json:"Icon"`
	IconURL string `json:"IconURL"`
	Color   string `json:"Color"`
}

// FragmentRuleReq 碎片规则请求
type FragmentRuleReq struct {
	TodoTemplateID      uint `json:"TodoTemplateID" binding:"required"`
	FragmentTypeID      uint `json:"FragmentTypeID" binding:"required"`
	AmountPerCompletion int  `json:"AmountPerCompletion"`
}

// AwardManualReq 手动发放碎片请求
type AwardManualReq struct {
	ChildUserID    uint   `json:"ChildUserID" binding:"required"`
	FragmentTypeID uint   `json:"FragmentTypeID" binding:"required"`
	Amount         int    `json:"Amount" binding:"required"`
	Note           string `json:"Note"`
}

// FragmentBalanceResponse 碎片余额响应
type FragmentBalanceResponse struct {
	TypeID  uint   `json:"TypeID"`
	Name    string `json:"Name"`
	Icon    string `json:"Icon"`
	IconURL string `json:"IconURL"`
	Color   string `json:"Color"`
	Amount  int    `json:"Amount"`
}
