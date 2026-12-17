package dto

import "time"

// ============ 分类与标签 ============

type CategoryReq struct {
	Name      string `json:"Name" binding:"required"`
	Color     string `json:"Color"`
	Icon      string `json:"Icon"`
	SortOrder int    `json:"SortOrder"`
}

type TagReq struct {
	Name  string `json:"Name" binding:"required"`
	Color string `json:"Color"`
}

// ============ 待办 ============

type ItemReq struct {
	ID       uint   `json:"ID"`
	Title    string `json:"Title" binding:"required"`
	Metadata string `json:"Metadata"`
}

type CreateTodoReq struct {
	Title               string     `json:"Title" binding:"required"`
	Description         string     `json:"Description"`
	CategoryID          uint       `json:"CategoryID"`
	Priority            int        `json:"Priority"`
	DueDate             *time.Time `json:"DueDate"`
	StartDate           *time.Time `json:"StartDate"`
	AssigneeID          uint       `json:"AssigneeID" binding:"required"`
	TagIDs              []uint     `json:"TagIDs"`
	PointsPerCompletion int        `json:"PointsPerCompletion"`
	IsCourseTask        bool       `json:"IsCourseTask"`
	LinkedCourseID      uint       `json:"LinkedCourseID"`
	DefaultNote         string     `json:"DefaultNote"`
	TodoType            string     `json:"TodoType"` // normal / workout
	Items               []ItemReq  `json:"Items"`    // 普通任务可传自定义子任务
}

type UpdateTodoReq struct {
	Title               *string    `json:"Title"`
	Description         *string    `json:"Description"`
	CategoryID          *uint      `json:"CategoryID"`
	Priority            *int       `json:"Priority"`
	DueDate             *time.Time `json:"DueDate"`
	StartDate           *time.Time `json:"StartDate"`
	AssigneeID          *uint      `json:"AssigneeID"`
	TagIDs              []uint     `json:"TagIDs"`
	RepeatType          *string    `json:"RepeatType"`
	RepeatInterval      *int       `json:"RepeatInterval"`
	RepeatDaysOfWeek    *string    `json:"RepeatDaysOfWeek"`
	RepeatDaysOfMonth   *string    `json:"RepeatDaysOfMonth"`
	PointsPerCompletion *int       `json:"PointsPerCompletion"`
	IsCourseTask        *bool      `json:"IsCourseTask"`
	LinkedCourseID      *uint      `json:"LinkedCourseID"`
	DefaultNote         *string    `json:"DefaultNote"`
	TodoType            string     `json:"TodoType"`
	Items               []ItemReq  `json:"Items"` // 新增：前端传来的子任务列表
}

type UpdateItemReq struct {
	Title    string `json:"Title"`
	Metadata string `json:"Metadata"`
}

type BatchPostponeTodosReq struct {
	// 把 dueDate < BeforeDate 的任务顺延到 TargetDate
	BeforeDate time.Time `json:"BeforeDate" binding:"required"`
	TargetDate time.Time `json:"TargetDate" binding:"required"`
	// 可选：只顺延某个孩子，不传表示全部
	ChildUserID uint `json:"ChildUserID,omitempty"`
}

// ============ 模板 ============

type CreateTemplateReq struct {
	Title               string     `json:"Title" binding:"required"`
	Description         string     `json:"Description"`
	CategoryID          uint       `json:"CategoryID"`
	Priority            int        `json:"Priority"`
	AssigneeID          uint       `json:"AssigneeID" binding:"required"`
	TagIDs              []uint     `json:"TagIDs"`
	RepeatType          string     `json:"RepeatType" binding:"required"`
	RepeatInterval      int        `json:"RepeatInterval"`
	RepeatDaysOfWeek    string     `json:"RepeatDaysOfWeek"`
	RepeatDaysOfMonth   string     `json:"RepeatDaysOfMonth"`
	StartDate           *time.Time `json:"StartDate"`
	PointsPerCompletion int        `json:"PointsPerCompletion"`
	IsCourseTask        bool       `json:"IsCourseTask"`
	LinkedCourseID      uint       `json:"LinkedCourseID"`
	DefaultNote         string     `json:"DefaultNote"`
	TodoType            string     `json:"TodoType"` // normal / workout
	Items               []ItemReq  `json:"Items"`
}

type UpdateTemplateReq struct {
	Title               *string   `json:"Title"`
	Description         *string   `json:"Description"`
	CategoryID          *uint     `json:"CategoryID"`
	Priority            *int      `json:"Priority"`
	AssigneeID          *uint     `json:"AssigneeID"`
	TagIDs              []uint    `json:"TagIDs"`
	RepeatType          *string   `json:"RepeatType"`
	RepeatInterval      *int      `json:"RepeatInterval"`
	RepeatDaysOfWeek    *string   `json:"RepeatDaysOfWeek"`
	RepeatDaysOfMonth   *string   `json:"RepeatDaysOfMonth"`
	Active              *bool     `json:"Active"`
	PointsPerCompletion *int      `json:"PointsPerCompletion"`
	IsCourseTask        *bool     `json:"IsCourseTask"`
	LinkedCourseID      *uint     `json:"LinkedCourseID"`
	DefaultNote         *string   `json:"DefaultNote"`
	Items               []ItemReq `json:"Items"`
}

// ============ 附件 ============

type AttachmentResult struct {
	ID       uint   `json:"ID"`
	FileName string `json:"FileName"`
	FileSize int64  `json:"FileSize"`
	MimeType string `json:"MimeType"`
}

// ReorderAttachmentsReq 附件排序请求
type ReorderAttachmentsReq struct {
	AttachmentIDs []uint `json:"AttachmentIDs" binding:"required"`
}
