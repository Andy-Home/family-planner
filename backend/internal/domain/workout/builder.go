package workout

// GeneratedSet 描述一个生成的组
type GeneratedSet struct {
	Level    int
	Sets     int
	Reps     int
	Unit     string
	Modifier string // "" / "left" / "right"
	IsWarmup bool
}

// IsUnilateral 判断是否为单侧动作（已在 score.go 中定义，这里直接复用）
// func IsUnilateral(exerciseName string, level int) bool { ... }

// BuildSetsForExercise 根据动作、最大等级、计划默认值，生成热身组和正式组
func BuildSetsForExercise(exerciseName string, maxLevel int, defaultSets int, defaultReps int, defaultUnit string) []GeneratedSet {
	var result []GeneratedSet

	// 1. 生成热身组 (固定 1 组)
	// 如果等级 >= 2，生成 N-1 级热身
	// 如果等级 >= 3，生成 N-2 级热身
	warmupLevels := []int{}
	if maxLevel >= 3 {
		warmupLevels = append(warmupLevels, maxLevel-2)
	}
	if maxLevel >= 2 {
		warmupLevels = append(warmupLevels, maxLevel-1)
	}

	for _, lv := range warmupLevels {
		reps, unit := GetMediumStandard(exerciseName, lv)

		// 判断这个热身等级是不是单侧
		if IsUnilateral(exerciseName, lv) {
			result = append(result, GeneratedSet{Level: lv, Sets: 1, Reps: reps, Unit: unit, Modifier: "left", IsWarmup: true})
			result = append(result, GeneratedSet{Level: lv, Sets: 1, Reps: reps, Unit: unit, Modifier: "right", IsWarmup: true})
		} else {
			result = append(result, GeneratedSet{Level: lv, Sets: 1, Reps: reps, Unit: unit, Modifier: "", IsWarmup: true})
		}
	}

	// 2. 生成正式组
	// 正式组按 defaultSets 数量拆分，每组独立
	isFormalUnilateral := IsUnilateral(exerciseName, maxLevel)

	for i := 0; i < defaultSets; i++ {
		if isFormalUnilateral {
			result = append(result, GeneratedSet{Level: maxLevel, Sets: 1, Reps: defaultReps, Unit: defaultUnit, Modifier: "left", IsWarmup: false})
			result = append(result, GeneratedSet{Level: maxLevel, Sets: 1, Reps: defaultReps, Unit: defaultUnit, Modifier: "right", IsWarmup: false})
		} else {
			result = append(result, GeneratedSet{Level: maxLevel, Sets: 1, Reps: defaultReps, Unit: defaultUnit, Modifier: "", IsWarmup: false})
		}
	}

	return result
}
