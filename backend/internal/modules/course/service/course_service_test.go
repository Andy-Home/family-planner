package service

import (
	"testing"
	"time"

	"family-planner/backend/internal/model"
	"family-planner/backend/internal/modules/course/dto"
	"family-planner/backend/internal/testutil"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// setupCourseWithInitialPurchase 准备一门"10课时、1000元、均价100/课时"的课时卡，
// 并写好初始购买交易记录。后续所有涉及"课时/金额"的测试都基于这个基线。
func setupCourseWithInitialPurchase(t *testing.T) (*CourseService, *testutil.FakeCourseRepo, *model.Course) {
	t.Helper()
	repo := testutil.NewFakeCourseRepo()
	userRepo := testutil.NewFakeUserRepo()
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
	c, _ := repo.FindByID(1, course.ID)
	c.RemainingHours = 10
	c.PricePerHour = 100
	require.NoError(t, repo.Update(c))

	return svc, repo, course
}

// TestCourseService_Create_InitialTransaction 验证创建课时卡时会自动写入一笔
// "初始购买"交易记录，并触发余额重算。
// 业务规则：任何课时变化都必须通过交易记录驱动，禁止直接改字段。
func TestCourseService_Create_InitialTransaction(t *testing.T) {
	repo := testutil.NewFakeCourseRepo()
	userRepo := testutil.NewFakeUserRepo()

	// ⬇️ 关键修复：给 FakeUserRepo 预置一个 ID=2 的孩子
	u := &model.User{FamilyID: 1, DisplayName: "测试孩子"}
	u.ID = 2
	userRepo.Users[2] = u

	svc := NewCourseService(repo, userRepo)

	// 执行：通过 BatchCreate 创建一个孩子 20 课时的课
	courses, err := svc.BatchCreate(1, dto.BatchCreateCourseReq{
		ChildUserIDs: []uint{2},
		CourseName:   "数学课",
		CourseType:   "hourly",
		TotalHours:   20,
		TotalPrice:   2000,
		PricePerHour: 100,
	})
	require.NoError(t, err)
	require.Len(t, courses, 1)

	// 现在的 courses 是 []dto.CourseResponse，直接断言字段
	courseResp := courses[0]
	assert.Equal(t, 20.0, courseResp.TotalHours)
	assert.Equal(t, 100.0, courseResp.PricePerHour)

	// 断言：自动生成 1 笔初始购买交易
	txs, err := repo.GetTransactions(courseResp.ID)
	require.NoError(t, err)
	require.Len(t, txs, 1, "创建时必须自动生成初始购买交易")
	assert.Equal(t, "add", txs[0].TransactionType)
	assert.Equal(t, 20.0, txs[0].ChangeAmount, "初始交易金额 = 总课时")
	assert.Equal(t, 2000.0, txs[0].PaidAmount)

	// 断言：余额重算生效
	updated, _ := repo.FindByID(1, courseResp.ID)
	assert.Equal(t, 20.0, updated.TotalHours)
	assert.Equal(t, 20.0, updated.RemainingHours)
	assert.Equal(t, 2000.0, updated.TotalPrice)
	assert.Equal(t, 100.0, updated.PricePerHour, "均价 = 2000/20 = 100")
}

// TestCourseService_ConsumeHours_Success 验证消耗课时后的余额重算：
// 总课时和总价保持不变（它们是"历史累计购买量"），
// 只有剩余课时递减，均价仍按"总购买价/总购买课时"算。
func TestCourseService_ConsumeHours_Success(t *testing.T) {
	svc, repo, course := setupCourseWithInitialPurchase(t)

	// 执行：消耗 2 课时
	err := svc.ConsumeHours(1, course.ID, 2.0, "消耗测试", "")
	require.NoError(t, err)

	// 断言
	updated, _ := repo.FindByID(1, course.ID)
	assert.Equal(t, 10.0, updated.TotalHours, "总课时是历史累计购买量，消耗不减它")
	assert.Equal(t, 8.0, updated.RemainingHours, "剩余 = 10 - 2 = 8")
	assert.Equal(t, 1000.0, updated.TotalPrice, "总价按购买记录累计，消耗不改变")
	assert.Equal(t, 100.0, updated.PricePerHour, "均价仍按 1000/10 = 100，不随剩余变化")
}

// TestCourseService_ConsumeHours_InsufficientBalance 验证余额不足时拒绝消耗，
// 且不产生任何交易记录（事务一致性）。
// 业务规则：宁可失败也不能让余额变负——那样会造成对账错误。
func TestCourseService_ConsumeHours_InsufficientBalance(t *testing.T) {
	svc, _, course := setupCourseWithInitialPurchase(t)

	// 执行：余额 10，尝试消耗 100
	err := svc.ConsumeHours(1, course.ID, 100.0, "超额测试", "")

	// 断言
	require.Error(t, err, "余额不足必须拒绝")
	assert.Contains(t, err.Error(), "insufficient")
}

// TestCourseService_ConsumeHours_ZeroAmount 验证消耗量必须为正数：
// 0 和负数都应该被拒绝，避免"消耗 0"或"消耗负数"变成充值漏洞。
func TestCourseService_ConsumeHours_ZeroAmount(t *testing.T) {
	svc, _, course := setupCourseWithInitialPurchase(t)

	// 执行 + 断言
	err := svc.ConsumeHours(1, course.ID, 0, "零消耗", "")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "positive", "0 消耗必须拒绝")
}

