package router

import (
	"family-planner/backend/internal/app"
	"family-planner/backend/internal/config"
	"family-planner/backend/internal/middleware"
	"family-planner/backend/internal/util"

	"github.com/gin-gonic/gin"
)

func SetupRouter(c *app.Container, cfg *config.Config) *gin.Engine {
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

	r.GET("/api/v1/public/uploads/*path", c.Reward.RewardImageHandler.Serve)

	api := r.Group("/api/v1")
	{
		api.GET("/health", func(c *gin.Context) {
			c.JSON(200, gin.H{"status": "ok"})
		})

		// ==================== 👤 用户相关 ====================

		auth := api.Group("/auth")
		{
			auth.POST("/register", c.Auth.AuthHandler.Register)
			auth.POST("/login", c.Auth.AuthHandler.Login)
		}

		// ==== 需要鉴权的路由 ====
		authed := api.Group("")
		authed.Use(middleware.JWTAuth(cfg.JWTSecret, c.Auth.UserRepo))
		{
			// 当前用户
			authed.GET("/auth/me", c.Auth.AuthHandler.Me)

			// 用户管理
			users := authed.Group("/users")
			users.Use(middleware.RequirePermission(util.PermAdminUsers))
			{
				users.GET("", c.Auth.UserHandler.List)
				users.POST("", c.Auth.UserHandler.Create)
				users.PUT("/:id", c.Auth.UserHandler.Update)
				users.DELETE("/:id", c.Auth.UserHandler.Delete)
			}

			// ==================== 📚 课程管理 ====================
			// 课程路由
			courses := authed.Group("/courses")
			{
				courses.POST("/batch", c.Course.CourseHandler.BatchCreate)
				courses.GET("/all", c.Course.CourseHandler.ListByFamily)
				courses.GET("", c.Course.CourseHandler.List)
				courses.GET("/:id", c.Course.CourseHandler.Get)
				courses.PUT("/:id", c.Course.CourseHandler.Update)
				courses.DELETE("/:id", c.Course.CourseHandler.Delete)
				courses.POST("/:id/add", c.Course.CourseHandler.AddHours)
				courses.POST("/:id/consume", c.Course.CourseHandler.ConsumeHours)
				courses.GET("/:id/transactions", c.Course.CourseHandler.GetTransactions)
				courses.PUT("/:id/transactions/:txId", c.Course.CourseHandler.UpdateTransaction)
				courses.DELETE("/:id/transactions/:txId", c.Course.CourseHandler.DeleteTransaction)

				// 周期卡打卡
				courses.POST("/:id/check-in", c.Course.CourseHandler.CheckIn)
				courses.GET("/:id/visits", c.Course.CourseHandler.ListVisits)
				courses.GET("/:id/visits/stats", c.Course.CourseHandler.GetVisitStats)
				courses.DELETE("/:id/visits/:visitId", c.Course.CourseHandler.DeleteVisit)
			}

			pendings := authed.Group("/pending-consumptions")
			{
				pendings.GET("", middleware.RequirePermission(util.PermCourseRead), c.Course.PendingHandler.List)
				pendings.GET("/count", middleware.RequirePermission(util.PermCourseRead), c.Course.PendingHandler.CountPending)
				pendings.PUT("/:id", middleware.RequirePermission(util.PermCourseConfirm), c.Course.PendingHandler.Update)
				pendings.POST("/:id/confirm", middleware.RequirePermission(util.PermCourseConfirm), c.Course.PendingHandler.Confirm)
				pendings.POST("/:id/reject", middleware.RequirePermission(util.PermCourseConfirm), c.Course.PendingHandler.Reject)
			}

			// ==================== 🏋️ 运动管理 ====================
			// 运动路由
			workout := authed.Group("/workouts")
			{
				workout.GET("/stats/max-levels", c.Workout.WorkoutHandler.GetMaxLevels)
				workout.GET("/trend", c.Workout.WorkoutHandler.Trend)
				workout.GET("", c.Workout.WorkoutHandler.List)
				workout.POST("", c.Workout.WorkoutHandler.Create)
				workout.GET("/:id", c.Workout.WorkoutHandler.Get)
				workout.PUT("/:id", c.Workout.WorkoutHandler.Update)
				workout.DELETE("/:id", c.Workout.WorkoutHandler.Delete)
				workout.GET("/last-sets", c.Workout.WorkoutHandler.GetLastSets)
			}

			workoutPlans := authed.Group("/workouts/plans")
			{
				workoutPlans.GET("", c.Workout.WorkoutPlanHandler.List)
				workoutPlans.POST("", c.Workout.WorkoutPlanHandler.Create)
				workoutPlans.GET("/:id", c.Workout.WorkoutPlanHandler.Get)
				workoutPlans.PUT("/:id", c.Workout.WorkoutPlanHandler.Update)
				workoutPlans.DELETE("/:id", c.Workout.WorkoutPlanHandler.Delete)
				workoutPlans.POST("/:id/enqueue", c.Workout.WorkoutPlanHandler.Enqueue)
				workoutPlans.POST("/:id/regenerate-today", c.Workout.WorkoutPlanHandler.RegenerateToday)
				workoutPlans.POST("/sync-todos", c.Workout.WorkoutPlanHandler.SyncTodos)
			}

			// ==================== 📝 待办管理 ====================
			// ==== 待办分类 ====
			cats := authed.Group("/todo-categories")
			{
				cats.GET("", c.Todo.TodoHandler.ListCategories)
				cats.POST("", middleware.RequirePermission(util.PermTodoCategory), c.Todo.TodoHandler.CreateCategory)
				cats.PUT("/:id", middleware.RequirePermission(util.PermTodoCategory), c.Todo.TodoHandler.UpdateCategory)
				cats.DELETE("/:id", middleware.RequirePermission(util.PermTodoCategory), c.Todo.TodoHandler.DeleteCategory)
			}

			// ==== 待办标签 ====
			tags := authed.Group("/todo-tags")
			{
				tags.GET("", c.Todo.TodoHandler.ListTags)
				tags.POST("", middleware.RequirePermission(util.PermTodoCategory), c.Todo.TodoHandler.CreateTag)
				tags.PUT("/:id", middleware.RequirePermission(util.PermTodoCategory), c.Todo.TodoHandler.UpdateTag)
				tags.DELETE("/:id", middleware.RequirePermission(util.PermTodoCategory), c.Todo.TodoHandler.DeleteTag)
			}

			// ==== 待办 ====
			todos := authed.Group("/todos")
			{
				todos.GET("", c.Todo.TodoHandler.ListTodos)
				todos.POST("", middleware.RequirePermission(util.PermTodoWrite), c.Todo.TodoHandler.CreateTodo)
				todos.GET("/:id", c.Todo.TodoHandler.GetTodo)
				todos.PUT("/:id", middleware.RequirePermission(util.PermTodoWrite), c.Todo.TodoHandler.UpdateTodo)
				todos.DELETE("/:id", middleware.RequirePermission(util.PermTodoDelete), c.Todo.TodoHandler.DeleteTodo)
				todos.PATCH("/:id/complete", middleware.RequirePermission(util.PermTodoWrite), c.Todo.TodoHandler.CompleteTodo)
				todos.PATCH("/:id/uncomplete", middleware.RequirePermission(util.PermTodoWrite), c.Todo.TodoHandler.UncompleteTodo)
				todos.GET("/:id/attachments", c.Todo.TodoHandler.ListAttachments)
				todos.POST("/:id/attachments", middleware.RequirePermission(util.PermTodoUpload), c.Todo.TodoHandler.UploadAttachment)
				todos.PUT("/:id/attachments/reorder", c.Todo.TodoHandler.ReorderAttachments)
				todos.DELETE("/:id/attachments/:aid", middleware.RequirePermission(util.PermTodoDelete), c.Todo.TodoHandler.DeleteAttachment)
				todos.PATCH("/:id/abandon", middleware.RequirePermission(util.PermTodoWrite), c.Todo.TodoHandler.AbandonTodo)
				todos.PATCH("/:id/unabandon", middleware.RequirePermission(util.PermTodoWrite), c.Todo.TodoHandler.UnabandonTodo)
				todos.PATCH("/:id/items/:itemId/toggle", c.Todo.TodoHandler.ToggleItem)
				todos.GET("/:id/complete-preview", c.Todo.TodoHandler.WorkoutCompletePreview)
				todos.POST("/batch-postpone", middleware.RequirePermission(util.PermTodoWrite), c.Todo.TodoHandler.BatchPostpone)
			}

			// ==== 待办模板（创建重复任务 + 碎片规则配置用）====
			authed.GET("/todo-templates", middleware.RequirePermission(util.PermTodoWrite), c.Todo.TodoHandler.ListTemplates)
			authed.POST("/todo-templates", middleware.RequirePermission(util.PermTodoWrite), c.Todo.TodoHandler.CreateTemplate)

			// ==== 附件下载 ====
			attachments := authed.Group("/attachments")
			{
				attachments.GET("/:id/download", c.Todo.TodoHandler.DownloadAttachment)
			}

			// ==================== 🏆 奖励系统 ====================
			// 积分
			points := authed.Group("/points")
			{
				points.GET("/balance", middleware.RequirePermission(util.PermRewardRead), c.Reward.PointHandler.GetBalance)
				points.GET("/logs", middleware.RequirePermission(util.PermRewardRead), c.Reward.PointHandler.GetLogs)
			}

			// 碎片类型
			fragTypes := authed.Group("/fragment-types")
			{
				fragTypes.GET("", middleware.RequirePermission(util.PermRewardRead), c.Reward.FragmentHandler.ListTypes)
				fragTypes.POST("", middleware.RequirePermission(util.PermRewardManage), c.Reward.FragmentHandler.CreateType)
				fragTypes.PUT("/:id", middleware.RequirePermission(util.PermRewardManage), c.Reward.FragmentHandler.UpdateType)
				fragTypes.DELETE("/:id", middleware.RequirePermission(util.PermRewardManage), c.Reward.FragmentHandler.DeleteType)
			}

			// 碎片规则
			fragRules := authed.Group("/fragment-rules")
			{
				fragRules.GET("", middleware.RequirePermission(util.PermRewardRead), c.Reward.FragmentHandler.ListRules)
				fragRules.POST("", middleware.RequirePermission(util.PermRewardManage), c.Reward.FragmentHandler.CreateRule)
				fragRules.PUT("/:id", middleware.RequirePermission(util.PermRewardManage), c.Reward.FragmentHandler.UpdateRule)
				fragRules.DELETE("/:id", middleware.RequirePermission(util.PermRewardManage), c.Reward.FragmentHandler.DeleteRule)
			}

			// 碎片余额与流水
			fragments := authed.Group("/fragments")
			{
				fragments.GET("/balances", middleware.RequirePermission(util.PermRewardRead), c.Reward.FragmentHandler.GetBalances)
				fragments.GET("/logs", middleware.RequirePermission(util.PermRewardRead), c.Reward.FragmentHandler.GetLogs)
				fragments.POST("/award", middleware.RequirePermission(util.PermRewardManage), c.Reward.FragmentHandler.AwardManual)
			}

			// 上传（admin）
			authed.POST("/reward-images/upload", middleware.RequirePermission(util.PermRewardManage), c.Reward.RewardImageHandler.Upload)

			// 静态服务（所有登录用户可读）
			authed.GET("/uploads/*path", c.Reward.RewardImageHandler.Serve)

			// 兑换规则
			redemptionRules := authed.Group("/reward-redemption-rules")
			{
				redemptionRules.GET("", middleware.RequirePermission(util.PermRewardRead), c.Reward.CreditHandler.ListRules)
				redemptionRules.POST("", middleware.RequirePermission(util.PermRewardManage), c.Reward.CreditHandler.CreateRule)
				redemptionRules.PUT("/:id", middleware.RequirePermission(util.PermRewardManage), c.Reward.CreditHandler.UpdateRule)
				redemptionRules.DELETE("/:id", middleware.RequirePermission(util.PermRewardManage), c.Reward.CreditHandler.DeleteRule)
			}

			// 兑换
			authed.POST("/rewards/redeem", middleware.RequirePermission(util.PermRewardRedeem), c.Reward.CreditHandler.Redeem)

			// 券
			credits := authed.Group("/reward-credits")
			{
				credits.GET("", middleware.RequirePermission(util.PermRewardRead), c.Reward.CreditHandler.ListCredits)
				credits.GET("/status-count", middleware.RequirePermission(util.PermRewardRead), c.Reward.CreditHandler.GetStatusCount)
				credits.POST("/award", middleware.RequirePermission(util.PermRewardManage), c.Reward.CreditHandler.AwardManual)
				credits.POST("/:id/use", middleware.RequirePermission(util.PermRewardRedeem), c.Reward.CreditHandler.UseCredit)
				credits.POST("/:id/confirm", middleware.RequirePermission(util.PermRewardConfirm), c.Reward.CreditHandler.ConfirmCredit)
				credits.POST("/:id/reject", middleware.RequirePermission(util.PermRewardConfirm), c.Reward.CreditHandler.RejectCredit)
			}

			authed.GET("/approvals/count", middleware.RequirePermission(util.PermCourseConfirm), c.Reward.ApprovalHandler.GetCount)

			// ==================== ⚙️ 家庭设置 ====================
			settings := authed.Group("/family-settings")
			{
				settings.GET("", middleware.RequirePermission(util.PermRewardRead), c.Reward.PointHandler.GetSettings)
				settings.PUT("", middleware.RequirePermission(util.PermRewardManage), c.Reward.PointHandler.UpdateSettings)
			}

			// ==================== 📚 词汇管理 ====================
			vocabGroup := authed.Group("/vocab")
			{
				// 统计只读，检查 Read 权限
				vocabGroup.GET("/stats", middleware.RequirePermission(util.PermVocabRead), c.Content.VocabHandler.GetStats)

				// 配置 Token 和同步属于写操作，检查 Write 权限
				vocabGroup.POST("/settings/maimemo-token", middleware.RequirePermission(util.PermVocabWrite), c.Content.VocabHandler.SaveToken)
				vocabGroup.GET("/settings/maimemo-token/status", middleware.RequirePermission(util.PermVocabRead), c.Content.VocabHandler.GetTokenStatus)
				vocabGroup.POST("/settings/maimemo-token/verify", middleware.RequirePermission(util.PermVocabWrite), c.Content.VocabHandler.VerifyToken)
				vocabGroup.POST("/sync/full", middleware.RequirePermission(util.PermVocabWrite), c.Content.VocabHandler.SyncFull)
				vocabGroup.POST("/sync/today", middleware.RequirePermission(util.PermVocabWrite), c.Content.VocabHandler.SyncToday)
				vocabGroup.POST("/generate", middleware.RequirePermission(util.PermVocabWrite), c.Content.ArticleHandler.Generate)
				vocabGroup.GET("/tasks/:id", middleware.RequirePermission(util.PermVocabRead), c.Content.ArticleHandler.GetTaskStatus)
			}

			// ==================== 💰 财务管理 ====================
			financeGroup := authed.Group("/finance")
			{
				financeGroup.GET("/accounts", c.Finance.FinanceHandler.ListAccounts)
				financeGroup.POST("/accounts", c.Finance.FinanceHandler.CreateAccount)
				financeGroup.PUT("/accounts/:id", c.Finance.FinanceHandler.UpdateAccount)
				financeGroup.DELETE("/accounts/:id", c.Finance.FinanceHandler.DeleteAccount)

				financeGroup.GET("/transactions", c.Finance.FinanceHandler.ListTransactions)
				financeGroup.POST("/transactions", c.Finance.FinanceHandler.CreateTransaction)
				financeGroup.PUT("/transactions/:id", c.Finance.FinanceHandler.UpdateTransaction)
				financeGroup.DELETE("/transactions/:id", c.Finance.FinanceHandler.DeleteTransaction)

				financeGroup.POST("/transfers", c.Finance.FinanceHandler.CreateTransfer)

				financeGroup.GET("/plans", c.Finance.FinanceHandler.ListPlans)
				financeGroup.POST("/plans", c.Finance.FinanceHandler.CreatePlan)
				financeGroup.POST("/plans/deposit", c.Finance.FinanceHandler.DepositToPlan)
				financeGroup.PUT("/plans/:id", c.Finance.FinanceHandler.UpdatePlan)
				financeGroup.POST("/plans/withdraw", c.Finance.FinanceHandler.WithdrawFromPlan)

				financeGroup.GET("/categories", c.Finance.FinanceHandler.ListCategories)
				financeGroup.POST("/categories", c.Finance.FinanceHandler.CreateCategory)
				financeGroup.PUT("/categories/:id", c.Finance.FinanceHandler.UpdateCategory)
				financeGroup.DELETE("/categories/:id", c.Finance.FinanceHandler.DeleteCategory)
			}

			// ==================== 宠物管理 ====================
			// 用户端
			pet := authed.Group("/pet")
			{
				pet.GET("/species", c.Pet.PetHandler.ListSpecies)
				pet.GET("", c.Pet.PetHandler.GetMyPet)
				pet.POST("/adopt", c.Pet.PetHandler.Adopt)
				pet.PATCH("/:id", c.Pet.PetHandler.Rename)
				pet.POST("/:id/feed", c.Pet.PetHandler.Feed)
				pet.POST("/:id/play", c.Pet.PetHandler.Play)
				pet.GET("/:id/logs", c.Pet.PetHandler.GetLogs)
				pet.GET("/decorations", c.Pet.PetHandler.ListDecorations)
				pet.POST("/decorations/:id/buy", c.Pet.PetHandler.BuyDecoration)
				pet.GET("/inventory", c.Pet.PetHandler.GetInventory)
				pet.POST("/:id/equip", c.Pet.PetHandler.Equip)
				pet.POST("/:id/unequip", c.Pet.PetHandler.Unequip)
			}

			// 管理端（需要 pet:manage 权限）
			petAdmin := authed.Group("/pet/admin")
			petAdmin.Use(middleware.RequirePermission(util.PermPetManage))
			{
				petAdmin.GET("/species", c.Pet.PetHandler.ListAllSpecies)
				petAdmin.POST("/species", c.Pet.PetHandler.CreateSpecies)
				petAdmin.PUT("/species/:id", c.Pet.PetHandler.UpdateSpecies)
				petAdmin.DELETE("/species/:id", c.Pet.PetHandler.DeleteSpecies)
				petAdmin.GET("/decorations", c.Pet.PetHandler.ListAllDecorations)
				petAdmin.POST("/decorations", c.Pet.PetHandler.CreateDecoration)
				petAdmin.PUT("/decorations/:id", c.Pet.PetHandler.UpdateDecoration)
				petAdmin.DELETE("/decorations/:id", c.Pet.PetHandler.DeleteDecoration)
			}
		}
	}

	return r
}
