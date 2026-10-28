package service

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func mustDate(s string) *time.Time {
	t, err := time.ParseInLocation("2006-01-02", s, time.Local)
	if err != nil {
		panic(err)
	}
	return &t
}

func TestCalculateNextDueDate(t *testing.T) {
	// 2026-01-15 是周四
	base := mustDate("2026-01-15")

	t.Run("daily", func(t *testing.T) {
		got := calculateNextDueDate(base, "daily", 1, "", "")
		assert.Equal(t, "2026-01-16", got.Format("2006-01-02"))
	})

	t.Run("weekly 指定周一周三", func(t *testing.T) {
		// 周四之后最近的是下周一
		got := calculateNextDueDate(base, "weekly", 1, "1,3", "")
		assert.Equal(t, "2026-01-19", got.Format("2006-01-02"))
	})

	t.Run("weekly 无指定则加 7 天", func(t *testing.T) {
		got := calculateNextDueDate(base, "weekly", 1, "", "")
		assert.Equal(t, "2026-01-22", got.Format("2006-01-02"))
	})

	t.Run("monthly 指定 1 号", func(t *testing.T) {
		got := calculateNextDueDate(base, "monthly", 1, "", "1")
		assert.Equal(t, "2026-02-01", got.Format("2006-01-02"))
	})

	t.Run("weekday 跳过周末", func(t *testing.T) {
		// 2026-01-16 是周五 → 下一个工作日是 2026-01-19（周一）
		friday := mustDate("2026-01-16")
		got := calculateNextDueDate(friday, "weekday", 1, "", "")
		assert.Equal(t, "2026-01-19", got.Format("2006-01-02"))
	})

	t.Run("custom 间隔天数", func(t *testing.T) {
		got := calculateNextDueDate(base, "custom", 3, "", "")
		assert.Equal(t, "2026-01-18", got.Format("2006-01-02"))
	})

	t.Run("custom 间隔为 0 时兜底为 1", func(t *testing.T) {
		got := calculateNextDueDate(base, "custom", 0, "", "")
		assert.Equal(t, "2026-01-16", got.Format("2006-01-02"))
	})

	t.Run("未知类型返回 nil", func(t *testing.T) {
		got := calculateNextDueDate(base, "unknown", 1, "", "")
		assert.Nil(t, got)
	})
}

func TestParseDaysSet(t *testing.T) {
	tests := []struct {
		input string
		want  map[int]bool
	}{
		{"", map[int]bool{}},
		{"1,3,5", map[int]bool{1: true, 3: true, 5: true}},
		{"1, 3, 5", map[int]bool{1: true, 3: true, 5: true}}, // 带空格
		{"abc", map[int]bool{}},                              // 非法值忽略
	}
	for _, tt := range tests {
		assert.Equal(t, tt.want, parseDaysSet(tt.input), "input=%q", tt.input)
	}
}
