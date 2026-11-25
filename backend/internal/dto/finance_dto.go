package dto

import (
	"time"

	"family-planner/backend/internal/model"
)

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

// Plan 相关
type CreatePlanReq struct {
	Name         string  `json:"Name" binding:"required"`
	TargetAmount float64 `json:"TargetAmount"` // 前端传元，转分
	Priority     int     `json:"Priority"`
}

type DepositPlanReq struct {
	PlanID    uint    `json:"PlanID" binding:"required"`
	AccountID uint    `json:"AccountID" binding:"required"`
	Amount    float64 `json:"Amount" binding:"required,gt=0"`
	Note      string  `json:"Note"`
}

type WithdrawPlanReq struct {
	PlanID    uint    `json:"PlanID" binding:"required"`
	AccountID uint    `json:"AccountID" binding:"required"`
	Amount    float64 `json:"Amount" binding:"required,gt=0"`
	Note      string  `json:"Note"`
}

// PlanResp 用于返回计划列表及总余额
type PlanResp struct {
	model.SavingsPlan
	TotalBalance float64 `json:"TotalBalance"` // 元
	Progress     float64 `json:"Progress"`     // 百分比
}

type CreateCategoryReq struct {
	Name         string `json:"Name" binding:"required"`
	Type         string `json:"Type" binding:"required,oneof=income expense"`
	ExpenseGroup string `json:"ExpenseGroup"` // 仅 expense 有效：fixed / dynamic
	ParentID     uint   `json:"ParentID"`
}
