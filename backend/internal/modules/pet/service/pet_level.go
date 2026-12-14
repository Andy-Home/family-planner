package service

// LevelThresholds 等级经验阈值
// Level 1: 0~99
// Level 2: 100~249
// Level 3: 250~449
// ...
var LevelThresholds = []int{
	0,    // Lv.1
	100,  // Lv.2
	250,  // Lv.3
	450,  // Lv.4
	700,  // Lv.5
	1000, // Lv.6
	1400, // Lv.7
	1900, // Lv.8
	2500, // Lv.9
	3200, // Lv.10
	4000, // Lv.11
	5000, // Lv.12
}

func CalcLevel(exp int) int {
	for i := len(LevelThresholds) - 1; i >= 0; i-- {
		if exp >= LevelThresholds[i] {
			return i + 1
		}
	}
	return 1
}

func ExpToNextLevel(level int) int {
	if level >= len(LevelThresholds) {
		return LevelThresholds[len(LevelThresholds)-1]
	}
	return LevelThresholds[level] // 下一级的阈值
}
