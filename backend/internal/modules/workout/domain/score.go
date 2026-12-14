package workout

var LevelWeights = map[int]float64{
	1: 1.0, 2: 2.0, 3: 4.0, 4: 7.0, 5: 12.0,
	6: 20.0, 7: 33.0, 8: 55.0, 9: 90.0, 10: 150.0,
}

func GetLevelWeight(level int) float64 {
	if w, ok := LevelWeights[level]; ok {
		return w
	}
	return 1.0
}

func GetModifierMultiplier(modifier string) float64 {
	switch modifier {
	case "left", "right":
		return 1.2
	case "fast":
		return 0.8
	case "weak":
		return 0.7
	default:
		return 1.0
	}
}

// CalculateScore 支持单位区分：reps 直接计次；seconds 按 1分钟=10次 折算
func CalculateScore(level, sets, amount int, unit, modifier string) float64 {
	var effectiveReps float64
	if unit == "seconds" {
		effectiveReps = float64(amount) / 6.0
	} else {
		effectiveReps = float64(amount)
	}
	return float64(sets) * effectiveReps * GetLevelWeight(level) * GetModifierMultiplier(modifier)
}

// ExerciseStandard 动作标准
type ExerciseStandard struct {
	Level  int
	Medium int    // 中级标准数值
	Unit   string // reps / seconds
}

// ExerciseStandards 六艺各等级中级标准
var ExerciseStandards = map[string][]ExerciseStandard{
	"俯卧撑": {
		{1, 20, "reps"}, {2, 20, "reps"}, {3, 15, "reps"}, {4, 12, "reps"}, {5, 10, "reps"},
		{6, 10, "reps"}, {7, 10, "reps"}, {8, 8, "reps"}, {9, 8, "reps"}, {10, 8, "reps"},
	},
	"深蹲": {
		{1, 25, "reps"}, {2, 20, "reps"}, {3, 15, "reps"}, {4, 35, "reps"}, {5, 10, "reps"},
		{6, 10, "reps"}, {7, 10, "reps"}, {8, 10, "reps"}, {9, 10, "reps"}, {10, 10, "reps"},
	},
	"引体向上": {
		{1, 20, "reps"}, {2, 20, "reps"}, {3, 15, "reps"}, {4, 11, "reps"}, {5, 8, "reps"},
		{6, 8, "reps"}, {7, 7, "reps"}, {8, 6, "reps"}, {9, 5, "reps"}, {10, 3, "reps"},
	},
	"举腿": {
		{1, 25, "reps"}, {2, 20, "reps"}, {3, 15, "reps"}, {4, 15, "reps"}, {5, 10, "reps"},
		{6, 10, "reps"}, {7, 10, "reps"}, {8, 10, "reps"}, {9, 10, "reps"}, {10, 10, "reps"},
	},
	"桥": {
		{1, 25, "reps"}, {2, 20, "reps"}, {3, 15, "reps"}, {4, 15, "reps"}, {5, 15, "reps"},
		{6, 10, "reps"}, {7, 6, "reps"}, {8, 4, "reps"}, {9, 3, "reps"}, {10, 3, "reps"},
	},
	"倒立撑": {
		{1, 60, "seconds"}, {2, 30, "seconds"}, {3, 60, "seconds"}, {4, 10, "reps"}, {5, 10, "reps"},
		{6, 10, "reps"}, {7, 10, "reps"}, {8, 8, "reps"}, {9, 8, "reps"}, {10, 8, "reps"},
	},
}

// GetMediumStandard 获取动作某一等级的中级标准
func GetMediumStandard(exerciseName string, level int) (int, string) {
	list, ok := ExerciseStandards[exerciseName]
	if !ok {
		return 10, "reps"
	}
	for _, std := range list {
		if std.Level == level {
			return std.Medium, std.Unit
		}
	}
	return 10, "reps"
}

// IsUnilateral 判断是否为单侧动作（等级 >= 7 且属于特定动作）
func IsUnilateral(exerciseName string, level int) bool {
	if level < 7 {
		return false
	}
	unilateralExercises := map[string]bool{
		"俯卧撑": true, "深蹲": true, "引体向上": true, "倒立撑": true,
	}
	return unilateralExercises[exerciseName]
}
