package service

import (
	"testing"
	"time"

	"family-planner/backend/internal/dto"
	"family-planner/backend/internal/model"
	"family-planner/backend/internal/testutil" // ⬅️ 新增

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ============ 辅助函数 ============

func setupCourseWithInitialPurchase(t *testing.T) (*CourseService, *testutil.FakeCourseRepo, *model.Course) {
	t.Helper()
	repo := testutil.NewFakeCourseRepo()    // ⬅️ 加 testutil.
	userRepo := testutil.NewFakeUserRepo()  // ⬅️ 加 testutil.
	svc := NewCourseService(repo, userRepo) // ⬅️ 不加 testutil.

	course := &model.Course{
		FamilyID:    1,
		ChildUserID: 2,
		CourseName:  "英语课",
		CourseType:  "hourly",
		TotalHours:  10,
		TotalPrice:  1000,
	}
	require.NoError(t, repo.Create(course))
	require.NoError(t, repo.CreateTransaction(&model.CourseTransaction{
		CourseID:        course.ID,
		ChangeAmount:    10,
		TransactionType: "add",
		PaidAmount:      1000,
		TransactionDate: time.Now(),
	}))
	c, _ := repo.FindByID(1, course.ID)
	c.RemainingHours = 10
	c.PricePerHour = 100
	require.NoError(t, repo.Update(c))

	return svc, repo, course
}

// ============ 测试（保持原有逻辑） ============

func TestCourseService_Create_InitialTransaction(t *testing.T) {
	repo := testutil.NewFakeCourseRepo()
	svc := NewCourseService(repo, testutil.NewFakeUserRepo()) // ⬅️ 改

	course, err := svc.Create(1, dto.CreateCourseReq{
		ChildUserID:  2,
		CourseName:   "数学课",
		TotalHours:   20,
		TotalPrice:   2000,
		PricePerHour: 100,
	})
	require.NoError(t, err)
	require.NotNil(t, course)

	txs, err := repo.GetTransactions(course.ID)
	require.NoError(t, err)
	require.Len(t, txs, 1)
	assert.Equal(t, "add", txs[0].TransactionType)
	assert.Equal(t, 20.0, txs[0].ChangeAmount)
	assert.Equal(t, 2000.0, txs[0].PaidAmount)

	updated, _ := repo.FindByID(1, course.ID)
	assert.Equal(t, 20.0, updated.TotalHours)
	assert.Equal(t, 20.0, updated.RemainingHours)
	assert.Equal(t, 2000.0, updated.TotalPrice)
	assert.Equal(t, 100.0, updated.PricePerHour)
}

func TestCourseService_ConsumeHours_Success(t *testing.T) {
	svc, repo, course := setupCourseWithInitialPurchase(t)

	err := svc.ConsumeHours(1, course.ID, 2.0, "消耗测试", "")
	require.NoError(t, err)

	updated, _ := repo.FindByID(1, course.ID)
	assert.Equal(t, 10.0, updated.TotalHours)
	assert.Equal(t, 8.0, updated.RemainingHours)
	assert.Equal(t, 1000.0, updated.TotalPrice)
	assert.Equal(t, 100.0, updated.PricePerHour)
}

func TestCourseService_ConsumeHours_InsufficientBalance(t *testing.T) {
	svc, _, course := setupCourseWithInitialPurchase(t)

	err := svc.ConsumeHours(1, course.ID, 100.0, "超额测试", "")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "insufficient")
}

func TestCourseService_ConsumeHours_ZeroAmount(t *testing.T) {
	svc, _, course := setupCourseWithInitialPurchase(t)

	err := svc.ConsumeHours(1, course.ID, 0, "零消耗", "")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "positive")
}

func TestCourseService_AddHours_Success(t *testing.T) {
	svc, repo, course := setupCourseWithInitialPurchase(t)

	err := svc.AddHours(1, course.ID, 5.0, "add", 500.0, "充值", "")
	require.NoError(t, err)

	updated, _ := repo.FindByID(1, course.ID)
	assert.Equal(t, 15.0, updated.TotalHours)
	assert.Equal(t, 15.0, updated.RemainingHours)
	assert.Equal(t, 1500.0, updated.TotalPrice)
	assert.Equal(t, 100.0, updated.PricePerHour)

	txs, _ := repo.GetTransactions(course.ID)
	assert.Len(t, txs, 2)
}

