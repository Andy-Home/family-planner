package router

import (
	"family-planner/backend/internal/config"
	"family-planner/backend/internal/handler"
	"family-planner/backend/internal/middleware"
	"family-planner/backend/internal/repository"
	"family-planner/backend/internal/service"
	"family-planner/backend/internal/util"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func SetupRouter(db *gorm.DB, cfg *config.Config) *gin.Engine {
	r := gin.Default()

	// 跨域中间件
	r.Use(func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET,POST,PUT,DELETE,OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type,Authorization")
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

	// ==== Repositories ====
	userRepo := repository.NewUserRepo(db)
	familyRepo := repository.NewFamilyRepo(db)
	courseRepo := repository.NewCourseRepo(db)
	childRepo := repository.NewChildRepo(db)
	workoutRepo := repository.NewWorkoutRepo(db)

	// ==== Services ====
	authService := service.NewAuthService(userRepo, familyRepo, cfg.JWTSecret)
	userService := service.NewUserService(userRepo)
	courseService := service.NewCourseService(courseRepo)
	childService := service.NewChildService(childRepo)
	workoutService := service.NewWorkoutService(workoutRepo)

	// ==== Handlers ====
	authHandler := handler.NewAuthHandler(authService)
	userHandler := handler.NewUserHandler(userService)
	courseHandler := handler.NewCourseHandler(courseService)
	childHandler := handler.NewChildHandler(childService)
	workoutHandler := handler.NewWorkoutHandler(workoutService)

	api := r.Group("/api/v1")
	{
		api.GET("/health", func(c *gin.Context) {
			c.JSON(200, gin.H{"status": "ok"})
		})

		// ==== 公开路由 ====
		auth := api.Group("/auth")
		{
			auth.POST("/register", authHandler.Register)
			auth.POST("/login", authHandler.Login)
		}

		// ==== 需要鉴权的路由 ====
		authed := api.Group("")
		authed.Use(middleware.JWTAuth(cfg.JWTSecret, userRepo))
		{
			// 当前用户
			authed.GET("/auth/me", authHandler.Me)

			// 用户管理
			users := authed.Group("/users")
			users.Use(middleware.RequirePermission(util.PermAdminUsers))
			{
				users.GET("", userHandler.List)
				users.POST("", userHandler.Create)
				users.PUT("/:id", userHandler.Update)
				users.DELETE("/:id", userHandler.Delete)
			}

			// 课程路由
			courses := authed.Group("/courses")
			{
				courses.POST("", courseHandler.Create)
				courses.GET("", courseHandler.ListByChild)
				courses.GET("/:id", courseHandler.Get)
				courses.PUT("/:id", courseHandler.Update)
				courses.DELETE("/:id", courseHandler.Delete)
				courses.POST("/:id/restore", courseHandler.Restore)
				courses.DELETE("/:id/force", courseHandler.ForceDelete)
				courses.POST("/:id/add", courseHandler.AddHours)
				courses.POST("/:id/consume", courseHandler.ConsumeHours)
				courses.GET("/:id/transactions", courseHandler.GetTransactions)
				courses.PUT("/:id/transactions/:txId", courseHandler.UpdateTransaction)
				courses.DELETE("/:id/transactions/:txId", courseHandler.DeleteTransaction)
				courses.POST("/:id/transactions/:txId/restore", courseHandler.RestoreTransaction)
			}

			// 孩子路由
			children := authed.Group("/children")
			{
				children.POST("", childHandler.Create)
				children.GET("", childHandler.List)
				children.DELETE("/:id", childHandler.Delete)
			}

			// 运动路由
			workout := authed.Group("/workouts")
			{
				workout.GET("/stats/max-levels", workoutHandler.GetMaxLevels)
				workout.GET("/trend", workoutHandler.Trend)
				workout.GET("", workoutHandler.List)
				workout.POST("", workoutHandler.Create)
				workout.GET("/:id", workoutHandler.Get)
				workout.PUT("/:id", workoutHandler.Update)
				workout.DELETE("/:id", workoutHandler.Delete)
			}
		}
	}

	return r
}
