package util

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// updateReq 用于测试 StructToUpdateMap 的结构体。
// 字段覆盖：带 json tag / json:"-" / 无 tag / 非指针，用来验证反射逻辑的取舍规则。
type updateReq struct {
	Name     *string `json:"Name"`
	Age      *int    `json:"Age"`
	Category *uint   `json:"CategoryID"`
	Skip     *string `json:"-"`
	NoTag    *string
	Raw      string `json:"Raw"`
}

func strPtr(s string) *string { return &s }
func intPtr(i int) *int       { return &i }
func uintPtr(u uint) *uint    { return &u }

// TestStructToUpdateMap 验证 GORM 局部更新工具的核心契约：
//   - 只处理**非 nil 的指针字段**（nil 代表"未传"，不能覆盖数据库）
//   - 跳过 json:"-" 和没有 tag 的字段
//   - json tag 的驼峰自动转 GORM 的 snake_case 列名（如 CategoryID → category_id）
//
// 这条工具是"部分更新"的基础，一旦逻辑改动，所有 Update API 都可能误覆盖字段。
func TestStructToUpdateMap(t *testing.T) {
	t.Run("nil 或非 struct 输入返回空 map 而不 panic", func(t *testing.T) {
		// 准备 + 执行
		gotNil := StructToUpdateMap(nil)
		var s string
		gotStr := StructToUpdateMap(&s)

		// 断言
		assert.Empty(t, gotNil, "传入 nil 应安全返回空 map")
		assert.Empty(t, gotStr, "传入非 struct 指针应安全返回空 map")
	})

	t.Run("非 nil 指针字段转成 snake_case 列名", func(t *testing.T) {
		// 准备：三个字段都赋值，一个非指针字段也要测，验证会被跳过
		req := &updateReq{
			Name:     strPtr("新名称"),
			Age:      intPtr(18),
			Category: uintPtr(3),
			Raw:      "非指针，应被忽略",
		}

		// 执行
		got := StructToUpdateMap(req)

		// 断言
		assert.Equal(t, map[string]interface{}{
			"name":        "新名称",
			"age":         18,
			"category_id": uint(3), // json tag CategoryID → GORM 列 category_id
		}, got, "非指针字段 Raw 不应出现在结果里；json 驼峰需转 snake_case")
	})

	t.Run("跳过 nil 指针、json:- \\ 和无 tag 字段", func(t *testing.T) {
		// 准备：只有 Name 是非 nil，其余都是 nil 或应忽略的类型
		req := &updateReq{
			Name:  strPtr("only name"),
			Skip:  strPtr("应被 json:- 跳过"),
			NoTag: strPtr("没有 json tag，应被跳过"),
		}

		// 执行
		got := StructToUpdateMap(req)

		// 断言
		assert.Len(t, got, 1, "只有 Name 应该被保留")
		assert.Equal(t, "only name", got["name"])
	})

	t.Run("值类型传参也能安全处理", func(t *testing.T) {
		// 准备：正常用法是指针，但传值也不能崩溃
		req := updateReq{Name: strPtr("x")}

		// 执行
		got := StructToUpdateMap(req)

		// 断言
		assert.Equal(t, "x", got["name"], "内部 v.Elem() 应能处理值类型输入")
	})
}
