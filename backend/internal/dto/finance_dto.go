package dto

import "time"

// ============ 账户 ============

type CreateAccountReq struct {
	Name           string  `json:"Name" binding:"required"`
	HolderID       uint    `json:"HolderID" binding:"required"`
	Group          string  `json:"Group" binding:"required"`
	CarrierType    string  `json:"CarrierType" binding:"required"`
	InitialBalance float64 `json:"InitialBalance"` // 前端传元，后端转分
	AllowOverdraft bool    `json:"AllowOverdraft"`
	Note           string  `json:"Note"`
}

// ============ 交易 ============

type CreateTransactionReq struct {
	AccountID  uint      `json:"AccountID" binding:"required"`
	CategoryID uint      `json:"CategoryID" binding:"required"`
	Type       string    `json:"Type" binding:"required,oneof=income expense"`
	Amount     float64   `json:"Amount" binding:"required,gt=0"` // 前端传元
	Date       time.Time `json:"Date" binding:"required"`
	Note       string    `json:"Note"`
}

// ============ 转账 ============

type CreateTransferReq struct {
	FromAccountID uint      `json:"FromAccountID" binding:"required"`
	ToAccountID   uint      `json:"ToAccountID" binding:"required"`
	Amount        float64   `json:"Amount" binding:"required,gt=0"`
	Date          time.Time `json:"Date" binding:"required"`
	Note          string    `json:"Note"`
}
