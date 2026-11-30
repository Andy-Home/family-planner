//go:build !production

package testutil

import (
	"fmt"
	"log"
	"os"
	"strings"
	"testing"
	"time"

	"family-planner/backend/internal/model"

	"github.com/ory/dockertest/v3"
	"github.com/ory/dockertest/v3/docker"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// StartMySQL 启动一个临时 MySQL 容器，返回已迁移的 *gorm.DB 和清理函数。
// 所有集成测试共用一个容器（通过 TestMain 启动一次），避免重复拉镜像。
//
// 环境变量支持：
//   - RUN_INTEGRATION_TESTS=1: 必须设置，否则调用方应跳过
//   - MYSQL_DSN: 如果已指定，直接连接外部 MySQL（CI 里没有 Docker 时可用）
func StartMySQL() (*gorm.DB, func()) {
	// 优先使用外部 DSN（CI 里可以用 GitHub Actions 的 services.mysql）
	if dsn := os.Getenv("MYSQL_DSN"); dsn != "" {
		fmt.Println("🔗 连接外部 MySQL:", dsn)
		return openAndMigrate(dsn), func() {}
	}

	pool, err := dockertest.NewPool("")
	if err != nil {
		log.Fatalf("dockertest: 无法连接 Docker（请确保 Docker 正在运行）: %v", err)
	}
	pool.MaxWait = 180 * time.Second

	resource, err := pool.RunWithOptions(&dockertest.RunOptions{
		Repository: "mysql",
		Tag:        "8.0.36",
		Env: []string{
			"MYSQL_ROOT_PASSWORD=secret",
			"MYSQL_DATABASE=testdb",
		},
		// 放宽 max_connections 和禁用严格模式，避免测试多开连接撞上限
		Cmd: []string{
			"--character-set-server=utf8mb4",
			"--collation-server=utf8mb4_unicode_ci",
			"--max_connections=500",
		},
	}, func(config *docker.HostConfig) {
		config.AutoRemove = true
		config.RestartPolicy = docker.RestartPolicy{Name: "no"}
	})
	if err != nil {
		log.Fatalf("dockertest: 启动 MySQL 失败: %v", err)
	}

	cleanup := func() {
		if err := pool.Purge(resource); err != nil {
			log.Printf("⚠️ 清理 MySQL 容器失败: %v", err)
		}
	}

	dsn := fmt.Sprintf(
		"root:secret@tcp(127.0.0.1:%s)/testdb?charset=utf8mb4&parseTime=True&loc=Local&timeout=10s",
		resource.GetPort("3306/tcp"),
	)

	// ⚠️ 关键修复：不能只用 Ping，必须执行真实 SQL
	// MySQL 8.0 初始化阶段端口通了但连接会立即断开
	var db *gorm.DB
	if err := pool.Retry(func() error {
		var err error
		db, err = gorm.Open(mysql.Open(dsn), &gorm.Config{
			Logger:                                   logger.Default.LogMode(logger.Silent),
			DisableForeignKeyConstraintWhenMigrating: true,
		})
		if err != nil {
			return err
		}
		sqlDB, _ := db.DB()
		if sqlDB == nil {
			return fmt.Errorf("db nil")
		}
		// 真正执行一次 SQL，验证连接可用
		var v int
		if err := sqlDB.QueryRow("SELECT 1").Scan(&v); err != nil {
			return fmt.Errorf("真实 SQL 探测失败: %w", err)
		}
		// 额外确认目标数据库存在（防止连到一个空 MySQL）
		if err := sqlDB.QueryRow("SELECT COUNT(*) FROM information_schema.schemata WHERE schema_name='testdb'").Scan(&v); err != nil {
			return err
		}
		if v != 1 {
			return fmt.Errorf("testdb 尚未就绪")
		}
		return nil
	}); err != nil {
		cleanup()
		log.Fatalf("等待 MySQL 就绪超时: %v", err)
	}

	// 迁移（临时测试库可以用 AutoMigrate；生产仍走 migrations）
	if err := db.AutoMigrate(
		&model.User{}, &model.Family{}, &model.FamilySettings{},
		&model.Course{}, &model.CourseTransaction{}, &model.CourseVisit{},
		&model.Todo{}, &model.TodoCategory{}, &model.TodoTag{}, &model.TodoTemplate{},
		&model.TodoItem{}, &model.TodoAttachment{},
		&model.RewardPointLog{}, &model.FragmentType{}, &model.FragmentRule{}, &model.FragmentLog{},
		&model.RewardCredit{}, &model.RewardRedemptionRule{},
		&model.WorkoutSession{}, &model.WorkoutSet{},
	); err != nil {
		cleanup()
		log.Fatalf("AutoMigrate 失败: %v", err)
	}

	return db, cleanup
}

func openAndMigrate(dsn string) *gorm.DB {
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{
		Logger:                                   logger.Default.LogMode(logger.Silent),
		DisableForeignKeyConstraintWhenMigrating: true,
	})
	if err != nil {
		log.Fatalf("连接外部 MySQL 失败: %v", err)
	}
	if err := db.AutoMigrate(
		&model.User{}, &model.Family{}, &model.FamilySettings{},
		&model.Course{}, &model.CourseTransaction{}, &model.CourseVisit{},
		&model.Todo{}, &model.TodoCategory{}, &model.TodoTag{}, &model.TodoTemplate{},
		&model.TodoItem{}, &model.TodoAttachment{},
		&model.RewardPointLog{}, &model.FragmentType{}, &model.FragmentRule{}, &model.FragmentLog{},
		&model.RewardCredit{}, &model.RewardRedemptionRule{},
		&model.WorkoutSession{}, &model.WorkoutSet{},
	); err != nil {
		log.Fatalf("AutoMigrate 失败: %v", err)
	}
	return db
}

