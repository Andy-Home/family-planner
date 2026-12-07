package dto

type Tier struct {
	Cost   int `json:"cost"`
	Amount int `json:"amount"`
}

type RewardRuleReq struct {
	FragmentTypeID uint   `json:"FragmentTypeID" binding:"required"`
	RewardName     string `json:"RewardName" binding:"required"`
	RewardImage    string `json:"RewardImage"`
	Tiers          []Tier `json:"Tiers" binding:"required"`
	Active         bool   `json:"Active"`
}

type RedeemReq struct {
	RuleID      uint `json:"RuleID" binding:"required"`
	ChildUserID uint `json:"ChildUserID" binding:"required"`
}

type AwardManualCreditReq struct {
	ChildUserID uint   `json:"ChildUserID" binding:"required"`
	RuleID      uint   `json:"RuleID"`
	RewardName  string `json:"RewardName"`
	RewardImage string `json:"RewardImage"`
	Count       int    `json:"Count" binding:"required,min=1"`
	Note        string `json:"Note"`
}
