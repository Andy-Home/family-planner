package main

import (
	"fmt"
	"log"
	"regexp"
	"strconv"
	"strings"
	"time"

	"family-planner/backend/internal/model"

	"github.com/xuri/excelize/v2"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var (
	// 带等级的格式：（一）2 * 25 / （二）1 * 25 / （三）30
	patternWithLevel = regexp.MustCompile(`^（([一二三四五六七八九十]+)(左|右|快|弱)?）\s*(\d+)?\s*[*×]?\s*(\d+)?`)

	// 无等级但带组数×次数：2 * 23 / 1* 14 / 2  * 30（未连续）弱
	patternSetsReps = regexp.MustCompile(`^\s*(\d+)\s*[*×]\s*(\d+)\s*(?:（([^）]*)）)?\s*(弱|快|左|右)?\s*$`)

	// 纯数字：23
	patternNumberOnly = regexp.MustCompile(`^\s*(\d+)\s*$`)

	cnNumMap = map[string]int{
		"一": 1, "二": 2, "三": 3, "四": 4, "五": 5,
		"六": 6, "七": 7, "八": 8, "九": 9, "十": 10,
	}
	modifierMap = map[string]string{
		"左": "left", "右": "right", "快": "fast", "弱": "weak",
	}
	exerciseColumns = map[string]string{
		"B": "俯卧撑", "C": "举腿", "D": "引体向上",
		"E": "深蹲", "F": "桥", "G": "倒立撑",
	}
)

func main() {
	// TODO: 修改为实际数据库连接
	dsn := "family_user:root123456@tcp(192.168.194.215:3306)/family_planner?charset=utf8mb4&parseTime=True&loc=Local"
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("DB连接失败:", err)
	}

	f, err := excelize.OpenFile("./锻炼记录.xlsx")
	if err != nil {
		log.Fatal("打开Excel失败:", err)
	}
	defer func() { _ = f.Close() }()

	sheetName := "Sheet1"
	rows, err := f.GetRows(sheetName)
	if err != nil {
		log.Fatal("读取Sheet失败:", err)
	}

	// ========== 调试：打印前5行的第一列内容 ==========
	fmt.Println("========== 调试输出（前5行第一列） ==========")
	for i, row := range rows {
		if i >= 6 {
			break
		}
		if len(row) > 0 {
			fmt.Printf("Row %d: [%s] (len=%d)\n", i+1, row[0], len(row[0]))
		} else {
			fmt.Printf("Row %d: <空行>\n", i+1)
		}
	}
	fmt.Println("============================================")

	totalSessions := 0
	totalSets := 0
	skipped := []string{}

	for i, row := range rows {
		if i == 0 {
			continue
		}
		if len(row) < 1 || strings.TrimSpace(row[0]) == "" {
			continue
		}

		// ✅ 改用健壮的日期解析
		date, err := parseDate(row[0])
		if err != nil {
			log.Printf("⚠️ 跳过第 %d 行: [%s] - %v", i+1, row[0], err)
			continue
		}

		// 检查是否已存在该日期
		var existingSession model.WorkoutSession
		if err := db.Where("date = ?", date).First(&existingSession).Error; err == nil {
			log.Printf("跳过已存在日期: %s", date.Format("2006-01-02"))
			continue
		}

		session := model.WorkoutSession{
			UserID: 1,
			Date:   date,
			Note:   "Excel导入",
		}

		var sets []model.WorkoutSet
		for colLetter, exerciseName := range exerciseColumns {
			colIdx, _ := excelize.ColumnNameToNumber(colLetter)
			if colIdx-1 >= len(row) {
				continue
			}
			cellValue := strings.TrimSpace(row[colIdx-1])
			if cellValue == "" {
				continue
			}

			parsed, err := parseCell(cellValue, exerciseName)
			if err != nil {
				skipped = append(skipped, fmt.Sprintf("%s [%s]: %s (%v)",
					date.Format("2006-01-02"), exerciseName, cellValue, err))
				continue
			}
			sets = append(sets, parsed...)
		}

		if len(sets) == 0 {
			continue
		}

		session.Sets = sets
		if err := db.Create(&session).Error; err != nil {
			log.Printf("保存失败 %s: %v", date.Format("2006-01-02"), err)
			continue
		}
		totalSessions++
		totalSets += len(sets)
	}

	fmt.Printf("\n========== 导入完成 ==========\n")
	fmt.Printf("会话数: %d\n", totalSessions)
	fmt.Printf("记录数: %d\n", totalSets)
	if len(skipped) > 0 {
		fmt.Printf("\n未解析的动作片段 (%d条):\n", len(skipped))
		for _, s := range skipped {
			fmt.Println("  ", s)
		}
	}
}