// MustSkipIfNotIntegration 在 TestMain 里用：
// 如果没有设置 RUN_INTEGRATION_TESTS=1，直接让所有测试被 Skip。
func MustSkipIfNotIntegration(t *testing.T) {
	if os.Getenv("RUN_INTEGRATION_TESTS") != "1" {
		t.Skip("跳过集成测试（RUN_INTEGRATION_TESTS != 1）")
	}
}

// SeedTodoPrerequisites 为 Todo 创建所需的最小前置数据：
// Family（如果不存在）、Creator 用户、Assignee 用户、默认 Category。
// 返回 (creatorID, assigneeID, categoryID) 供测试使用。
//
// 为什么不关闭外键约束：
//   - 外键是业务的真实规则，"Todo 必须属于某个分类"不该被测试绕过
//   - 强制测试准备真实数据，能提前发现"孤儿数据"类问题
func SeedTodoPrerequisites(t *testing.T, db *gorm.DB, familyID uint) (uint, uint, uint) {
	t.Helper()

	// 1. Family
	fam := &model.Family{}
	fam.ID = familyID
	fam.Name = fmt.Sprintf("测试家庭-%d", familyID)
	if err := db.Create(fam).Error; err != nil {
		// 已存在就忽略（多个测试可能共用同一 familyID）
		if !strings.Contains(err.Error(), "Duplicate entry") {
			t.Fatalf("创建 family 失败: %v", err)
		}
	}

	// 2. Creator 用户
	creator := &model.User{
		FamilyID:    familyID,
		Username:    fmt.Sprintf("creator_%d", familyID),
		DisplayName: "创建人",
		Role:        "admin",
	}
	if err := db.Create(creator).Error; err != nil {
		t.Fatalf("创建 creator 失败: %v", err)
	}

	// 3. Assignee 用户
	assignee := &model.User{
		FamilyID:    familyID,
		Username:    fmt.Sprintf("assignee_%d", familyID),
		DisplayName: "承担人",
		Role:        "member",
	}
	if err := db.Create(assignee).Error; err != nil {
		t.Fatalf("创建 assignee 失败: %v", err)
	}

	// 4. 默认分类
	cat := &model.TodoCategory{
		FamilyID:  familyID,
		Name:      "默认",
		Color:     "#7c3aed",
		Icon:      "📌",
		IsDefault: true,
	}
	if err := db.Create(cat).Error; err != nil {
		t.Fatalf("创建 category 失败: %v", err)
	}

	return creator.ID, assignee.ID, cat.ID
}
