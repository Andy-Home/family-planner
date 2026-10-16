package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	"family-planner/backend/internal/model"
	"family-planner/backend/internal/util"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// ============ JSON 结构 ============

type CourseJSON struct {
	ID             uint    `json:"ID"`
	CourseName     string  `json:"CourseName"`
	TotalHours     float64 `json:"TotalHours"`
	RemainingHours float64 `json:"RemainingHours"`
	PricePerHour   float64 `json:"PricePerHour"`
	TotalPrice     float64 `json:"TotalPrice"`
	Teacher        string  `json:"Teacher"`
	Location       string  `json:"Location"`
}

type TransactionJSON struct {
	ID              uint    `json:"ID"`
	CourseID        uint    `json:"CourseID"`
	ChangeAmount    float64 `json:"ChangeAmount"`
	TransactionType string  `json:"TransactionType"`
	TransactionDate string  `json:"TransactionDate"`
	Note            string  `json:"Note"`
	PaidAmount      float64 `json:"PaidAmount"`
}

// ============ 参数 ============

var (
	dsnFlag         = flag.String("dsn", "", "MySQL DSN，如 family_user:pwd@tcp(127.0.0.1:3307)/family_planner?charset=utf8mb4&parseTime=True&loc=Local")
	familyIDFlag    = flag.Uint("family", 0, "目标家庭 ID")
	childUserIDFlag = flag.Uint("child", 0, "目标孩子账号 ID")
	coursesFileFlag = flag.String("courses", "./courses.json", "courses.json 路径")
	txsFileFlag     = flag.String("transactions", "./transactions.json", "transactions.json 路径")
	dryRunFlag      = flag.Bool("dry-run", false, "只检查，不写入数据库")
)

func main() {
	flag.Parse()

	if *dsnFlag == "" || *familyIDFlag == 0 || *childUserIDFlag == 0 {
		fmt.Println("用法示例：")
		fmt.Println("  go run ./cmd/import-courses \\")
		fmt.Println("    -dsn 'family_user:root123456@tcp(127.0.0.1:3307)/family_planner?charset=utf8mb4&parseTime=True&loc=Local' \\")
		fmt.Println("    -family 1 -child 2 \\")
		fmt.Println("    -courses ./courses.json -transactions ./transactions.json")
		fmt.Println()
		flag.PrintDefaults()
		os.Exit(1)
	}

	// 加载 JSON
	courses, txs, err := loadJSON(*coursesFileFlag, *txsFileFlag)
	if err != nil {
		log.Fatal("加载 JSON 失败:", err)
	}
	fmt.Printf("已加载 %d 条课程，%d 条交易记录\n", len(courses), len(txs))

	if *dryRunFlag {
		fmt.Println("=== DRY RUN，未写入数据库 ===")
		printSummary(courses, txs)
		return
	}

	// 连接数据库
	db, err := gorm.Open(mysql.Open(*dsnFlag), &gorm.Config{})
	if err != nil {
		log.Fatal("连接数据库失败:", err)
	}

	// 校验孩子和家庭存在
	var child model.User
	if err := db.First(&child, *childUserIDFlag).Error; err != nil {
		log.Fatalf("孩子 ID=%d 不存在: %v", *childUserIDFlag, err)
	}
	if child.FamilyID != *familyIDFlag {
		log.Fatalf("孩子 ID=%d 不属于家庭 ID=%d（实际属于家庭 %d）",
			*childUserIDFlag, *familyIDFlag, child.FamilyID)
	}
	fmt.Printf("✓ 目标孩子：%s（ID=%d，家庭=%d）\n",
		child.DisplayName, child.ID, child.FamilyID)

	// ID 映射表：旧 CourseID → 新 CourseID
	idMap := make(map[uint]uint)

	// ========== 导入课程 ==========
	fmt.Println("\n=== 导入课程 ===")
	err = db.Transaction(func(tx *gorm.DB) error {
		for _, c := range courses {
			newCourse := model.Course{
				FamilyID:       *familyIDFlag,
				ChildUserID:    *childUserIDFlag,
				CourseName:     c.CourseName,
				TotalHours:     c.TotalHours,
				RemainingHours: c.RemainingHours,
				PricePerHour:   c.PricePerHour,
				TotalPrice:     c.TotalPrice,
				Teacher:        c.Teacher,
				Location:       c.Location,
			}
			if err := tx.Create(&newCourse).Error; err != nil {
				return fmt.Errorf("创建课程「%s」失败: %w", c.CourseName, err)
			}
			idMap[c.ID] = newCourse.ID
			fmt.Printf("  ✓ 课程 #%d「%s」→ 新 ID #%d\n",
				c.ID, c.CourseName, newCourse.ID)
		}
		return nil
	})
	if err != nil {
		log.Fatal("导入课程失败:", err)
	}

	// ========== 导入交易 ==========
	fmt.Println("\n=== 导入交易流水 ===")
	successCount := 0
	skipCount := 0
	err = db.Transaction(func(tx *gorm.DB) error {
		for _, t := range txs {
			newCourseID, ok := idMap[t.CourseID]
			if !ok {
				fmt.Printf("  ⚠ 跳过交易 #%d：课程 %d 未导入\n", t.ID, t.CourseID)
				skipCount++
				continue
			}
			transDate, err := parseTime(t.TransactionDate)
			if err != nil {
				fmt.Printf("  ⚠ 交易 #%d 时间格式错误，使用当前时间：%v\n", t.ID, err)
				transDate = util.Now()
			}
			trans := model.CourseTransaction{
				CourseID:        newCourseID,
				ChangeAmount:    t.ChangeAmount,
				TransactionType: t.TransactionType,
				TransactionDate: transDate,
				Note:            t.Note,
				PaidAmount:      t.PaidAmount,
			}
			if err := tx.Create(&trans).Error; err != nil {
				return fmt.Errorf("创建交易 #%d 失败: %w", t.ID, err)
			}
			successCount++
		}
		return nil
	})
	if err != nil {
		log.Fatal("导入交易失败:", err)
	}

	fmt.Printf("\n=== 导入完成 ===\n")
	fmt.Printf("  课程：%d 条\n", len(courses))
	fmt.Printf("  交易：%d 条成功，%d 条跳过\n", successCount, skipCount)

	// 校验：重算课程余额
	fmt.Println("\n=== 校验课程余额 ===")
	for _, c := range courses {
		newID, ok := idMap[c.ID]
		if !ok {
			continue
		}
		var course model.Course
		db.First(&course, newID)

		var txs []model.CourseTransaction
		db.Where("course_id = ?", newID).Find(&txs)

		var totalHours, remainingHours, totalPrice float64
		for _, t := range txs {
			switch t.TransactionType {
			case "add":
				totalHours += t.ChangeAmount
				remainingHours += t.ChangeAmount
				totalPrice += t.PaidAmount
			case "gift":
				remainingHours += t.ChangeAmount
			case "consume":
				remainingHours += t.ChangeAmount
			}
		}
		fmt.Printf("  「%s」（新ID=%d）\n", course.CourseName, newID)
		fmt.Printf("    JSON 声明：总 %v / 剩 %v / 花费 ¥%v\n",
			c.TotalHours, c.RemainingHours, c.TotalPrice)
		fmt.Printf("    交易重算：总 %v / 剩 %v / 花费 ¥%v\n",
			totalHours, remainingHours, totalPrice)
		if totalHours != c.TotalHours || remainingHours != c.RemainingHours {
			fmt.Printf("    ⚠ 数据不一致！建议更新课程表\n")
			db.Model(&course).Updates(map[string]interface{}{
				"total_hours":     totalHours,
				"remaining_hours": remainingHours,
				"total_price":     totalPrice,
				"price_per_hour":  totalPrice / totalHours,
			})
			fmt.Printf("    ✓ 已按交易重算并更新\n")
		} else {
			fmt.Printf("    ✓ 一致\n")
		}
	}

	fmt.Println("\n🎉 导入成功！")
}

