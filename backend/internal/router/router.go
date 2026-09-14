package router

import (
	"family-planner/backend/internal/handler"
	"family-planner/backend/internal/repository"
	"family-planner/backend/internal/service"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func SetupRouter(db *gorm.DB) *gin.Engine {
	r := gin.Default()

	// 跨域中间件
	r.Use(func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET,POST,PUT,DELETE,OPTIONS")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	})

	// 健康检查
	r.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "pong"})
	})

	// 初始化课程模块
	courseRepo := repository.NewCourseRepo(db)
	courseService := service.NewCourseService(courseRepo)
	courseHandler := handler.NewCourseHandler(courseService)

	// 初始化孩子模块
	childRepo := repository.NewChildRepo(db)
	childService := service.NewChildService(childRepo)
	childHandler := handler.NewChildHandler(childService)

	//初始化锻炼模块
	workoutRepo := repository.NewWorkoutRepo(db)
	workoutService := service.NewWorkoutService(workoutRepo)
	workoutHandler := handler.NewWorkoutHandler(workoutService)

	api := r.Group("/api/v1")
	{
		api.GET("/health", func(c *gin.Context) {
			c.JSON(200, gin.H{"status": "ok"})
		})

		// 课程路由
		courses := api.Group("/courses")
		{
			courses.POST("", courseHandler.Create)                                            // 创建课程
			courses.GET("", courseHandler.ListByChild)                                        // 按孩子查询列表
			courses.GET("/:id", courseHandler.Get)                                            // 获取单个课程
			courses.PUT("/:id", courseHandler.Update)                                         // 更新课程（需实现）
			courses.DELETE("/:id", courseHandler.Delete)                                      // 删除课程
			courses.POST("/:id/restore", courseHandler.Restore)                               // 恢复
			courses.DELETE("/:id/force", courseHandler.ForceDelete)                           // 永久删除
			courses.POST("/:id/add", courseHandler.AddHours)                                  // 增加课时
			courses.POST("/:id/consume", courseHandler.ConsumeHours)                          // 消耗课时
			courses.GET("/:id/transactions", courseHandler.GetTransactions)                   // 交易流水
			courses.PUT("/:id/transactions/:txId", courseHandler.UpdateTransaction)           // 更新交易流水
			courses.DELETE("/:id/transactions/:txId", courseHandler.DeleteTransaction)        // 删除交易流水
			courses.POST("/:id/transactions/:txId/restore", courseHandler.RestoreTransaction) // 还原交易流水
		}

		children := api.Group("/children")
		{
			children.POST("", childHandler.Create)       // 创建孩子
			children.GET("", childHandler.List)          // 获取所有孩子
			children.DELETE("/:id", childHandler.Delete) // 删除孩子
		}

		workout := api.Group("/workouts")
		{
			workout.GET("", workoutHandler.List)
			workout.POST("", workoutHandler.Create)
			workout.GET("/:id", workoutHandler.Get)
			workout.PUT("/:id", workoutHandler.Update)
			workout.DELETE("/:id", workoutHandler.Delete)
			workout.GET("/trend", workoutHandler.Trend)
			workout.GET("/stats/max-levels", workoutHandler.GetMaxLevels)
		}
	}

	return r
}
