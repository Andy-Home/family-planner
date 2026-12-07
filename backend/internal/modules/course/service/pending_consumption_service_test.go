package service

import (
	"testing"
	"time"

	"family-planner/backend/internal/model"
	"family-planner/backend/internal/testutil"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// setupConfirmService 准备"一条待确认记录 + 一门课程"的环境。
// 课程类型由 courseType 决定（hourly 或 period）。
//
// 注意：PendingConsumption 内嵌 gorm.Model，CreatedAt 是提升字段，
// Go 1.26 及更早版本**不能**在结构体字面量里直接赋值，必须拆开写。
func setupConfirmService(t *testing.T, courseType string) (
	*PendingConsumptionService,
	*testutil.FakePendingConsumptionRepo,
	*testutil.FakeCourseRepo,
	*model.PendingConsumption,
	*model.Course,
) {
	t.Helper()

	pendingRepo := testutil.NewFakePendingConsumptionRepo()
	courseRepo := testutil.NewFakeCourseRepo()
	todoRepo := testutil.NewFakeTodoRepo()
	userRepo := testutil.NewFakeUserRepo()
	svc := NewPendingConsumptionService(pendingRepo, courseRepo, todoRepo, userRepo)

	// 课程
	course := &model.Course{
		FamilyID:    1,
		ChildUserID: 2,
		CourseName:  "英语课",
		CourseType:  courseType,
	}
	if courseType == "hourly" {
		course.TotalHours = 10
		course.RemainingHours = 10
	} else {
		now := time.Now()
		start := now.AddDate(0, 0, -10)
		end := now.AddDate(0, 0, 10)
		course.PeriodStart = &start
		course.PeriodEnd = &end
	}
	require.NoError(t, courseRepo.Create(course))

	// 待确认记录：CreatedAt 是 gorm.Model 提升字段，拆开赋值
	completed := time.Now()
	pending := &model.PendingConsumption{
		FamilyID:    1,
		TodoID:      100,
		CourseID:    course.ID,
		ChildUserID: 2,
		Amount:      2,
		Note:        "上课",
		Status:      "pending",
		CompletedAt: &completed,
	}
	pending.CreatedAt = time.Now() // ⬅️ 单独赋值，绕开字面量限制
	require.NoError(t, pendingRepo.Create(pending))

	return svc, pendingRepo, courseRepo, pending, course
}

// TestConfirm_HourlyCard 验证课时卡确认：
//   - 消耗 pending.Amount 课时
//   - 写入一条 consume 交易
//   - pending.Status 改为 confirmed
//
// 业务规则：课时卡"确认=扣课时"，这是财务核心路径。
func TestConfirm_HourlyCard(t *testing.T) {
	svc, pendingRepo, courseRepo, pending, course := setupConfirmService(t, "hourly")

	err := svc.Confirm(1, 9, pending.ID)
	require.NoError(t, err)

	// 断言 1：课时被扣
	updatedCourse, _ := courseRepo.FindByID(1, course.ID)
	assert.Equal(t, 8.0, updatedCourse.RemainingHours, "10 - 2 = 8")

	// 断言 2：交易记录写入
	txs, _ := courseRepo.GetTransactions(course.ID)
	require.Len(t, txs, 1)
	assert.Equal(t, -2.0, txs[0].ChangeAmount, "消耗是负数")
	assert.Equal(t, "consume", txs[0].TransactionType)

	// 断言 3：状态已确认
	updatedPending, _ := pendingRepo.FindByID(1, pending.ID)
	assert.Equal(t, "confirmed", updatedPending.Status)
	assert.Equal(t, uint(9), updatedPending.ConfirmedBy, "记录核销人")
	assert.NotNil(t, updatedPending.ConfirmedAt, "记录核销时间")
}

// TestConfirm_PeriodCard 验证周期卡确认：
//   - 创建一条 CourseVisit（打卡记录）
//   - 不扣课时（周期卡没有课时概念）
//
// 业务规则：周期卡"确认=打卡"，与课时卡是两条不同的链路。
func TestConfirm_PeriodCard(t *testing.T) {
	svc, _, courseRepo, pending, course := setupConfirmService(t, "period")

	err := svc.Confirm(1, 9, pending.ID)
	require.NoError(t, err)

	// 断言：创建了一条 visit
	require.Len(t, courseRepo.Visits, 1)
	assert.Equal(t, course.ID, courseRepo.Visits[0].CourseID)
	assert.Equal(t, uint(2), courseRepo.Visits[0].ChildUserID)
	assert.Equal(t, "todo", courseRepo.Visits[0].SourceType, "来源是待办触发的打卡")

	// 断言：没有产生交易（周期卡不扣课时）
	txs, _ := courseRepo.GetTransactions(course.ID)
	assert.Empty(t, txs, "周期卡不写课时交易")
}

// TestConfirm_PeriodCard_DuplicateVisit 验证周期卡"同一天重复打卡"的幂等性：
// 如果当天已有打卡记录，则不再新建（避免重复扣次数/重复统计）。
func TestConfirm_PeriodCard_DuplicateVisit(t *testing.T) {
	svc, _, courseRepo, pending, course := setupConfirmService(t, "period")

	// 预先在同一天插入一条 visit
	visitDate := time.Now()
	require.NoError(t, courseRepo.CreateVisit(&model.CourseVisit{
		FamilyID:    1,
		CourseID:    course.ID,
		ChildUserID: 2,
		VisitDate:   visitDate,
		SourceType:  "manual",
	}))

	err := svc.Confirm(1, 9, pending.ID)
	require.NoError(t, err, "重复打卡不应报错")

	// 断言：仍然只有 1 条 visit（幂等）
	assert.Len(t, courseRepo.Visits, 1, "同日重复打卡应幂等，不新增记录")
}

// TestConfirm_AlreadyConfirmed 验证重复确认被拒绝：
// 已经是 confirmed 状态的记录，再次确认必须报错。
//
// 业务规则：防止"家长误点两次确认"，导致重复扣课时或重复发积分。
func TestConfirm_AlreadyConfirmed(t *testing.T) {
	svc, pendingRepo, _, pending, _ := setupConfirmService(t, "hourly")

	// 第一次确认
	require.NoError(t, svc.Confirm(1, 9, pending.ID))

	// 手动改回 pending 验证不行——要从 confirmed 状态再调一次
	// 但 pending 已被 Update，重新读一次
	_, _ = pendingRepo.FindByID(1, pending.ID)

	// 第二次确认
	err := svc.Confirm(1, 9, pending.ID)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "已处理")
}

// TestConfirm_NotFound 验证记录不存在时返回错误，而不是静默成功。
func TestConfirm_NotFound(t *testing.T) {
	svc, _, _, _, _ := setupConfirmService(t, "hourly")

	err := svc.Confirm(1, 9, 99999)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "不存在")
}
