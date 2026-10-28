package service

import (
	"testing"
	"time"

	"family-planner/backend/internal/dto"
	"family-planner/backend/internal/model"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ============ 辅助函数 ============

// 初始化一个已有 10 课时、1000 元购买记录的课程
func setupCourseWithInitialPurchase(t *testing.T) (*CourseService, *FakeCourseRepo, *model.Course) {
	t.Helper()
	repo := NewFakeCourseRepo()
	userRepo := &FakeUserRepo{Users: map[uint]*model.User{}}
	svc := NewCourseService(repo, userRepo)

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
	// 初始重算
	c, _ := repo.FindByID(1, course.ID)
	c.RemainingHours = 10
	c.PricePerHour = 100
	require.NoError(t, repo.Update(c))

	return svc, repo, course
}

// ============ 测试 ============

func TestCourseService_Create_InitialTransaction(t *testing.T) {
	repo := NewFakeCourseRepo()
	svc := NewCourseService(repo, &FakeUserRepo{Users: map[uint]*model.User{}})

	course, err := svc.Create(1, dto.CreateCourseReq{
		ChildUserID:  2,
		CourseName:   "数学课",
		TotalHours:   20,
		TotalPrice:   2000,
		PricePerHour: 100,
	})
	require.NoError(t, err)
	require.NotNil(t, course)

	// 创建后应自动生成 1 条初始交易
	txs, err := repo.GetTransactions(course.ID)
	require.NoError(t, err)
	require.Len(t, txs, 1)
	assert.Equal(t, "add", txs[0].TransactionType)
	assert.Equal(t, 20.0, txs[0].ChangeAmount)
	assert.Equal(t, 2000.0, txs[0].PaidAmount)

	// 课程余额应为创建时的值
	updated, _ := repo.FindByID(1, course.ID)
	assert.Equal(t, 20.0, updated.TotalHours)
	assert.Equal(t, 20.0, updated.RemainingHours)
	assert.Equal(t, 2000.0, updated.TotalPrice)
	assert.Equal(t, 100.0, updated.PricePerHour) // 2000/20
}

func TestCourseService_ConsumeHours_Success(t *testing.T) {
	svc, repo, course := setupCourseWithInitialPurchase(t)

	err := svc.ConsumeHours(1, course.ID, 2.0, "消耗测试", "")
	require.NoError(t, err)

	updated, _ := repo.FindByID(1, course.ID)
	assert.Equal(t, 10.0, updated.TotalHours)    // 总额不变
	assert.Equal(t, 8.0, updated.RemainingHours) // 10 - 2
	assert.Equal(t, 1000.0, updated.TotalPrice)  // 购买价不变
	assert.Equal(t, 100.0, updated.PricePerHour) // 1000/10，均价仍按总购买算
}

func TestCourseService_ConsumeHours_InsufficientBalance(t *testing.T) {
	svc, _, course := setupCourseWithInitialPurchase(t)

	// 余额只有 10，尝试消耗 100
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

	// 加 5 课时，付费 500（均价 100 元/课时）
	err := svc.AddHours(1, course.ID, 5.0, "add", 500.0, "充值", "")
	require.NoError(t, err)

	updated, _ := repo.FindByID(1, course.ID)
	assert.Equal(t, 15.0, updated.TotalHours) // 10 + 5
	assert.Equal(t, 15.0, updated.RemainingHours)
	assert.Equal(t, 1500.0, updated.TotalPrice)  // 1000 + 500
	assert.Equal(t, 100.0, updated.PricePerHour) // 1500/15 = 100

	// 应有 2 条交易：初始 add + 新增 add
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

// ============ CheckIn 周期卡打卡测试 ============

func setupPeriodCard(t *testing.T) (*CourseService, *FakeCourseRepo, *model.Course) {
	t.Helper()
	repo := NewFakeCourseRepo()
	userRepo := &FakeUserRepo{Users: map[uint]*model.User{}}
	svc := NewCourseService(repo, userRepo)

	now := time.Now()
	start := now.AddDate(0, 0, -10) // 10天前开始
	end := now.AddDate(0, 0, 10)    // 10天后结束

	// 避免字面量初始化内嵌字段报错，单独赋值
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

	// 场景 2：补录前天的打卡
	twoDaysAgo := time.Now().AddDate(0, 0, -2).Format("2006-01-02")
	_, err = svc.CheckIn(1, 2, course.ID, dto.CheckInReq{VisitDate: twoDaysAgo})
	require.NoError(t, err)
	assert.Len(t, repo.Visits, 2)
}

func TestCourseService_CheckIn_Duplicate(t *testing.T) {
	svc, _, course := setupPeriodCard(t)

	// 第一次成功
	_, err := svc.CheckIn(1, 2, course.ID, dto.CheckInReq{})
	require.NoError(t, err)

	// 第二次同一时间打，应该报错
	_, err = svc.CheckIn(1, 2, course.ID, dto.CheckInReq{})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "已打过卡")
}

func TestCourseService_CheckIn_NotPeriodCard(t *testing.T) {
	repo := NewFakeCourseRepo()
	svc := NewCourseService(repo, &FakeUserRepo{})

	// 创建一个 hourly 的课时卡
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

	// 场景 1：补录日期早于开始日期（15天前）
	tooEarly := time.Now().AddDate(0, 0, -15).Format("2006-01-02")
	_, err := svc.CheckIn(1, 2, course.ID, dto.CheckInReq{VisitDate: tooEarly})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "早于课程开始日期")

	// 场景 2：补录日期晚于结束日期（15天后）
	tooLate := time.Now().AddDate(0, 0, 15).Format("2006-01-02")
	_, err = svc.CheckIn(1, 2, course.ID, dto.CheckInReq{VisitDate: tooLate})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "晚于课程结束日期")
}

func TestCourseService_CheckIn_ExpiredCourse(t *testing.T) {
	repo := NewFakeCourseRepo()
	svc := NewCourseService(repo, &FakeUserRepo{})

	// 创建一个已经过期的课程（昨天结束）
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
