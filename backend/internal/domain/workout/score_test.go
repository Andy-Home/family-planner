package workout

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCalculateScore(t *testing.T) {
	tests := []struct {
		name     string
		level    int
		sets     int
		amount   int
		unit     string
		modifier string
		want     float64
	}{
		{"基础-1级3组x10次", 1, 3, 10, "reps", "", 30},
		{"left 修饰 1.2 倍", 5, 2, 10, "reps", "left", 288},
		{"seconds 折算 1分钟=10次", 1, 1, 60, "seconds", "fast", 8},
		{"未知等级取 1.0 权重", 99, 1, 10, "reps", "", 10},
		{"零次数", 3, 0, 0, "reps", "", 0},
		{"weak 修饰 0.7 倍", 10, 1, 8, "reps", "weak", 840}, // 1*8*150*0.7
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := CalculateScore(tt.level, tt.sets, tt.amount, tt.unit, tt.modifier)
			assert.InDelta(t, tt.want, got, 1e-9)
		})
	}
}

func TestGetLevelWeight(t *testing.T) {
	assert.Equal(t, 1.0, GetLevelWeight(1))
	assert.Equal(t, 150.0, GetLevelWeight(10))
	assert.Equal(t, 1.0, GetLevelWeight(0))  // 越界
	assert.Equal(t, 1.0, GetLevelWeight(11)) // 越界
}

func TestGetModifierMultiplier(t *testing.T) {
	cases := map[string]float64{
		"left": 1.2, "right": 1.2, "fast": 0.8, "weak": 0.7,
		"": 1.0, "unknown": 1.0,
	}
	for mod, want := range cases {
		assert.Equal(t, want, GetModifierMultiplier(mod), "modifier=%q", mod)
	}
}

func TestGetMediumStandard(t *testing.T) {
	num, unit := GetMediumStandard("俯卧撑", 1)
	assert.Equal(t, 20, num)
	assert.Equal(t, "reps", unit)

	num, unit = GetMediumStandard("倒立撑", 1)
	assert.Equal(t, 60, num)
	assert.Equal(t, "seconds", unit)

	// 未知动作兜底
	num, unit = GetMediumStandard("不存在的动作", 1)
	assert.Equal(t, 10, num)
	assert.Equal(t, "reps", unit)
}

func TestIsUnilateral(t *testing.T) {
	assert.True(t, IsUnilateral("俯卧撑", 7))
	assert.False(t, IsUnilateral("俯卧撑", 6))
	assert.False(t, IsUnilateral("桥", 7)) // 不在名单内
}
