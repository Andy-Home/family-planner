package main

import (
	"log"

	"family-planner/backend/internal/model"

	"github.com/google/uuid"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func main() {
	db := initDB() // 用你现有的 DB 初始化

	tables := []interface{}{
		&model.Account{},
		&model.TransactionCategory{},
		&model.Transaction{},
		&model.Transfer{},
		&model.SavingsPlan{},
		&model.Todo{},
		&model.TodoTag{},
		&model.TodoCategory{},
		&model.TodoTemplate{},
		&model.RewardCredit{},
	}

	for _, t := range tables {
		stmt := &gorm.Statement{DB: db}
		_ = stmt.Parse(t)
		tableName := stmt.Schema.Table
		log.Printf("处理表 %s ...", tableName)

		// 批量更新 client_uuid 为空的记录
		var rows []struct{ ID uint }
		db.Unscoped().Model(t).Select("id").Where("client_uuid = '' OR client_uuid IS NULL").Find(&rows)

		for _, row := range rows {
			db.Unscoped().Model(t).Where("id = ?", row.ID).
				Update("client_uuid", uuid.NewString())
		}
		log.Printf("  已补 %d 条", len(rows))
	}

	log.Println("✅ 全部完成")
}

func initDB() *gorm.DB {
	dsn := "family_user:root123456@tcp(127.0.0.1:3307)/family_planner?charset=utf8mb4&parseTime=True&loc=Local"
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("DB连接失败:", err)
	}
	return db
}
