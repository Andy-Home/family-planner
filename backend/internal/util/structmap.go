package util

import (
	"reflect"
	"strings"

	"gorm.io/gorm/schema"
)

var namingStrategy = schema.NamingStrategy{}

// StructToUpdateMap 把带 json tag 的 struct 转成 map（仅处理非 nil 指针字段）
// 用于 GORM 的 Updates(map)，自动跳过未传字段
func StructToUpdateMap(req interface{}) map[string]interface{} {
	result := map[string]interface{}{}
	v := reflect.ValueOf(req)
	if v.Kind() == reflect.Pointer {
		v = v.Elem()
	}
	if v.Kind() != reflect.Struct {
		return result
	}
	t := v.Type()

	for i := 0; i < v.NumField(); i++ {
		field := t.Field(i)
		value := v.Field(i)

		// 只处理指针类型（区分"未传"和"传零值"）
		if value.Kind() != reflect.Pointer {
			continue
		}
		if value.IsNil() {
			continue
		}

		jsonTag := field.Tag.Get("json")
		if jsonTag == "" || jsonTag == "-" {
			continue
		}
		jsonName := strings.Split(jsonTag, ",")[0]

		// 转成 GORM 列名（camelCase → snake_case，正确处理 ID 缩写）
		dbCol := namingStrategy.ColumnName("", jsonName)
		result[dbCol] = value.Elem().Interface()
	}

	return result
}
