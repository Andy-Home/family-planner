//go:build integration

package repository_test

import (
	"testing"
	"time"

	"family-planner/backend/internal/model"
	"family-planner/backend/internal/modules/workout/repository"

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

// TestWorkoutRepo_FindLastSetsByExercise 验证"上次训练记录"的查询：
//   - 跨表 JOIN workout_sets + workout_sessions
//   - 按 session.date 取"最近一次包含该动作的 session"
//   - 返回该 session 下该动作的所有 set（按 id 升序）
//   - 无历史记录时返回 (nil, nil)，而不是报错
//
// 业务规则：决定生成下一次训练时"热身组继承哪次数据"。
// 如果误取了更早的 session，热身组等级就错了。
func TestWorkoutRepo_FindLastSetsByExercise(t *testing.T) {
	repo := repository.NewWorkoutRepo(testDB)
	familyID, userID := uint(1000), uint(1001)

	t.Run("无历史记录返回 nil, nil", func(t *testing.T) {
		sets, err := repo.FindLastSetsByExercise(familyID, userID, "俯卧撑")
		require.NoError(t, err, "无历史记录不应报错，应返回 nil, nil")
		assert.Nil(t, sets)
	})

	// 准备：上周的 session（只有深蹲）+ 本周的 session（俯卧撑 ×2 + 深蹲 ×1）
	oldSession := &model.WorkoutSession{
		FamilyID: familyID, UserID: userID,
		Date: time.Now().AddDate(0, 0, -7), Note: "上周",
	}
	require.NoError(t, testDB.Create(oldSession).Error)
	require.NoError(t, testDB.Create(&model.WorkoutSet{
		SessionID: oldSession.ID, ExerciseName: "深蹲",
		Level: 3, Sets: 3, Reps: 10, Unit: "reps",
	}).Error)

	newSession := &model.WorkoutSession{
		FamilyID: familyID, UserID: userID,
		Date: time.Now(), Note: "本周",
	}
	require.NoError(t, testDB.Create(newSession).Error)
	require.NoError(t, testDB.Create(&model.WorkoutSet{
		SessionID: newSession.ID, ExerciseName: "俯卧撑",
		Level: 4, Sets: 4, Reps: 8, Unit: "reps",
	}).Error)
	require.NoError(t, testDB.Create(&model.WorkoutSet{
		SessionID: newSession.ID, ExerciseName: "俯卧撑",
		Level: 4, Sets: 1, Reps: 6, Unit: "reps", Modifier: "left",
	}).Error)
	require.NoError(t, testDB.Create(&model.WorkoutSet{
		SessionID: newSession.ID, ExerciseName: "深蹲",
		Level: 4, Sets: 3, Reps: 10, Unit: "reps",
	}).Error)

	t.Run("返回最近一次该动作的所有 set", func(t *testing.T) {
		sets, err := repo.FindLastSetsByExercise(familyID, userID, "俯卧撑")
		require.NoError(t, err)
		require.Len(t, sets, 2, "应返回本周 session 里俯卧撑的 2 条 set")
		assert.Equal(t, 4, sets[0].Level, "返回的是本周的 level 4，不是上周的")
		assert.Equal(t, "left", sets[1].Modifier, "单侧组应在第二条（按 id 升序）")
	})

	t.Run("其他动作取各自最近的 session", func(t *testing.T) {
		sets, err := repo.FindLastSetsByExercise(familyID, userID, "深蹲")
		require.NoError(t, err)
		require.Len(t, sets, 1, "深蹲在本周和上周都有，应取本周的 1 条")
		assert.Equal(t, 4, sets[0].Level, "本周深蹲是 level 4，不是上周的 level 3")
	})
}
