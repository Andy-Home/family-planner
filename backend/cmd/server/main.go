package main

import (
	"family-planner/backend/internal/router"
	"fmt"
	"log"
)

func main() {
	// 初始化路由（后续填充）
	r := router.SetupRouter()

	// 启动服务器
	fmt.Println("🚀 Go 后端启动在 http://localhost:8080")
	if err := r.Run(":8080"); err != nil {
		log.Fatal("启动失败:", err)
	}
}
