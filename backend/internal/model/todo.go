package model

import (
	"time"

	"gorm.io/gorm"
)

type Todo struct {
	gorm.Model
	ClientUUID          string     `gorm:"type:varchar(36);index;default:''" json:"ClientUUID"`
	FamilyID            uint       `gorm:"index;not null"`
	TemplateID          uint       `gorm:"index;default:0"`
	CreatorID           uint       `gorm:"index;not null"`
	AssigneeID          uint       `gorm:"index;not null"`
	Title               string     `gorm:"type:varchar(200);not null"`
	Description         string     `gorm:"type:text"`
	CategoryID          uint       `gorm:"index"`
	Priority            int        `gorm:"default:1"`
	DueDate             *time.Time `gorm:"index"`
	StartDate           *time.Time `gorm:"index" json:"StartDate"`
	Completed           bool       `gorm:"default:false;index"`
	PointsPerCompletion int        `gorm:"default:1"`
	PointsAwarded       bool       `gorm:"default:false"` // 是否已发放积分，防止刷分
	IsCourseTask        bool       `gorm:"default:false"`
	LinkedCourseID      uint       `gorm:"index;default:0"`
	DefaultNote         string     `gorm:"type:varchar(255)"`
	CompletedAt         *time.Time
	Abandoned           bool `gorm:"default:false;index"`
	AbandonedAt         *time.Time

	// 新增字段
	TodoType         string `gorm:"type:varchar(20);default:'normal'"` // normal / workout
	WorkoutSessionID uint   `gorm:"default:0"`                         // 锻炼完成后关联的运动记录
	SourcePlanID     uint   `gorm:"index;default:0"`
	SourcePlanDate   string `gorm:"type:varchar(10);default:''"` // YYYY-MM-DD，防止重复生成

	// 非持久字段
	HasAttachment bool          `gorm:"-" json:"HasAttachment"`
	Template      *TodoTemplate `gorm:"-" json:"Template,omitempty"`
	Items         []TodoItem    `gorm:"-" json:"Items,omitempty"` // 子任务列表

	Category *TodoCategory `gorm:"foreignKey:CategoryID"`
	Tags     []TodoTag     `gorm:"many2many:todo_tag_relations;"`
}

type TodoTag struct {
	gorm.Model
	ClientUUID string `gorm:"type:varchar(36);index;default:''" json:"ClientUUID"`
	FamilyID   uint   `gorm:"index;not null"`
	Name       string `gorm:"type:varchar(30);not null"`
	Color      string `gorm:"type:varchar(20)"`
}

type TodoCategory struct {
	gorm.Model
	ClientUUID string `gorm:"type:varchar(36);index;default:''" json:"ClientUUID"`
	FamilyID   uint   `gorm:"index;not null"`
	Name       string `gorm:"type:varchar(50);not null"`
	Color      string `gorm:"type:varchar(20)"`
	Icon       string `gorm:"type:varchar(20)"`
	SortOrder  int    `gorm:"default:0"`
	IsDefault  bool   `gorm:"default:false;index"`
}

// TodoTemplate 重复任务模板
type TodoTemplate struct {
	gorm.Model
	ClientUUID          string `gorm:"type:varchar(36);index;default:''" json:"ClientUUID"`
	FamilyID            uint   `gorm:"index;not null"`
	CreatorID           uint   `gorm:"index;not null"`
	AssigneeID          uint   `gorm:"index;not null"`
	Title               string `gorm:"type:varchar(200);not null"`
	Description         string `gorm:"type:text"`
	CategoryID          uint   `gorm:"index"`
	Priority            int    `gorm:"default:1"`
	RepeatType          string `gorm:"type:varchar(20);not null"` // daily/weekly/monthly/weekday/custom
	RepeatInterval      int    `gorm:"default:1"`                 // custom 时使用
	RepeatDaysOfWeek    string `gorm:"type:varchar(20)"`
	RepeatDaysOfMonth   string `gorm:"type:varchar(50)"`
	TagIDsJSON          string `gorm:"type:text"` // 标签 ID 列表 JSON
	Active              bool   `gorm:"default:true"`
	PointsPerCompletion int    `gorm:"default:1"`
	IsCourseTask        bool   `gorm:"default:false"`
	LinkedCourseID      uint   `gorm:"index;default:0"`
	DefaultNote         string `gorm:"type:varchar(255)"`
	TodoType            string `gorm:"type:varchar(20);default:'normal'"` // normal / workout
	ItemTemplate        string `gorm:"type:text"`                         // JSON: 子任务模板
}

