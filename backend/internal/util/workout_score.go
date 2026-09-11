package util

// LevelWeights 囚徒健身十式等级权重
var LevelWeights = map[int]float64{
	1:  1.0,
	2:  1.5,
	3:  2.5,
	4:  4.0,
	5:  6.0,
	6:  10.0,
	7:  16.0,
	8:  25.0,
	9:  40.0,
	10: 60.0,
}

// GetLevelWeight 获取等级权重
func GetLevelWeight(level int) float64 {
	if w, ok := LevelWeights[level]; ok {
		return w
	}
	return 1.0
}

// GetModifierMultiplier 获取修饰词系数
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

// CalculateScore 计算单条记录积分
func CalculateScore(level, sets, reps int, modifier string) float64 {
	return float64(sets*reps) * GetLevelWeight(level) * GetModifierMultiplier(modifier)
}
