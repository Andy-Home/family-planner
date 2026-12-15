package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"family-planner/backend/internal/app"
	"family-planner/backend/internal/app/router"
	"family-planner/backend/internal/config"
	"family-planner/backend/internal/model"
	"family-planner/backend/internal/util"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func main() {
	if err := run(); err != nil {
		slog.Error("server exited with error", "err", err)
		os.Exit(1)
	}
}

func run() error {
	// 0. 日志
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))
	slog.SetDefault(logger)

	slog.Info("🚀 服务准备启动...")

	// 1. 时区
	tzName := getenv("TZ", "Asia/Shanghai")
	if err := util.InitTimeZone(tzName); err != nil {
		slog.Warn("timezone init failed, fallback to system default", "tz", tzName, "err", err)
	}

	// 2. 配置（LoadConfig 返回 *config.Config）
	cfg := config.LoadConfig()

	// 3. Gin 模式：默认 release，开发用 GIN_MODE=debug
	if mode := os.Getenv("GIN_MODE"); mode != "" {
		gin.SetMode(mode)
	} else {
		gin.SetMode(gin.ReleaseMode)
	}

	// 4. 数据库
	db, sqlDB, err := openDB(cfg)
	if err != nil {
		slog.Error("打开数据库失败", "err", err)
		return err
	}
	defer func() {
		if err := sqlDB.Close(); err != nil {
			slog.Warn("close db failed", "err", err)
		}
	}()

	// 5. 迁移：默认关闭，生产用 migrations/
	if getenv("DB_AUTO_MIGRATE", "false") == "true" {
		if err := autoMigrate(db); err != nil {
			slog.Error("auto migrate failed", "err", err)
			return err
		}
		slog.Info("auto migrate done")
	}

	// 6. 上传目录
	uploadDir := getenv("UPLOAD_DIR", "./data/uploads")
	if err := os.MkdirAll(uploadDir, 0o750); err != nil {
		slog.Error("create upload dir failed", "err", err)
		return err
	}

	// 7. 定时任务
	application := app.New(db, cfg, uploadDir)

	// 8. HTTP server
	r := router.SetupRouter(application.Container, cfg)
	addr := ":" + getenv("PORT", "8080")
	srv := &http.Server{
		Addr:              addr,
		Handler:           r,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		slog.Info("http server starting", "addr", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()

	// 8. 优雅关闭
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
		slog.Info("shutdown signal received")
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		slog.Error("server shutdown failed", "err", err)
		return err
	}
	application.Shutdown(ctx)
	slog.Info("server stopped")
	return nil
}

func openDB(cfg *config.Config) (*gorm.DB, *sql.DB, error) {
	// 注意：DSN 含密码，禁止打印
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		cfg.DBUser, cfg.DBPassword, cfg.DBHost, cfg.DBPort, cfg.DBName)

	slog.Info("connecting database", "host", cfg.DBHost, "port", cfg.DBPort, "db", cfg.DBName)

	gormCfg := &gorm.Config{
		Logger: logger.Default.LogMode(logger.Warn),
	}

	var db *gorm.DB
	var err error
	retries := getenvInt("DB_CONNECT_RETRIES", 30)
	for i := 1; i <= retries; i++ {
		db, err = gorm.Open(mysql.Open(dsn), gormCfg)
		if err == nil {
			break
		}
		slog.Warn("db connect failed", "attempt", i, "err", err)
		time.Sleep(2 * time.Second)
	}
	if err != nil {
		return nil, nil, err
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, nil, err
	}
	sqlDB.SetMaxOpenConns(getenvInt("DB_MAX_OPEN", 50))
	sqlDB.SetMaxIdleConns(getenvInt("DB_MAX_IDLE", 10))
	sqlDB.SetConnMaxLifetime(time.Duration(getenvInt("DB_CONN_MAX_LIFETIME_MIN", 30)) * time.Minute)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := sqlDB.PingContext(ctx); err != nil {
		slog.Error("ping db failed", "err", err)
		return nil, nil, err
	}
	return db, sqlDB, nil
}

func autoMigrate(db *gorm.DB) error {
	// 已去除重复项
	return db.AutoMigrate(
		&model.Family{},
		&model.User{},
		&model.FamilySettings{},
		&model.Course{},
		&model.CourseTransaction{},
		&model.CourseSchedule{},
		&model.CourseVisit{},
		&model.WorkoutSession{},
		&model.WorkoutSet{},
		&model.WorkoutPlan{},
		&model.WorkoutPlanItem{},
		&model.TodoCategory{},
		&model.TodoTag{},
		&model.Todo{},
		&model.TodoTemplate{},
		&model.TodoAttachment{},
		&model.RewardPointLog{},
		&model.FragmentType{},
		&model.FragmentRule{},
		&model.FragmentLog{},
		&model.RewardRedemptionRule{},
		&model.RewardCredit{},
		&model.PendingConsumption{},
		&model.TodoItem{},
		&model.UserVocabSetting{},
		&model.Word{},
		&model.UserWord{},
		&model.ArticleGeneration{},
		// 家庭记账模块
		&model.Account{},
		&model.TransactionCategory{},
		&model.Transaction{},
		&model.Transfer{},
		&model.SavingsPlan{},
		&model.PlanAccountBalance{},
		&model.PlanTransaction{},
		&model.TransactionSource{},
		//宠物
		&model.PetSpecies{},
		&model.Pet{},
		&model.PetDecoration{},
		&model.PetInventory{},
		&model.PetEquipment{},
		&model.PetActionLog{},
	)
}

func getenv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func getenvInt(key string, def int) int {
	v := os.Getenv(key)
	if v == "" {
		return def
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return def
	}
	return n
}
