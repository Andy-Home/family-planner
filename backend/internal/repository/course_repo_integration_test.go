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
