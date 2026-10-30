//go:build integration

package repository_test

import (
	"testing"
	"time"

	"family-planner/backend/internal/model"
	"family-planner/backend/internal/repository"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestCourseRepo_ListWithFilter_Remaining 验证课时卡的"剩余课时"筛选：
//   - "low" 只返回 0 < remaining_hours <= 3 的课时卡
//   - "empty" 只返回 remaining_hours <= 0 的课时卡
//   - 周期卡（period）不参与 remaining 筛选，始终返回
//
// 业务规则：课程列表的"课时不足"提醒依赖这个过滤。
func TestCourseRepo_ListWithFilter_Remaining(t *testing.T) {
	repo := repository.NewCourseRepo(testDB)
	familyID := uint(200)

	// 准备：4 张课时卡（充足/低/空）+ 1 张周期卡
	require.NoError(t, testDB.Create(&model.Course{
		FamilyID: familyID, CourseName: "充足", CourseType: "hourly", RemainingHours: 10,
	}).Error)
	require.NoError(t, testDB.Create(&model.Course{
		FamilyID: familyID, CourseName: "低", CourseType: "hourly", RemainingHours: 2,
	}).Error)
	require.NoError(t, testDB.Create(&model.Course{
		FamilyID: familyID, CourseName: "空", CourseType: "hourly", RemainingHours: 0,
	}).Error)
	require.NoError(t, testDB.Create(&model.Course{
		FamilyID: familyID, CourseName: "周期卡", CourseType: "period",
		PeriodStart: ptrTime(time.Now()), PeriodEnd: ptrTime(time.Now().AddDate(1, 0, 0)),
	}).Error)

	// 执行 + 断言：low
	low, err := repo.ListWithFilter(familyID, 0, "low", "")
	require.NoError(t, err)
	require.Len(t, low, 1)
	assert.Equal(t, "低", low[0].CourseName)

	// 执行 + 断言：empty
	empty, err := repo.ListWithFilter(familyID, 0, "empty", "")
	require.NoError(t, err)
	require.Len(t, empty, 1)
	assert.Equal(t, "空", empty[0].CourseName)

	// 执行 + 断言：不过滤时周期卡也在
	all, err := repo.ListWithFilter(familyID, 0, "", "")
	require.NoError(t, err)
	assert.Len(t, all, 4, "不过滤时所有课程都应返回")
}

// TestCourseRepo_ConsumeHoursDirect_Atomicity 验证直接消耗课时的原子性：
// 创建交易 + 扣减 remaining_hours 必须在同一个操作里完成。
//
// 业务规则：余额不能变负，交易记录不能丢。
func TestCourseRepo_ConsumeHoursDirect_Atomicity(t *testing.T) {
	repo := repository.NewCourseRepo(testDB)
	familyID := uint(300)

	// 准备：一张 10 课时的卡
	course := &model.Course{
		FamilyID: familyID, CourseName: "英语", CourseType: "hourly",
		TotalHours: 10, RemainingHours: 10,
	}
	require.NoError(t, testDB.Create(course).Error)

	// 执行：消耗 3 课时
	err := repo.ConsumeHoursDirect(familyID, course.ID, 3, "消耗测试", 1, time.Now())
	require.NoError(t, err)

	// 断言 1：余额正确扣减
	var updated model.Course
	require.NoError(t, testDB.First(&updated, course.ID).Error)
	assert.Equal(t, 7.0, updated.RemainingHours, "10 - 3 = 7")

	// 断言 2：交易记录已写入
	var tx model.CourseTransaction
	require.NoError(t, testDB.Where("course_id = ?", course.ID).First(&tx).Error)
	assert.Equal(t, -3.0, tx.ChangeAmount)
	assert.Equal(t, "consume", tx.TransactionType)
}

func ptrTime(t time.Time) *time.Time { return &t }

// TestCourseRepo_Delete 验证删除课程时的级联处理：
//   - 课程本身软删除（默认查询看不到，Unscoped 能看到）
//   - 关联的交易记录被清理
//
// 业务规则：删课程必须连交易记录一起清，否则数据库里会积累"孤儿交易"。
func TestCourseRepo_Delete(t *testing.T) {
	repo := repository.NewCourseRepo(testDB)
	familyID := uint(800)

	// 准备：一门课程 + 2 条交易
	course := &model.Course{
		FamilyID: familyID, CourseName: "测试课", CourseType: "hourly",
		TotalHours: 10, RemainingHours: 10,
	}
	require.NoError(t, testDB.Create(course).Error)

	// ⚠️ 关键：TransactionDate 必须显式赋值，否则 MySQL 8.0 严格模式拒绝零日期
	require.NoError(t, testDB.Create(&model.CourseTransaction{
		CourseID: course.ID, ChangeAmount: 5, TransactionType: "add",
		PaidAmount: 500, TransactionDate: time.Now(),
	}).Error)
	require.NoError(t, testDB.Create(&model.CourseTransaction{
		CourseID: course.ID, ChangeAmount: -2, TransactionType: "consume",
		TransactionDate: time.Now(),
	}).Error)

	// 执行
	require.NoError(t, repo.Delete(familyID, course.ID))

	// 断言 1：默认查询看不到课程（软删除）
	var normalCount int64
	testDB.Model(&model.Course{}).Where("id = ?", course.ID).Count(&normalCount)
	assert.Equal(t, int64(0), normalCount, "默认查询应看不到软删除的课程")

	// 断言 2：Unscoped 能查到（确认是软删不是物理删）
	var unscopedCount int64
	testDB.Unscoped().Model(&model.Course{}).Where("id = ?", course.ID).Count(&unscopedCount)
	assert.Equal(t, int64(1), unscopedCount, "Unscoped 应能查到软删除的课程")

	// 断言 3：交易记录已被清理
	txs, err := repo.GetTransactions(course.ID)
	require.NoError(t, err)
	assert.Empty(t, txs, "交易记录应被清理，避免孤儿数据")
}

// TestCourseRepo_Restore 验证软删除恢复：
//   - Unscoped 能查到已删除的课程
//   - 恢复后默认查询能重新看到
//
// 业务规则：Restore 里必须用 Unscoped 才能查到软删除的记录，
// 漏了 Unscoped 会导致"恢复永远失败"。
func TestCourseRepo_Restore(t *testing.T) {
	repo := repository.NewCourseRepo(testDB)
	familyID := uint(900)

	// 准备：创建课程并软删除
	course := &model.Course{
		FamilyID: familyID, CourseName: "待恢复", CourseType: "hourly",
		TotalHours: 10, RemainingHours: 10,
	}
	require.NoError(t, testDB.Create(course).Error)
	require.NoError(t, testDB.Delete(&model.Course{}, course.ID).Error)

	// 断言前置状态：当前默认查询看不到
	var deletedCount int64
	testDB.Model(&model.Course{}).Where("id = ?", course.ID).Count(&deletedCount)
	assert.Equal(t, int64(0), deletedCount, "软删除后应查不到")

	// 执行恢复
	require.NoError(t, repo.Restore(familyID, course.ID))

	// 断言：能通过正常接口查回
	restored, err := repo.FindByID(familyID, course.ID)
	require.NoError(t, err, "恢复后应能正常查询")
	assert.Equal(t, "待恢复", restored.CourseName)
}

// TestCourseRepo_Update_FieldWhitelist 验证 Update 的字段白名单：
//   - 白名单内的字段（CourseName/Teacher/Location/TotalHours/...）能更新
//   - 白名单外的字段（FamilyID/CourseType/PeriodStart/PeriodEnd）**不能**被误改
//
// 业务规则：
//   - FamilyID 关系到数据隔离，绝不能因为一次 Update 就把课程"搬家"到别的家庭
//   - CourseType 决定走"课时卡"还是"周期卡"逻辑，不允许中途切换
//   - PeriodStart/PeriodEnd 是周期卡专属字段，课时卡不该被赋值
//
// 这是防止"前端传脏数据 → Update 覆盖 → 数据损坏"的防线。
func TestCourseRepo_Update_FieldWhitelist(t *testing.T) {
	repo := repository.NewCourseRepo(testDB)
	familyID := uint(1100)

	// 准备：一门课时卡，字段都填好
	original := &model.Course{
		FamilyID:       familyID,
		ChildUserID:    2,
		CourseName:     "原始名",
		CourseType:     "hourly",
		TotalHours:     10,
		RemainingHours: 8,
		PricePerHour:   100,
		TotalPrice:     1000,
		Teacher:        "张老师",
		Location:       "A 教室",
	}
	require.NoError(t, testDB.Create(original).Error)

	// 构造一次"恶意"更新：白名单外的字段也一起改
	periodStart := time.Now()
	update := &model.Course{}
	update.ID = original.ID
	update.CourseName = "新名字"         // ✅ 白名单内，应更新
	update.Teacher = "李老师"            // ✅ 白名单内，应更新
	update.Location = "B 教室"          // ✅ 白名单内，应更新
	update.FamilyID = 99999           // ❌ 白名单外，应忽略
	update.CourseType = "period"      // ❌ 白名单外，应忽略
	update.PeriodStart = &periodStart // ❌ 白名单外，应忽略
	update.ChildUserID = 777          // ✅ 白名单内（业务允许转课给孩子）

	// 执行
	require.NoError(t, repo.Update(update))

	// 断言：从数据库重新读
	var got model.Course
	require.NoError(t, testDB.First(&got, original.ID).Error)

	// 白名单内 → 应更新
	assert.Equal(t, "新名字", got.CourseName, "CourseName 在白名单内应更新")
	assert.Equal(t, "李老师", got.Teacher, "Teacher 在白名单内应更新")
	assert.Equal(t, "B 教室", got.Location, "Location 在白名单内应更新")
	assert.Equal(t, uint(777), got.ChildUserID, "ChildUserID 在白名单内应更新")

	// 白名单外 → 应保持原值
	assert.Equal(t, familyID, got.FamilyID, "FamilyID 不在白名单，不能跨家庭搬家")
	assert.Equal(t, "hourly", got.CourseType, "CourseType 不在白名单，不能中途切换课时卡/周期卡")
	assert.Nil(t, got.PeriodStart, "PeriodStart 不在白名单，课时卡不该被赋周期字段")
}
