package workout

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestCalculateScore 锁定训练得分的核心公式：
//
//	分数 = 组数 × 有效次数 × 等级权重 × 修饰词倍率
//
// 其中 seconds 单位按"1 分钟 = 10 次"折算。
//
// 这个公式直接决定孩子训练多少积分、多少碎片，是所有奖励链路的上游。
func TestCalculateScore(t *testing.T) {
	tests := []struct {
		name     string // 业务场景描述
		level    int
		sets     int
		amount   int
		unit     string
		modifier string
		want     float64
	}{
		{
			name:  "1级3组×10次：3×10×1.0 = 30",
			level: 1, sets: 3, amount: 10, unit: "reps", modifier: "",
			want: 30,
		},
		{
			name:  "5级2组×10次·单侧：2×10×12.0×1.2 = 288",
			level: 5, sets: 2, amount: 10, unit: "reps", modifier: "left",
			want: 288,
		},
		{
			name:  "1级1组×60秒·加速：60秒=10次有效×1.0×0.8 = 8",
			level: 1, sets: 1, amount: 60, unit: "seconds", modifier: "fast",
			want: 8,
		},
		{
			name:  "未知等级按 1.0 兜底：1×10×1.0 = 10",
			level: 99, sets: 1, amount: 10, unit: "reps", modifier: "",
			want: 10,
		},
		{
			name:  "零次数：无论等级如何，结果都是 0",
			level: 3, sets: 0, amount: 0, unit: "reps", modifier: "",
			want: 0,
		},
		{
			name:  "10级1组×8次·弱：1×8×150×0.7 = 840",
			level: 10, sets: 1, amount: 8, unit: "reps", modifier: "weak",
			want: 840,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// 执行
			got := CalculateScore(tt.level, tt.sets, tt.amount, tt.unit, tt.modifier)
			// 断言（浮点误差 1e-9）
			assert.InDelta(t, tt.want, got, 1e-9)
		})
	}
}

// TestGetLevelWeight 验证等级权重表的读表逻辑：
// 1~10 级返回对应值，越界时兜底 1.0。
// 业务上"1~10"是六艺标准等级，多传/少传都不应 panic。
func TestGetLevelWeight(t *testing.T) {
	assert.Equal(t, 1.0, GetLevelWeight(1), "1级基准权重")
	assert.Equal(t, 150.0, GetLevelWeight(10), "10级最高权重")
	assert.Equal(t, 1.0, GetLevelWeight(0), "低于 1 级应兜底 1.0 不 panic")
	assert.Equal(t, 1.0, GetLevelWeight(11), "高于 10 级应兜底 1.0 不 panic")
}

// TestGetModifierMultiplier 验证修饰词倍率表：
// 单侧（左/右）1.2 倍、加速 0.8、弱 0.7、其他 1.0。
// 未知修饰词兜底 1.0 而不是 0，避免因脏数据把分数乘成 0。
func TestGetModifierMultiplier(t *testing.T) {
	cases := map[string]float64{
		"left":    1.2, // 单侧更难
		"right":   1.2,
		"fast":    0.8, // 加速完成，单次有效度打折
		"weak":    0.7,
		"":        1.0, // 标准
		"unknown": 1.0, // 未识别修饰词兜底
	}
	for mod, want := range cases {
		assert.Equal(t, want, GetModifierMultiplier(mod), "modifier=%q", mod)
	}
}

// TestGetMediumStandard 验证六艺各等级"中级标准"的读表：
// 已知动作 + 等级返回对应次数/单位；未知动作兜底 (10, reps)。
// "中级标准"用于生成热身组的次数参考值。
func TestGetMediumStandard(t *testing.T) {
	num, unit := GetMediumStandard("俯卧撑", 1)
	assert.Equal(t, 20, num, "1级俯卧撑中级标准 20 次")
	assert.Equal(t, "reps", unit)

	num, unit = GetMediumStandard("倒立撑", 1)
	assert.Equal(t, 60, num, "1级倒立撑是秒级动作，中级标准 60 秒")
	assert.Equal(t, "seconds", unit)

	num, unit = GetMediumStandard("不存在的动作", 1)
	assert.Equal(t, 10, num, "未知动作兜底 (10, reps)，避免热身组为空")
	assert.Equal(t, "reps", unit)
}

// TestIsUnilateral 验证"是否单侧动作"的判断：
// 单侧动作集合为 {俯卧撑, 深蹲, 引体向上, 倒立撑}，且仅等级 >= 7 才算。
// 业务含义：等级 7 是六艺动作首次进入单侧阶段的临界点。
func TestIsUnilateral(t *testing.T) {
	assert.True(t, IsUnilateral("俯卧撑", 7), "俯卧撑 7 级进入单侧阶段")
	assert.False(t, IsUnilateral("俯卧撑", 6), "6 级仍是双侧动作")
	assert.False(t, IsUnilateral("桥", 7), "桥不在单侧动作集合里")
}
