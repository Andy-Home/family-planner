package dto

import (
	"time"

	"family-planner/backend/internal/model"
)

// ============ Request ============

type CreateCourseReq struct {
	ChildUserID  uint    `json:"ChildUserID" binding:"required"`
	CourseName   string  `json:"CourseName" binding:"required"`
	TotalHours   float64 `json:"TotalHours" binding:"required"`
	PricePerHour float64 `json:"PricePerHour"`
	TotalPrice   float64 `json:"TotalPrice"`
	Teacher      string  `json:"Teacher"`
	Location     string  `json:"Location"`
}

type UpdateCourseReq struct {
	CourseName  string     `json:"CourseName"`
	Teacher     string     `json:"Teacher"`
	Location    string     `json:"Location"`
	PeriodStart *time.Time `json:"PeriodStart"`
	PeriodEnd   *time.Time `json:"PeriodEnd"`
}

type AddHoursReq struct {
	AddAmount       float64 `json:"AddAmount" binding:"required"`
	TransType       string  `json:"TransType" binding:"required"`
	PaidAmount      float64 `json:"PaidAmount"`
	Note            string  `json:"Note"`
	TransactionDate string  `json:"TransactionDate"`
}

type ConsumeReq struct {
	ConsumeAmount   float64 `json:"ConsumeAmount" binding:"required"`
	Note            string  `json:"Note"`
	TransactionDate string  `json:"TransactionDate"`
}

type UpdateTransactionReq struct {
	ChangeAmount    float64 `json:"ChangeAmount" binding:"required"`
	TransactionType string  `json:"TransactionType" binding:"required"`
	TransactionDate string  `json:"TransactionDate"`
	Note            string  `json:"Note"`
	PaidAmount      float64 `json:"PaidAmount"`
}

type BatchCreateCourseReq struct {
	ChildUserIDs []uint     `json:"ChildUserIDs" binding:"required,min=1"`
	CourseName   string     `json:"CourseName" binding:"required"`
	CourseType   string     `json:"CourseType" binding:"required"`
	TotalHours   float64    `json:"TotalHours"`
	TotalPrice   float64    `json:"TotalPrice"`
	PricePerHour float64    `json:"PricePerHour"`
	PeriodStart  *time.Time `json:"PeriodStart"`
	PeriodEnd    *time.Time `json:"PeriodEnd"`
	Teacher      string     `json:"Teacher"`
	Location     string     `json:"Location"`
}

type CheckInReq struct {
	VisitDate string `json:"VisitDate"`
	Note      string `json:"Note"`
}

// ============ Response ============

// CourseResponse 如果后续需要隐藏某些字段（如软删除时间），可以在这里定义
// 如果暂时返回全部字段，可以直接复用 model.Course
type CourseResponse struct {
	ID             uint       `json:"ID"`
	ChildUserID    uint       `json:"ChildUserID"`
	ChildName      string     `json:"ChildName"`
	CourseName     string     `json:"CourseName"`
	CourseType     string     `json:"CourseType"`
	TotalHours     float64    `json:"TotalHours"`
	RemainingHours float64    `json:"RemainingHours"`
	PricePerHour   float64    `json:"PricePerHour"`
	PeriodStart    *time.Time `json:"PeriodStart"`
	PeriodEnd      *time.Time `json:"PeriodEnd"`
	TotalPrice     float64    `json:"TotalPrice"`
	Teacher        string     `json:"Teacher"`
	Location       string     `json:"Location"`
	CreatedAt      time.Time  `json:"CreatedAt"`
	UpdatedAt      time.Time  `json:"UpdatedAt"`
}

type VisitStatsResponse struct {
	TotalVisits   int64   `json:"TotalVisits"`
	TotalDays     int64   `json:"TotalDays"`
	RemainingDays int64   `json:"RemainingDays"`
	ProgressPct   float64 `json:"ProgressPct"`
}

func ToCourseResponse(c *model.Course) *CourseResponse {
	if c == nil {
		return nil
	}

	// 从预加载的 ChildUser 获取名字
	childName := ""
	if c.ChildUser.ID > 0 {
		childName = c.ChildUser.DisplayName
	}

	return &CourseResponse{
		ID:             c.ID,
		ChildUserID:    c.ChildUserID,
		ChildName:      childName, // ⬅️ 直接取预加载的名字
		CourseName:     c.CourseName,
		CourseType:     c.CourseType,
		TotalHours:     c.TotalHours,
		RemainingHours: c.RemainingHours,
		PricePerHour:   c.PricePerHour,
		PeriodStart:    c.PeriodStart,
		PeriodEnd:      c.PeriodEnd,
		TotalPrice:     c.TotalPrice,
		Teacher:        c.Teacher,
		Location:       c.Location,
		CreatedAt:      c.CreatedAt,
		UpdatedAt:      c.UpdatedAt,
	}
}

func ToCourseResponses(list []model.Course) []CourseResponse {
	res := make([]CourseResponse, len(list))
	for i, c := range list {
		res[i] = *ToCourseResponse(&c)
	}
	return res
}
