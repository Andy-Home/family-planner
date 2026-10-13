package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	"family-planner/backend/internal/model"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// ============ JSON 结构 ============

type SessionJSON struct {
	ID        uint      `json:"ID"`
	CreatedAt string    `json:"CreatedAt"`
	UpdatedAt string    `json:"UpdatedAt"`
	UserID    uint      `json:"UserID"`
	Date      string    `json:"Date"`
	Note      string    `json:"Note"`
	Sets      []SetJSON `json:"Sets"`
}

type SetJSON struct {
	ID           uint   `json:"ID"`
	SessionID    uint   `json:"SessionID"`
	ExerciseName string `json:"ExerciseName"`
	Level        int    `json:"Level"`
	Sets         int    `json:"Sets"`
	Reps         int    `json:"Reps"`
	Unit         string `json:"Unit"`
	Modifier     string `json:"Modifier"`
	OriginalText string `json:"OriginalText"`
}

// ============ 参数 ============

var (
	dsnFlag       = flag.String("dsn", "", "MySQL DSN")
	familyIDFlag  = flag.Uint("family", 0, "目标家庭 ID")
	userIDFlag    = flag.Uint("user", 0, "目标用户 ID（这些锻炼记录归谁）")
	fileFlag      = flag.String("file", "./data.json", "锻炼记录 JSON 路径")
	dryRunFlag    = flag.Bool("dry-run", false, "只检查，不写入")
	skipExistFlag = flag.Bool("skip-exist", true, "跳过已存在相同日期的记录")
)

func main() {
	flag.Parse()

	if *dsnFlag == "" || *familyIDFlag == 0 || *userIDFlag == 0 {
		fmt.Println("用法示例：")
		fmt.Println("  go run ./cmd/import-workouts-json \\")
		fmt.Println("    -dsn 'family_user:pwd@tcp(127.0.0.1:3307)/family_planner?charset=utf8mb4&parseTime=True&loc=Local' \\")
		fmt.Println("    -family 1 -user 2 \\")
		fmt.Println("    -file ./data.json")
		fmt.Println()
		flag.PrintDefaults()
		os.Exit(1)
	}

	// 读 JSON
	data, err := os.ReadFile(*fileFlag)
	if err != nil {
		log.Fatal("读取文件失败:", err)
	}
	var sessions []SessionJSON
	if err := json.Unmarshal(data, &sessions); err != nil {
		log.Fatal("解析 JSON 失败:", err)
	}
	fmt.Printf("已加载 %d 条锻炼记录\n", len(sessions))

	// 统计
	totalSets := 0
	dateMin, dateMax := "", ""
	for _, s := range sessions {
		totalSets += len(s.Sets)
		d := s.Date
		if dateMin == "" || d < dateMin {
			dateMin = d
		}
		if dateMax == "" || d > dateMax {
			dateMax = d
		}
	}
	fmt.Printf("共 %d 组动作，时间范围：%s ~ %s\n", totalSets, dateMin[:10], dateMax[:10])

	if *dryRunFlag {
		fmt.Println("\n=== DRY RUN，未写入数据库 ===")
		printSummary(sessions)
		return
	}

	// 连数据库
	db, err := gorm.Open(mysql.Open(*dsnFlag), &gorm.Config{})
	if err != nil {
		log.Fatal("连接数据库失败:", err)
	}

	// 校验用户
	var user model.User
	if err := db.First(&user, *userIDFlag).Error; err != nil {
		log.Fatalf("用户 ID=%d 不存在: %v", *userIDFlag, err)
	}
	if user.FamilyID != *familyIDFlag {
		log.Fatalf("用户 ID=%d 不属于家庭 ID=%d（实际属于 %d）",
			*userIDFlag, *familyIDFlag, user.FamilyID)
	}
	fmt.Printf("✓ 目标用户：%s（ID=%d，家庭=%d）\n", user.DisplayName, user.ID, user.FamilyID)

	// 导入
	successSessions := 0
	successSets := 0
	skipped := 0

	err = db.Transaction(func(tx *gorm.DB) error {
		for _, s := range sessions {
			// 解析日期
			date, err := parseTime(s.Date)
			if err != nil {
				fmt.Printf("  ⚠ 跳过会话 #%d：日期无效 %s\n", s.ID, s.Date)
				skipped++
				continue
			}

			// 检查是否已存在（同一用户、同一天）
			if *skipExistFlag {
				var count int64
				tx.Model(&model.WorkoutSession{}).
					Where("family_id = ? AND user_id = ? AND DATE(date) = DATE(?)",
						*familyIDFlag, *userIDFlag, date).
					Count(&count)
				if count > 0 {
					fmt.Printf("  ⏭ 跳过会话 #%d（%s）：已存在\n", s.ID, date.Format("2006-01-02"))
					skipped++
					continue
				}
			}

			// 创建会话
			session := model.WorkoutSession{
				FamilyID: *familyIDFlag,
				UserID:   *userIDFlag,
				Date:     date,
				Note:     s.Note,
			}
			if err := tx.Create(&session).Error; err != nil {
				return fmt.Errorf("创建会话 #%d 失败: %w", s.ID, err)
			}

			// 创建组
			for _, st := range s.Sets {
				unit := st.Unit
				if unit == "" {
					unit = "reps"
				}
				set := model.WorkoutSet{
					SessionID:    session.ID,
					ExerciseName: st.ExerciseName,
					Level:        st.Level,
					Sets:         st.Sets,
					Reps:         st.Reps,
					Unit:         unit,
					Modifier:     st.Modifier,
					OriginalText: st.OriginalText,
				}
				if err := tx.Create(&set).Error; err != nil {
					return fmt.Errorf("创建组失败: %w", err)
				}
				successSets++
			}

			successSessions++
		}
		return nil
	})

	if err != nil {
		log.Fatal("导入失败:", err)
	}

	fmt.Printf("\n=== 导入完成 ===\n")
	fmt.Printf("  会话：%d 条成功，%d 条跳过\n", successSessions, skipped)
	fmt.Printf("  动作组：%d 条成功\n", successSets)

	// 校验：按动作汇总统计
	fmt.Println("\n=== 数据统计 ===")
	verifyImport(db, *familyIDFlag, *userIDFlag)
}

