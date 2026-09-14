package util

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