// ============ 辅助函数 ============

func loadJSON(coursesPath, txsPath string) ([]CourseJSON, []TransactionJSON, error) {
	var courses []CourseJSON
	var txs []TransactionJSON

	data, err := os.ReadFile(coursesPath)
	if err != nil {
		return nil, nil, fmt.Errorf("读取 %s 失败: %w", coursesPath, err)
	}
	if err := json.Unmarshal(data, &courses); err != nil {
		return nil, nil, fmt.Errorf("解析 %s 失败: %w", coursesPath, err)
	}

	data, err = os.ReadFile(txsPath)
	if err != nil {
		return nil, nil, fmt.Errorf("读取 %s 失败: %w", txsPath, err)
	}
	if err := json.Unmarshal(data, &txs); err != nil {
		return nil, nil, fmt.Errorf("解析 %s 失败: %w", txsPath, err)
	}

	return courses, txs, nil
}

func parseTime(s string) (time.Time, error) {
	// 尝试多种格式
	formats := []string{
		time.RFC3339Nano,      // 2026-09-11T02:18:35.061Z
		time.RFC3339,          // 2026-10-11T00:00:00Z
		"2006-01-02T15:04:05", // 无时区
		"2006-01-02 15:04:05",
		"2006-01-02",
	}
	for _, f := range formats {
		if t, err := time.Parse(f, s); err == nil {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("无法解析时间: %s", s)
}

func printSummary(courses []CourseJSON, txs []TransactionJSON) {
	fmt.Println("\n=== 课程 ===")
	for _, c := range courses {
		fmt.Printf("  #%d %s：总 %v / 剩 %v / ¥%v\n",
			c.ID, c.CourseName, c.TotalHours, c.RemainingHours, c.TotalPrice)
	}
	fmt.Println("\n=== 交易 ===")
	fmt.Printf("  共 %d 条\n", len(txs))
	byType := map[string]int{}
	for _, t := range txs {
		byType[t.TransactionType]++
	}
	for k, v := range byType {
		fmt.Printf("  %s: %d 条\n", k, v)
	}
}