// TodoItem 通用子任务
type TodoItem struct {
	gorm.Model
	ClientUUID  string `gorm:"type:varchar(36);index"`
	TodoID      uint   `gorm:"index;not null"`
	Title       string `gorm:"type:varchar(200);not null"`
	Completed   bool   `gorm:"default:false;index"`
	CompletedAt *time.Time
	SortOrder   int    `gorm:"default:0"`
	Metadata    string `gorm:"type:text"` // JSON: 不同场景的结构化数据（如锻炼动作）
}

type TodoAttachment struct {
	gorm.Model
	TodoID     uint   `gorm:"index;not null"`
	FamilyID   uint   `gorm:"index;not null"`
	FileName   string `gorm:"type:varchar(255);not null"` // 原始文件名（展示用）
	FilePath   string `gorm:"type:varchar(500);not null"` // 相对路径
	FileSize   int64  `gorm:"not null"`
	MimeType   string `gorm:"type:varchar(100)"`
	UploadedBy uint   `gorm:"not null"`
	SortOrder  int    `gorm:"default:0"`
}

// FragmentType 碎片类型
type FragmentType struct {
	gorm.Model
	FamilyID uint   `gorm:"index;not null"`
	Name     string `gorm:"type:varchar(50);not null"`
	Icon     string `gorm:"type:varchar(20)"`  // emoji，保留作 fallback
	IconURL  string `gorm:"type:varchar(500)"` // 图片路径（新增）
	Color    string `gorm:"type:varchar(20)"`
}

// FragmentRule 碎片规则（模板 → 碎片绑定）
type FragmentRule struct {
	gorm.Model
	FamilyID            uint `gorm:"index;not null"`
	TodoTemplateID      uint `gorm:"index;not null"`
	FragmentTypeID      uint `gorm:"index;not null"`
	AmountPerCompletion int  `gorm:"default:1"`
}

// FragmentLog 碎片流水
type FragmentLog struct {
	gorm.Model
	FamilyID       uint   `gorm:"index;not null"`
	ChildUserID    uint   `gorm:"index;not null"`
	FragmentTypeID uint   `gorm:"index;not null"`
	Amount         int    `gorm:"not null"`         // 正为获得，负为消耗
	SourceType     string `gorm:"type:varchar(20)"` // complete / redeem
	SourceID       uint   `gorm:"index"`
	Note           string `gorm:"type:varchar(255)"`
}

// RewardRedemptionRule 兑换规则
type RewardRedemptionRule struct {
	gorm.Model
	FamilyID       uint   `gorm:"index;not null"`
	FragmentTypeID uint   `gorm:"index;not null"`
	RewardName     string `gorm:"type:varchar(100);not null"`
	Tiers          string `gorm:"type:text"` // JSON: [{"cost":3,"amount":1},{"cost":5,"amount":2}]
	Active         bool   `gorm:"default:true"`
	RewardImage    string `gorm:"type:varchar(500)"` // 券图片，生成券时复制过去
}

// RewardCredit 券
type RewardCredit struct {
	gorm.Model
	ClientUUID  string `gorm:"type:varchar(36);index;default:''" json:"ClientUUID"`
	FamilyID    uint   `gorm:"index;not null"`
	ChildUserID uint   `gorm:"index;not null"`
	RuleID      uint   `gorm:"index;not null"`
	RewardName  string `gorm:"type:varchar(100);not null"`
	Status      string `gorm:"type:varchar(20);index;default:'available'"` // available / used / confirmed
	RewardImage string `gorm:"type:varchar(500)"`                          // 券图片
	IssuedAt    *time.Time
	UsedAt      *time.Time
	ConfirmedBy uint
	ConfirmedAt *time.Time
}

// 待确认
type PendingConsumption struct {
	gorm.Model
	FamilyID    uint       `gorm:"index;not null"`
	TodoID      uint       `gorm:"index;not null"`
	CourseID    uint       `gorm:"index;not null"`
	ChildUserID uint       `gorm:"index;not null"`
	Amount      float64    `gorm:"default:1"`
	Note        string     `gorm:"type:varchar(255)"`
	Status      string     `gorm:"type:varchar(20);index;default:'pending'"` // pending / confirmed / rejected
	CreatedBy   uint       `gorm:"not null"`
	CompletedAt *time.Time `gorm:"index"`
	ConfirmedBy uint
	ConfirmedAt *time.Time

	// 非持久字段
	TodoTitle  string `gorm:"-" json:"TodoTitle"`
	CourseName string `gorm:"-" json:"CourseName"`
	ChildName  string `gorm:"-" json:"ChildName"`
}
