package util

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

type updateReq struct {
	Name     *string `json:"Name"`
	Age      *int    `json:"Age"`
	Category *uint   `json:"CategoryID"`
	Skip     *string `json:"-"`
	NoTag    *string
	Raw      string `json:"Raw"` // 非指针，会被跳过
}

func strPtr(s string) *string { return &s }
func intPtr(i int) *int       { return &i }
func uintPtr(u uint) *uint    { return &u }

func TestStructToUpdateMap(t *testing.T) {
	t.Run("nil 或非 struct 返回空 map", func(t *testing.T) {
		assert.Empty(t, StructToUpdateMap(nil))

		var s string
		assert.Empty(t, StructToUpdateMap(&s))
	})

	t.Run("只处理非 nil 的指针字段，且转换为 snake_case 列名", func(t *testing.T) {
		req := &updateReq{
			Name:     strPtr("新名称"),
			Age:      intPtr(18),
			Category: uintPtr(3),
			Raw:      "这一列会被忽略（非指针）",
		}
		got := StructToUpdateMap(req)

		assert.Equal(t, map[string]interface{}{
			"name":        "新名称",
			"age":         18,
			"category_id": uint(3),
		}, got)
	})

	t.Run("跳过 nil 指针、json:-、无 tag 字段", func(t *testing.T) {
		req := &updateReq{
			Name:  strPtr("only name"),
			Skip:  strPtr("should be skipped"),
			NoTag: strPtr("should be skipped"),
		}
		got := StructToUpdateMap(req)

		assert.Len(t, got, 1)
		assert.Equal(t, "only name", got["name"])
	})

	t.Run("值类型传参也能处理", func(t *testing.T) {
		// StructToUpdateMap 传指针是常规用法，但传值也要能跑
		req := updateReq{Name: strPtr("x")}
		got := StructToUpdateMap(req)
		assert.Equal(t, "x", got["name"])
	})
}