func TestCourseService_AddHours_InvalidAmount(t *testing.T) {
	svc, _, course := setupCourseWithInitialPurchase(t)

	err := svc.AddHours(1, course.ID, 0, "add", 100, "", "")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "positive")

	err = svc.AddHours(1, course.ID, -5, "add", 100, "", "")
	assert.Error(t, err)
}

// ============ CheckIn 相关测试（保持不变，但 setupPeriodCard 需要改） ============

func setupPeriodCard(t *testing.T) (*CourseService, *testutil.FakeCourseRepo, *model.Course) {
	t.Helper()
	repo := testutil.NewFakeCourseRepo()
	userRepo := testutil.NewFakeUserRepo()
	svc := NewCourseService(repo, userRepo)

	now := time.Now()
	start := now.AddDate(0, 0, -10)
	end := now.AddDate(0, 0, 10)

	course := &model.Course{}
	course.FamilyID = 1
	course.ChildUserID = 2
	course.CourseName = "游泳课"
	course.CourseType = "period"
	course.PeriodStart = &start
	course.PeriodEnd = &end

	require.NoError(t, repo.Create(course))
	return svc, repo, course
}

func TestCourseService_CheckIn_Success(t *testing.T) {
	svc, repo, course := setupPeriodCard(t)

	// 场景 1：今天打卡
	_, err := svc.CheckIn(1, 2, course.ID, dto.CheckInReq{})
	require.NoError(t, err)
	assert.Len(t, repo.Visits, 1)

	twoDaysAgo := time.Now().AddDate(0, 0, -2).Format("2006-01-02")
	_, err = svc.CheckIn(1, 2, course.ID, dto.CheckInReq{VisitDate: twoDaysAgo})
	require.NoError(t, err)
	assert.Len(t, repo.Visits, 2)
}

func TestCourseService_CheckIn_Duplicate(t *testing.T) {
	svc, _, course := setupPeriodCard(t)

	_, err := svc.CheckIn(1, 2, course.ID, dto.CheckInReq{})
	require.NoError(t, err)

	_, err = svc.CheckIn(1, 2, course.ID, dto.CheckInReq{})
	require.Error(t, err) // ⬅️ 先断言 err 非 nil，避免 nil panic
	assert.Contains(t, err.Error(), "已打过卡")
}

func TestCourseService_CheckIn_NotPeriodCard(t *testing.T) {
	repo := testutil.NewFakeCourseRepo()
	svc := NewCourseService(repo, testutil.NewFakeUserRepo())

	course := &model.Course{}
	course.FamilyID = 1
	course.CourseType = "hourly"
	_ = repo.Create(course)

	_, err := svc.CheckIn(1, 2, course.ID, dto.CheckInReq{})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "不是周期卡")
}

func TestCourseService_CheckIn_OutOfRange(t *testing.T) {
	svc, _, course := setupPeriodCard(t)

	tooEarly := time.Now().AddDate(0, 0, -15).Format("2006-01-02")
	_, err := svc.CheckIn(1, 2, course.ID, dto.CheckInReq{VisitDate: tooEarly})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "早于课程开始日期")

	tooLate := time.Now().AddDate(0, 0, 15).Format("2006-01-02")
	_, err = svc.CheckIn(1, 2, course.ID, dto.CheckInReq{VisitDate: tooLate})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "晚于课程结束日期")
}

func TestCourseService_CheckIn_ExpiredCourse(t *testing.T) {
	repo := testutil.NewFakeCourseRepo()
	svc := NewCourseService(repo, testutil.NewFakeUserRepo())

	pastEnd := time.Now().AddDate(0, 0, -1)
	pastStart := time.Now().AddDate(0, 0, -10)
	course := &model.Course{}
	course.FamilyID = 1
	course.CourseType = "period"
	course.PeriodStart = &pastStart
	course.PeriodEnd = &pastEnd
	_ = repo.Create(course)

	_, err := svc.CheckIn(1, 2, course.ID, dto.CheckInReq{})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "课程已过期")
}
