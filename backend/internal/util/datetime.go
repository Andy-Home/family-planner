package util

import (
	"errors"
	"fmt"
	"time"
)

// ============ 时区 ============

// Local 全项目统一时区（可通过环境变量覆盖，见 InitTimeZone）
var Local = time.Local

// InitTimeZone 初始化全项目时区，main.go 启动时调用一次
// 参数示例："Asia/Shanghai"；为空则用系统默认
func InitTimeZone(name string) error {
	if name == "" {
		Local = time.Local
		return nil
	}
	loc, err := time.LoadLocation(name)
	if err != nil {
		return fmt.Errorf("加载时区失败 %s: %w", name, err)
	}
	Local = loc
	time.Local = loc // 同时设置 Go 全局，影响 time.Now() 等
	return nil
}

// ============ 时间获取 ============

// Now 当前时间（本地时区）
func Now() time.Time {
	return time.Now().In(Local)
}

// Today 今天 0 点（本地时区）
func Today() time.Time {
	return StartOfDay(Now())
}

// ============ 日期归一化 ============

// StartOfDay 归一化到当天 0 点（保留原时区）
func StartOfDay(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
}

// EndOfDay 归一化到当天 23:59:59.999
func EndOfDay(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 23, 59, 59, 999999999, t.Location())
}

// ============ 解析：支持多种格式 ============

// 常见的日期时间格式
var dateTimeFormats = []string{
	time.RFC3339Nano,      // 2026-10-16T14:30:00.000Z
	time.RFC3339,          // 2026-10-16T14:30:00+08:00
	"2006-01-02T15:04:05", // 2026-10-16T14:30:00
	"2006-01-02T15:04",    // 2026-10-16T14:30
	"2006-01-02 15:04:05", // 2026-10-16 14:30:00
	"2006-01-02 15:04",    // 2026-10-16 14:30
	"2006-01-02",          // 2026-10-16
	"2006/01/02 15:04:05",
	"2006/01/02",
	"2006年01月02日",
}

// ParseDateTime 解析日期时间字符串（本地时区）
// 支持多种格式，空字符串返回 zero time 和 nil
func ParseDateTime(s string) (time.Time, error) {
	if s == "" {
		return time.Time{}, nil
	}
	for _, f := range dateTimeFormats {
		if t, err := time.ParseInLocation(f, s, Local); err == nil {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("无法解析日期时间: %s", s)
}

// MustParseDateTime 解析失败直接 panic（仅用于测试/初始化）
func MustParseDateTime(s string) time.Time {
	t, err := ParseDateTime(s)
	if err != nil {
		panic(err)
	}
	return t
}

// ParseDate 解析纯日期（只保留年月日），返回当天 0 点
func ParseDate(s string) (time.Time, error) {
	t, err := ParseDateTime(s)
	if err != nil {
		return time.Time{}, err
	}
	if t.IsZero() {
		return t, nil
	}
	return StartOfDay(t), nil
}

// ============ 解析：从请求体（必填场景） ============

// ParseDateTimeOrNow 解析日期时间，空字符串返回当前时间
func ParseDateTimeOrNow(s string) (time.Time, error) {
	if s == "" {
		return Now(), nil
	}
	return ParseDateTime(s)
}

// ParseDateOrToday 解析日期，空字符串返回今天 0 点
func ParseDateOrToday(s string) (time.Time, error) {
	if s == "" {
		return Today(), nil
	}
	return ParseDate(s)
}

// ============ 格式化：用于输出 ============

// FormatDate 输出 YYYY-MM-DD
func FormatDate(t time.Time) string {
	return t.In(Local).Format("2006-01-02")
}

// FormatDateTime 输出 YYYY-MM-DD HH:mm
func FormatDateTime(t time.Time) string {
	return t.In(Local).Format("2006-01-02 15:04")
}

// FormatDateTimeFull 输出 YYYY-MM-DD HH:mm:ss
func FormatDateTimeFull(t time.Time) string {
	return t.In(Local).Format("2006-01-02 15:04:05")
}

// FormatRFC3339 输出 RFC3339（前端友好）
func FormatRFC3339(t time.Time) string {
	return t.In(Local).Format(time.RFC3339)
}

// ============ 判断与计算 ============

// IsToday 是否是今天
func IsToday(t time.Time) bool {
	now := Now()
	return t.Year() == now.Year() && t.Month() == now.Month() && t.Day() == now.Day()
}

// IsSameDay 是否同一天
func IsSameDay(a, b time.Time) bool {
	return a.Year() == b.Year() && a.Month() == b.Month() && a.Day() == b.Day()
}

// IsOverdue 是否已逾期（早于今天 0 点）
func IsOverdue(t time.Time) bool {
	return StartOfDay(t).Before(Today())
}

// DaysBetween 相差天数（b - a，按自然日）
func DaysBetween(a, b time.Time) int {
	da := StartOfDay(a)
	db := StartOfDay(b)
	return int(db.Sub(da).Hours() / 24)
}

// AddDays 加天数（保留时分秒）
func AddDays(t time.Time, days int) time.Time {
	return t.AddDate(0, 0, days)
}

// DateRangeThisMonth 返回本月第一天 0 点和下月第一天 0 点
func DateRangeThisMonth() (start, end time.Time) {
	now := Now()
	start = time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, Local)
	end = start.AddDate(0, 1, 0)
	return
}

// ============ 便捷判断（用于校验） ============

// ValidateNotFuture 校验时间不晚于今天（含今天）
func ValidateNotFuture(t time.Time) error {
	if EndOfDay(t).After(EndOfDay(Now())) {
		return errors.New("日期不能晚于今天")
	}
	return nil
}