func printSummary(sessions []SessionJSON) {
	exCount := map[string]int{}
	for _, s := range sessions {
		for _, st := range s.Sets {
			exCount[st.ExerciseName]++
		}
	}
	fmt.Println("\n动作分布：")
	for ex, n := range exCount {
		fmt.Printf("  %s: %d 组\n", ex, n)
	}
}

func verifyImport(db *gorm.DB, familyID, userID uint) {
	type Result struct {
		ExerciseName string
		Count        int
		MaxLevel     int
	}
	var results []Result
	db.Table("workout_sets").
		Select("exercise_name, COUNT(*) as count, MAX(level) as max_level").
		Joins("JOIN workout_sessions ON workout_sessions.id = workout_sets.session_id").
		Where("workout_sessions.family_id = ? AND workout_sessions.user_id = ? AND workout_sets.deleted_at IS NULL",
			familyID, userID).
		Group("exercise_name").
		Scan(&results)
	for _, r := range results {
		fmt.Printf("  %s：%d 组，最高等级 %d\n", r.ExerciseName, r.Count, r.MaxLevel)
	}
}

func parseTime(s string) (time.Time, error) {
	if s == "" {
		return time.Time{}, fmt.Errorf("empty")
	}
	formats := []string{
		time.RFC3339Nano,
		time.RFC3339,
		"2006-01-02T15:04:05",
		"2006-01-02 15:04:05",
		"2006-01-02",
	}
	for _, f := range formats {
		if t, err := time.Parse(f, s); err == nil {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("无法解析: %s", s)
}
