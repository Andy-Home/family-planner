package service

var LevelThresholds = []int{
	0, 100, 250, 450, 700, 1000, 1400, 1900, 2500, 3200, 4000, 5000,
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
	return LevelThresholds[level]
}