// ==================== 日期解析 ====================

func parseDate(raw string) (time.Time, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return time.Time{}, fmt.Errorf("empty")
	}

	// 1. 中文日期格式：先去掉"星期X"部分
	// 例如 "2024年8月16日 星期五" → "2024年8月16日"
	cnDateRegex := regexp.MustCompile(`^(\d{4})年(\d{1,2})月(\d{1,2})日`)
	if m := cnDateRegex.FindStringSubmatch(raw); m != nil {
		year, _ := strconv.Atoi(m[1])
		month, _ := strconv.Atoi(m[2])
		day, _ := strconv.Atoi(m[3])
		return time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.Local), nil
	}

	// 2. 标准字符串格式
	formats := []string{
		"2006-01-02 15:04:05",
		"2006-01-02T15:04:05Z07:00",
		"2006-01-02 15:04",
		"2006-01-02",
		"2006/01/02 15:04:05",
		"2006/01/02",
		"01/02/2006",
		"1/2/2006",
	}
	for _, f := range formats {
		if t, err := time.Parse(f, raw); err == nil {
			return t, nil
		}
	}

	// 3. Excel 序列号兜底
	if serial, err := strconv.ParseFloat(raw, 64); err == nil && serial > 0 {
		return excelSerialToDate(serial), nil
	}

	return time.Time{}, fmt.Errorf("无法解析")
}

func excelSerialToDate(serial float64) time.Time {
	base := time.Date(1899, 12, 30, 0, 0, 0, 0, time.UTC)
	days := int(serial)
	frac := serial - float64(days)
	t := base.AddDate(0, 0, days)
	return t.Add(time.Duration(frac * 24 * float64(time.Hour)))
}

// ==================== 单元格解析 ====================

func parseCell(text, exerciseName string) ([]model.WorkoutSet, error) {
	parts := strings.Split(text, "+")
	var result []model.WorkoutSet
	lastLevel := 1

	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}

		// 1. 带等级格式
		if m := patternWithLevel.FindStringSubmatch(part); m != nil {
			levelStr := m[1]
			modifierStr := m[2]
			num1 := m[3]
			num2 := m[4]

			level, ok := cnNumMap[levelStr]
			if !ok {
				return nil, fmt.Errorf("未知等级: %s", levelStr)
			}
			lastLevel = level
			modifier := modifierMap[modifierStr]

			var sets, reps int
			if num2 != "" {
				sets, _ = strconv.Atoi(num1)
				reps, _ = strconv.Atoi(num2)
			} else if num1 != "" {
				sets = 1
				reps, _ = strconv.Atoi(num1)
			} else {
				continue
			}

			result = append(result, model.WorkoutSet{
				ExerciseName: exerciseName,
				Level:        level,
				Sets:         sets,
				Reps:         reps,
				Modifier:     modifier,
				OriginalText: part,
			})
			continue
		}

		// 2. 无等级，但格式是 "组数 * 次数"（可能带修饰词）
		if m := patternSetsReps.FindStringSubmatch(part); m != nil {
			sets, _ := strconv.Atoi(m[1])
			reps, _ := strconv.Atoi(m[2])
			innerNote := m[3] // 括号内文字，如"未连续"
			modifierStr := m[4]

			// 括号内的"弱"也算修饰词
			if modifierStr == "" && strings.Contains(innerNote, "弱") {
				modifierStr = "弱"
			}
			if modifierStr == "" && strings.Contains(innerNote, "快") {
				modifierStr = "快"
			}

			modifier := modifierMap[modifierStr]

			result = append(result, model.WorkoutSet{
				ExerciseName: exerciseName,
				Level:        lastLevel, // 继承上一组等级
				Sets:         sets,
				Reps:         reps,
				Modifier:     modifier,
				OriginalText: part,
			})
			continue
		}

		// 3. 纯数字（单组次数）
		if m := patternNumberOnly.FindStringSubmatch(part); m != nil {
			reps, _ := strconv.Atoi(m[1])
			result = append(result, model.WorkoutSet{
				ExerciseName: exerciseName,
				Level:        lastLevel,
				Sets:         1,
				Reps:         reps,
				OriginalText: part,
			})
			continue
		}

		return nil, fmt.Errorf("无法解析片段: %s", part)
	}
	return result, nil
}
