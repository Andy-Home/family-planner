package dto

import (
	"time"
)

// ============ 账户 ============

type CreateAccountReq struct {
	Name           string `json:"Name" binding:"required"`
	HolderID       uint   `json:"HolderID" binding:"required"`
	Group          string `json:"Group" binding:"required"`
	CarrierType    string `json:"CarrierType" binding:"required"`
	InitialBalance int64  `json:"InitialBalance"`
	AllowOverdraft bool   `json:"AllowOverdraft"`
	Note           string `json:"Note"`
}

// ============ 交易 ============

type CreateTransactionReq struct {
	AccountID  uint      `json:"AccountID" binding:"required"`
	CategoryID uint      `json:"CategoryID" binding:"required"`
	Type       string    `json:"Type" binding:"required,oneof=income expense"`
	Amount     int64     `json:"Amount" binding:"required,gt=0"`
	Date       time.Time `json:"Date" binding:"required"`
	Note       string    `json:"Note"`
}

// ============ 转账 ============

type CreateTransferReq struct {
	FromAccountID uint      `json:"FromAccountID" binding:"required"`
	ToAccountID   uint      `json:"ToAccountID" binding:"required"`
	Amount        int64     `json:"Amount" binding:"required,gt=0"`
	Date          time.Time `json:"Date" binding:"required"`
	Note          string    `json:"Note"`
}

// Plan 相关
type CreatePlanReq struct {
	Name         string `json:"Name" binding:"required"`
	TargetAmount int64  `json:"TargetAmount"`
	Priority     int    `json:"Priority"`
}

type DepositPlanReq struct {
	PlanID    uint   `json:"PlanID" binding:"required"`
	AccountID uint   `json:"AccountID" binding:"required"`
	Amount    int64  `json:"Amount" binding:"required,gt=0"`
	Reason    string `json:"Reason"`
}

type WithdrawPlanReq struct {
	PlanID    uint   `json:"PlanID" binding:"required"`
	AccountID uint   `json:"AccountID" binding:"required"`
	Amount    int64  `json:"Amount" binding:"required,gt=0"`
	Reason    string `json:"Reason" binding:"required,max=255"`
}

// PlanResp 用于返回计划列表及总余额
type PlanResp struct {
	ID             uint    `json:"ID"`
	Name           string  `json:"Name"`
	TargetAmount   int64   `json:"TargetAmount"`
	Priority       int     `json:"Priority"`
	Status         string  `json:"Status"`
	CurrentBalance int64   `json:"CurrentBalance"` // 当前总余额
	Progress       float64 `json:"Progress"`       // 进度百分比
}

type CreateCategoryReq struct {
	Name         string `json:"Name" binding:"required"`
	Type         string `json:"Type" binding:"required,oneof=income expense"`
	Icon         string `json:"Icon"`
	ExpenseGroup string `json:"ExpenseGroup"` // 仅 expense 有效：fixed / dynamic
	ParentID     uint   `json:"ParentID"`
}

type UpdateCategoryReq struct {
	Name         string `json:"Name" binding:"required"`
	ExpenseGroup string `json:"ExpenseGroup"` // 仅 expense 有效
	Icon         string `json:"Icon"`
}

type UpdateAccountReq struct {
	Name           string `json:"Name" binding:"required"`
	HolderID       uint   `json:"HolderID"`
	Group          string `json:"Group" binding:"required"`
	CarrierType    string `json:"CarrierType" binding:"required"`
	InitialBalance *int64 `json:"InitialBalance"` // 指针，用于判断是否传了初始余额
	AllowOverdraft bool   `json:"AllowOverdraft"`
	Note           string `json:"Note"`
}

type UpdatePlanReq struct {
	Name         string `json:"Name" binding:"required"`
	TargetAmount int64  `json:"TargetAmount"`
	Priority     int    `json:"Priority"`
}

type UpdateTransactionReq struct {
	CategoryID uint      `json:"CategoryID" binding:"required"`
	Amount     int64     `json:"Amount" binding:"required,gt=0"`
	Date       time.Time `json:"Date" binding:"required"`
	Note       string    `json:"Note"`
}
