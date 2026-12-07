//go:build integration

package repository_test

import (
	"os"
	"testing"

	"family-planner/backend/internal/integration/testutil"

	"gorm.io/gorm"
)

// testDB 是所有集成测试共享的数据库连接。
// 在 TestMain 里启动一次 MySQL 容器，跑完全部测试后清理。
var testDB *gorm.DB

// TestMain 是 package repository_test 下所有集成测试的入口。
// 必须与 testDB 一起放在这个文件里，保证被所有 *_integration_test.go 共享。
func TestMain(m *testing.M) {
	if os.Getenv("RUN_INTEGRATION_TESTS") != "1" {
		// 没有显式开关时不启动 Docker，直接跑空（各测试用 testutil.MustSkipIfNotIntegration 跳过）
		os.Exit(m.Run())
	}

	db, cleanup := testutil.StartMySQL()
	testDB = db

	// ⚠️ m.Run() 必须在 cleanup 之前，否则 db 已被 purge
	code := m.Run()

	cleanup()
	os.Exit(code)
}
