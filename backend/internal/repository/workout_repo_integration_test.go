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

// TestWorkoutRepo_GetTrend_JoinAcrossTables 验证 GetTrend 的跨表 JOIN：
//   - workout_sets JOIN workout_sessions
//   - 按 exercise_name 过滤
//   - 返回正确的 date / level / sets / reps
//
// 业务规则：训练趋势图的数据源，SQL 拼写错误会导致图表空白。
//
// 注意：GORM 从 MySQL 扫描出的数字是 int64，断言时用 EqualValues 自动转类型。
func TestWorkoutRepo_GetTrend_JoinAcrossTables(t *testing.T) {
	repo := repository.NewWorkoutRepo(testDB)
	familyID, userID := uint(400), uint(401)

	// 准备：一个 session + 两条 sets
	session := &model.WorkoutSession{
		FamilyID: familyID, UserID: userID,
		Date: time.Now(), Note: "测试",
	}
	require.NoError(t, testDB.Create(session).Error)
	require.NoError(t, testDB.Create(&model.WorkoutSet{
		SessionID: session.ID, ExerciseName: "俯卧撑",
		Level: 3, Sets: 4, Reps: 10, Unit: "reps",
	}).Error)
	require.NoError(t, testDB.Create(&model.WorkoutSet{
		SessionID: session.ID, ExerciseName: "深蹲",
		Level: 5, Sets: 3, Reps: 12, Unit: "reps",
	}).Error)

	// 执行：只查俯卧撑
	trend, err := repo.GetTrend(familyID, userID, false, "俯卧撑")
	require.NoError(t, err)

	// 断言：只返回俯卧撑的那条 set
	require.Len(t, trend, 1)
	// 用 EqualValues 做宽松比较：int64(3) 与 3 视为相等
	assert.EqualValues(t, 3, trend[0]["level"], "level = 3")
	assert.EqualValues(t, 4, trend[0]["sets"], "sets = 4")
	assert.EqualValues(t, 10, trend[0]["reps"], "reps = 10")
	assert.Equal(t, "reps", trend[0]["unit"])
}
