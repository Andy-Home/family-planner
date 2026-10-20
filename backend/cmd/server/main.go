package main

import (
	"family-planner/backend/internal/config"
	"family-planner/backend/internal/model"
	"family-planner/backend/internal/router"
	"family-planner/backend/internal/util"
	"fmt"
	"log"
	"os"
	"time"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func main() {
	tzName := os.Getenv("TZ") // 例如 "Asia/Shanghai"
	if tzName == "" {
		tzName = "Asia/Shanghai" // 默认
	}
	if err := util.InitTimeZone(tzName); err != nil {
		log.Printf("⚠️  时区初始化失败，使用系统默认: %v", err)
	}
	log.Printf("🕐 时区: %s", util.Local)

	cfg := config.LoadConfig()

	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		cfg.DBUser,
		cfg.DBPassword,
		cfg.DBHost,
		cfg.DBPort,
		cfg.DBName,
	)

	log.Printf("Database connect link: %v", dsn)

	var db *gorm.DB
	var err error
	// 重试最多 30 次，每次等待 2 秒
	for i := 0; i < 30; i++ {
		db, err = gorm.Open(mysql.Open(dsn), &gorm.Config{})
		if err == nil {
			break
		}
		log.Printf("⚠️  Database connection attempt %d failed: %v", i+1, err)
		time.Sleep(2 * time.Second)
	}
	if err != nil {
		log.Fatal("❌ Failed to connect database after retries:", err)
	}

	// 自动迁移
	if err := db.AutoMigrate(
		&model.Family{},
		&model.User{},
		&model.FamilySettings{},
		&model.Course{},
		&model.CourseTransaction{},
		&model.CourseSchedule{},
		&model.CourseVisit{},
		&model.WorkoutSession{},
		&model.WorkoutSet{},
		&model.TodoCategory{},
		&model.TodoTag{},
		&model.Todo{},
		&model.TodoCategory{},
		&model.TodoTag{},
		&model.TodoTemplate{},
		&model.Todo{},
		&model.TodoAttachment{},
		&model.RewardPointLog{},
		&model.FragmentType{},
		&model.FragmentRule{},
		&model.FragmentLog{},
		&model.RewardRedemptionRule{},
		&model.RewardCredit{},
		&model.PendingConsumption{},
		&model.TodoItem{},
	); err != nil {
		log.Fatal("AutoMigrate failed:", err)
	}

	fmt.Println("✅ Database connected and migrated")

	uploadDir := os.Getenv("UPLOAD_DIR")
	if uploadDir == "" {
		uploadDir = "./data/uploads"
	}
	if err := os.MkdirAll(uploadDir, 0755); err != nil {
		log.Fatal("创建上传目录失败:", err)
	}

	r := router.SetupRouter(db, cfg, uploadDir)
	fmt.Println("🚀 Go 后端启动在 http://localhost:8080")
	if err := r.Run(":8080"); err != nil {
		log.Fatal("启动失败:", err)
	}
}