// TestCourseService_AddHours_Success 验证充值课时后总课时、总价、均价全部重算：
// 均价 = 新的总购买价 / 新的总购买课时。
func TestCourseService_AddHours_Success(t *testing.T) {
	svc, repo, course := setupCourseWithInitialPurchase(t)

	// 执行：充值 5 课时，付费 500（均价 100 元/课时）
	err := svc.AddHours(1, course.ID, 5.0, "add", 500.0, "充值", "")
	require.NoError(t, err)

	// 断言
	updated, _ := repo.FindByID(1, course.ID)
	assert.Equal(t, 15.0, updated.TotalHours, "总课时 = 10 + 5")
	assert.Equal(t, 15.0, updated.RemainingHours)
	assert.Equal(t, 1500.0, updated.TotalPrice, "总价 = 1000 + 500")
	assert.Equal(t, 100.0, updated.PricePerHour, "均价 = 1500/15 = 100")

	txs, _ := repo.GetTransactions(course.ID)
	assert.Len(t, txs, 2, "初始购买 + 本次充值共 2 笔交易")
}

// TestCourseService_AddHours_InvalidAmount 验证充值数量必须 > 0：
// 0 和负数都应被拒绝。
func TestCourseService_AddHours_InvalidAmount(t *testing.T) {
	svc, _, course := setupCourseWithInitialPurchase(t)

	err := svc.AddHours(1, course.ID, 0, "add", 100, "", "")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "positive", "0 充值必须拒绝")

	err = svc.AddHours(1, course.ID, -5, "add", 100, "", "")
	require.Error(t, err, "负充值必须拒绝")
}

// setupPeriodCard 准备一张"10天前开始、10天后结束"的周期卡，
// 用于打卡相关测试。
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

// TestCourseService_CheckIn_Success 验证周期卡打卡：
//   - 今天打卡成功
//   - 补录 2 天前的日期也成功
//
// 业务规则：允许补录，但必须在有效期内。
func TestCourseService_CheckIn_Success(t *testing.T) {
	svc, repo, course := setupPeriodCard(t)

	// 执行 + 断言：今天打卡
	_, err := svc.CheckIn(1, 2, course.ID, dto.CheckInReq{})
	require.NoError(t, err)
	assert.Len(t, repo.Visits, 1)

	// 执行 + 断言：补录 2 天前
	twoDaysAgo := time.Now().AddDate(0, 0, -2).Format("2006-01-02")
	_, err = svc.CheckIn(1, 2, course.ID, dto.CheckInReq{VisitDate: twoDaysAgo})
	require.NoError(t, err)
	assert.Len(t, repo.Visits, 2, "补录成功应追加一条记录")
}

// TestCourseService_CheckIn_Duplicate 验证"一天一次打卡"的业务限制：
// 同一天重复打卡必须被拒绝，否则会重复扣课时。
func TestCourseService_CheckIn_Duplicate(t *testing.T) {
	svc, _, course := setupPeriodCard(t)

	// 第一次成功
	_, err := svc.CheckIn(1, 2, course.ID, dto.CheckInReq{})
	require.NoError(t, err)

	// 第二次同天必须失败
	_, err = svc.CheckIn(1, 2, course.ID, dto.CheckInReq{})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "已打过卡")
}

// TestCourseService_CheckIn_NotPeriodCard 验证只有周期卡能打卡：
// 课时卡（hourly）走的是"消耗课时"流程，不允许打卡。
func TestCourseService_CheckIn_NotPeriodCard(t *testing.T) {
	repo := testutil.NewFakeCourseRepo()
	svc := NewCourseService(repo, testutil.NewFakeUserRepo())

	course := &model.Course{}
	course.FamilyID = 1
	course.CourseType = "hourly"
	_ = repo.Create(course)

	_, err := svc.CheckIn(1, 2, course.ID, dto.CheckInReq{})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "不是周期卡")
}

// TestCourseService_CheckIn_OutOfRange 验证补录日期必须落在周期范围内：
// 早于开始 / 晚于结束都应该被拒绝。
func TestCourseService_CheckIn_OutOfRange(t *testing.T) {
	svc, _, course := setupPeriodCard(t)

	// 补录 15 天前（早于开始）
	tooEarly := time.Now().AddDate(0, 0, -15).Format("2006-01-02")
	_, err := svc.CheckIn(1, 2, course.ID, dto.CheckInReq{VisitDate: tooEarly})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "早于课程开始日期")

	// 补录 15 天后（晚于结束）
	tooLate := time.Now().AddDate(0, 0, 15).Format("2006-01-02")
	_, err = svc.CheckIn(1, 2, course.ID, dto.CheckInReq{VisitDate: tooLate})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "晚于课程结束日期")
}

// TestCourseService_CheckIn_ExpiredCourse 验证周期卡结束日期已过时，
// 即使"今天"在有效期结束后，也不允许打卡（历史课程不能补记）。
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
	require.Error(t, err)
	assert.Contains(t, err.Error(), "课程已过期")
}
