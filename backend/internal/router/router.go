package router

import (
	"family-planner/backend/internal/client/deepseek"
	"family-planner/backend/internal/client/maimemo"
	"family-planner/backend/internal/config"
	"family-planner/backend/internal/middleware"
	"family-planner/backend/internal/util"

	authhandler "family-planner/backend/internal/modules/auth/handler"
	authrepository "family-planner/backend/internal/modules/auth/repository"
	authservice "family-planner/backend/internal/modules/auth/service"

	contenthandler "family-planner/backend/internal/modules/content/handler"
	contentrepository "family-planner/backend/internal/modules/content/repository"
	contentservice "family-planner/backend/internal/modules/content/service"

	coursehandler "family-planner/backend/internal/modules/course/handler"
	courserepository "family-planner/backend/internal/modules/course/repository"
	courseservice "family-planner/backend/internal/modules/course/service"

	financehandler "family-planner/backend/internal/modules/finance/handler"
	financerepository "family-planner/backend/internal/modules/finance/repository"
	financeservice "family-planner/backend/internal/modules/finance/service"

	rewardhandler "family-planner/backend/internal/modules/reward/handler"
	rewardrepository "family-planner/backend/internal/modules/reward/repository"
	rewardservice "family-planner/backend/internal/modules/reward/service"

	todohandler "family-planner/backend/internal/modules/todo/handler"
	todorepository "family-planner/backend/internal/modules/todo/repository"
	todoservice "family-planner/backend/internal/modules/todo/service"

	workouthandler "family-planner/backend/internal/modules/workout/handler"
	workoutrepository "family-planner/backend/internal/modules/workout/repository"
	workoutservice "family-planner/backend/internal/modules/workout/service"

	pethandler "family-planner/backend/internal/modules/pet/handler"
	petrepository "family-planner/backend/internal/modules/pet/repository"
	petservice "family-planner/backend/internal/modules/pet/service"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func SetupRouter(db *gorm.DB, cfg *config.Config, uploadDir string) *gin.Engine {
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
	userRepo := authrepository.NewUserRepo(db)
	familyRepo := authrepository.NewFamilyRepo(db)
	settingsRepo := authrepository.NewFamilySettingsRepo(db)
	courseRepo := courserepository.NewCourseRepo(db)
	pendingRepo := courserepository.NewPendingConsumptionRepo(db)
	workoutRepo := workoutrepository.NewWorkoutRepo(db)
	workoutPlanRepo := workoutrepository.NewWorkoutPlanRepo(db)
	todoRepo := todorepository.NewTodoRepo(db)
	itemRepo := todorepository.NewTodoItemRepo(db)
	pointRepo := rewardrepository.NewPointRepo(db)
	fragmentRepo := rewardrepository.NewFragmentRepo(db)
	creditRepo := rewardrepository.NewRewardCreditRepo(db)
	vocabSettingRepo := contentrepository.NewUserVocabSettingRepo(db)
	wordRepo := contentrepository.NewVocabWordRepo(db)
	articleRepo := contentrepository.NewArticleRepo(db)
	financeRepo := financerepository.NewFinanceRepo(db)
	petRepo := petrepository.NewPetRepo(db)

	deepseekClient := deepseek.NewClient(cfg.DeepSeekAPIKey, cfg.DeepSeekBaseURL)
	maimemoClient := maimemo.NewClient(cfg.MaimemoBaseURL)

	// ==== Services ====
	authService := authservice.NewAuthService(userRepo, familyRepo, settingsRepo, cfg.JWTSecret)
	userService := authservice.NewUserService(userRepo)
	courseService := courseservice.NewCourseService(courseRepo, userRepo)
	pendingService := courseservice.NewPendingConsumptionService(pendingRepo, courseRepo, todoRepo, userRepo)
	workoutPlanSvc := workoutservice.NewWorkoutPlanService(workoutPlanRepo, todoRepo)
	planSyncSvc := workoutservice.NewWorkoutPlanSyncService(workoutPlanRepo, todoRepo, itemRepo, workoutRepo)
	workoutService := workoutservice.NewWorkoutService(workoutRepo)
	pointService := rewardservice.NewPointService(pointRepo, settingsRepo)
	fragmentService := rewardservice.NewFragmentService(fragmentRepo)
	creditService := rewardservice.NewRewardCreditService(creditRepo, fragmentRepo)
	todoService := todoservice.NewTodoService(todoRepo, userRepo, pointService, fragmentService, pendingService,
		itemRepo, workoutRepo, workoutPlanRepo)
	vocabSvc := contentservice.NewVocabService(wordRepo, vocabSettingRepo, maimemoClient, cfg.TokenEncryptionKey)
	articleSvc := contentservice.NewArticleService(wordRepo, articleRepo, deepseekClient, cfg.DeepSeekModel)
	financeSvc := financeservice.NewFinanceService(financeRepo)
	petSvc := petservice.NewPetService(petRepo, pointService)

	// ==== Handlers ====
	authHandler := authhandler.NewAuthHandler(authService)
	userHandler := authhandler.NewUserHandler(userService)
	courseHandler := coursehandler.NewCourseHandler(courseService)
	workoutHandler := workouthandler.NewWorkoutHandler(workoutService)
	todoHandler := todohandler.NewTodoHandler(todoService, uploadDir)
	pointHandler := rewardhandler.NewPointHandler(pointService)
	fragmentHandler := rewardhandler.NewFragmentHandler(fragmentService)
	creditHandler := rewardhandler.NewRewardCreditHandler(creditService)
	pendingHandler := coursehandler.NewPendingConsumptionHandler(pendingService)
	approvalHandler := rewardhandler.NewApprovalHandler(pendingService, creditService)
	rewardImageHandler := rewardhandler.NewRewardImageHandler(uploadDir)
	workoutPlanHandler := workouthandler.NewWorkoutPlanHandler(workoutPlanSvc, planSyncSvc)
	vocabHandler := contenthandler.NewVocabHandler(vocabSvc)
	articleHandler := contenthandler.NewArticleHandler(articleSvc)
	financeHandler := financehandler.NewFinanceHandler(financeSvc)
	petHandler := pethandler.NewPetHandler(petSvc)

	r.GET("/api/v1/public/uploads/*path", rewardImageHandler.Serve)

	api := r.Group("/api/v1")
	{
		api.GET("/health", func(c *gin.Context) {
			c.JSON(200, gin.H{"status": "ok"})
		})

		// ==================== 👤 用户相关 ====================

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

			// ==================== 📚 课程管理 ====================
			// 课程路由
			courses := authed.Group("/courses")
			{
				courses.POST("/batch", courseHandler.BatchCreate)
				courses.GET("/all", courseHandler.ListByFamily)
				courses.GET("", courseHandler.List)
				courses.GET("/:id", courseHandler.Get)
				courses.PUT("/:id", courseHandler.Update)
				courses.DELETE("/:id", courseHandler.Delete)
				courses.POST("/:id/add", courseHandler.AddHours)
				courses.POST("/:id/consume", courseHandler.ConsumeHours)
				courses.GET("/:id/transactions", courseHandler.GetTransactions)
				courses.PUT("/:id/transactions/:txId", courseHandler.UpdateTransaction)
				courses.DELETE("/:id/transactions/:txId", courseHandler.DeleteTransaction)

				// 周期卡打卡
				courses.POST("/:id/check-in", courseHandler.CheckIn)
				courses.GET("/:id/visits", courseHandler.ListVisits)
				courses.GET("/:id/visits/stats", courseHandler.GetVisitStats)
				courses.DELETE("/:id/visits/:visitId", courseHandler.DeleteVisit)
			}

			// ==================== 🏋️ 运动管理 ====================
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
				workout.GET("/last-sets", workoutHandler.GetLastSets)
			}

			workoutPlans := authed.Group("/workouts/plans")
			{
				workoutPlans.GET("", workoutPlanHandler.List)
				workoutPlans.POST("", workoutPlanHandler.Create)
				workoutPlans.GET("/:id", workoutPlanHandler.Get)
				workoutPlans.PUT("/:id", workoutPlanHandler.Update)
				workoutPlans.DELETE("/:id", workoutPlanHandler.Delete)
				workoutPlans.POST("/:id/enqueue", workoutPlanHandler.Enqueue)
				workoutPlans.POST("/:id/regenerate-today", workoutPlanHandler.RegenerateToday)
				workoutPlans.POST("/sync-todos", workoutPlanHandler.SyncTodos)
			}

			// ==================== 📝 待办管理 ====================
			// ==== 待办分类 ====
			cats := authed.Group("/todo-categories")
			{
				cats.GET("", todoHandler.ListCategories)
				cats.POST("", middleware.RequirePermission(util.PermTodoCategory), todoHandler.CreateCategory)
				cats.PUT("/:id", middleware.RequirePermission(util.PermTodoCategory), todoHandler.UpdateCategory)
				cats.DELETE("/:id", middleware.RequirePermission(util.PermTodoCategory), todoHandler.DeleteCategory)
			}

			// ==== 待办标签 ====
			tags := authed.Group("/todo-tags")
			{
				tags.GET("", todoHandler.ListTags)
				tags.POST("", middleware.RequirePermission(util.PermTodoCategory), todoHandler.CreateTag)
				tags.PUT("/:id", middleware.RequirePermission(util.PermTodoCategory), todoHandler.UpdateTag)
				tags.DELETE("/:id", middleware.RequirePermission(util.PermTodoCategory), todoHandler.DeleteTag)
			}

			// ==== 待办 ====
			todos := authed.Group("/todos")
			{
				todos.GET("", todoHandler.ListTodos)
				todos.POST("", middleware.RequirePermission(util.PermTodoWrite), todoHandler.CreateTodo)
				todos.GET("/:id", todoHandler.GetTodo)
				todos.PUT("/:id", middleware.RequirePermission(util.PermTodoWrite), todoHandler.UpdateTodo)
				todos.DELETE("/:id", middleware.RequirePermission(util.PermTodoDelete), todoHandler.DeleteTodo)
				todos.PATCH("/:id/complete", middleware.RequirePermission(util.PermTodoWrite), todoHandler.CompleteTodo)
				todos.PATCH("/:id/uncomplete", middleware.RequirePermission(util.PermTodoWrite), todoHandler.UncompleteTodo)
				todos.GET("/:id/attachments", todoHandler.ListAttachments)
				todos.POST("/:id/attachments", middleware.RequirePermission(util.PermTodoUpload), todoHandler.UploadAttachment)
				todos.PUT("/:id/attachments/reorder", todoHandler.ReorderAttachments)
				todos.DELETE("/:id/attachments/:aid", middleware.RequirePermission(util.PermTodoDelete), todoHandler.DeleteAttachment)
				todos.PATCH("/:id/abandon", middleware.RequirePermission(util.PermTodoWrite), todoHandler.AbandonTodo)
				todos.PATCH("/:id/unabandon", middleware.RequirePermission(util.PermTodoWrite), todoHandler.UnabandonTodo)
				todos.PATCH("/:id/items/:itemId/toggle", todoHandler.ToggleItem)
				todos.GET("/:id/complete-preview", todoHandler.WorkoutCompletePreview)
				todos.POST("/batch-postpone", middleware.RequirePermission(util.PermTodoWrite), todoHandler.BatchPostpone)
			}

			pendings := authed.Group("/pending-consumptions")
			{
				pendings.GET("", middleware.RequirePermission(util.PermCourseRead), pendingHandler.List)
				pendings.GET("/count", middleware.RequirePermission(util.PermCourseRead), pendingHandler.CountPending)
				pendings.PUT("/:id", middleware.RequirePermission(util.PermCourseConfirm), pendingHandler.Update)
				pendings.POST("/:id/confirm", middleware.RequirePermission(util.PermCourseConfirm), pendingHandler.Confirm)
				pendings.POST("/:id/reject", middleware.RequirePermission(util.PermCourseConfirm), pendingHandler.Reject)
			}

			// ==== 待办模板（创建重复任务 + 碎片规则配置用）====
			authed.GET("/todo-templates", middleware.RequirePermission(util.PermTodoWrite), todoHandler.ListTemplates)
			authed.POST("/todo-templates", middleware.RequirePermission(util.PermTodoWrite), todoHandler.CreateTemplate)

			// ==== 附件下载 ====
			attachments := authed.Group("/attachments")
			{
				attachments.GET("/:id/download", todoHandler.DownloadAttachment)
			}

			// ==================== 🏆 奖励系统 ====================
			// 积分
			points := authed.Group("/points")
			{
				points.GET("/balance", middleware.RequirePermission(util.PermRewardRead), pointHandler.GetBalance)
				points.GET("/logs", middleware.RequirePermission(util.PermRewardRead), pointHandler.GetLogs)
			}

			// 碎片类型
			fragTypes := authed.Group("/fragment-types")
			{
				fragTypes.GET("", middleware.RequirePermission(util.PermRewardRead), fragmentHandler.ListTypes)
				fragTypes.POST("", middleware.RequirePermission(util.PermRewardManage), fragmentHandler.CreateType)
				fragTypes.PUT("/:id", middleware.RequirePermission(util.PermRewardManage), fragmentHandler.UpdateType)
				fragTypes.DELETE("/:id", middleware.RequirePermission(util.PermRewardManage), fragmentHandler.DeleteType)
			}

			// 碎片规则
			fragRules := authed.Group("/fragment-rules")
			{
				fragRules.GET("", middleware.RequirePermission(util.PermRewardRead), fragmentHandler.ListRules)
				fragRules.POST("", middleware.RequirePermission(util.PermRewardManage), fragmentHandler.CreateRule)
				fragRules.PUT("/:id", middleware.RequirePermission(util.PermRewardManage), fragmentHandler.UpdateRule)
				fragRules.DELETE("/:id", middleware.RequirePermission(util.PermRewardManage), fragmentHandler.DeleteRule)
			}

			// 碎片余额与流水
			fragments := authed.Group("/fragments")
			{
				fragments.GET("/balances", middleware.RequirePermission(util.PermRewardRead), fragmentHandler.GetBalances)
				fragments.GET("/logs", middleware.RequirePermission(util.PermRewardRead), fragmentHandler.GetLogs)
				fragments.POST("/award", middleware.RequirePermission(util.PermRewardManage), fragmentHandler.AwardManual)
			}

			// 上传（admin）
			authed.POST("/reward-images/upload", middleware.RequirePermission(util.PermRewardManage), rewardImageHandler.Upload)

			// 静态服务（所有登录用户可读）
			authed.GET("/uploads/*path", rewardImageHandler.Serve)

			// 兑换规则
			redemptionRules := authed.Group("/reward-redemption-rules")
			{
				redemptionRules.GET("", middleware.RequirePermission(util.PermRewardRead), creditHandler.ListRules)
				redemptionRules.POST("", middleware.RequirePermission(util.PermRewardManage), creditHandler.CreateRule)
				redemptionRules.PUT("/:id", middleware.RequirePermission(util.PermRewardManage), creditHandler.UpdateRule)
				redemptionRules.DELETE("/:id", middleware.RequirePermission(util.PermRewardManage), creditHandler.DeleteRule)
			}

			// 兑换
			authed.POST("/rewards/redeem", middleware.RequirePermission(util.PermRewardRedeem), creditHandler.Redeem)

			// 券
			credits := authed.Group("/reward-credits")
			{
				credits.GET("", middleware.RequirePermission(util.PermRewardRead), creditHandler.ListCredits)
				credits.GET("/status-count", middleware.RequirePermission(util.PermRewardRead), creditHandler.GetStatusCount)
				credits.POST("/award", middleware.RequirePermission(util.PermRewardManage), creditHandler.AwardManual)
				credits.POST("/:id/use", middleware.RequirePermission(util.PermRewardRedeem), creditHandler.UseCredit)
				credits.POST("/:id/confirm", middleware.RequirePermission(util.PermRewardConfirm), creditHandler.ConfirmCredit)
				credits.POST("/:id/reject", middleware.RequirePermission(util.PermRewardConfirm), creditHandler.RejectCredit)
			}

			authed.GET("/approvals/count", middleware.RequirePermission(util.PermCourseConfirm), approvalHandler.GetCount)

			// ==================== ⚙️ 家庭设置 ====================
			settings := authed.Group("/family-settings")
			{
				settings.GET("", middleware.RequirePermission(util.PermRewardRead), pointHandler.GetSettings)
				settings.PUT("", middleware.RequirePermission(util.PermRewardManage), pointHandler.UpdateSettings)
			}

			// ==================== 📚 词汇管理 ====================
			vocabGroup := authed.Group("/vocab")
			{
				// 统计只读，检查 Read 权限
				vocabGroup.GET("/stats", middleware.RequirePermission(util.PermVocabRead), vocabHandler.GetStats)

				// 配置 Token 和同步属于写操作，检查 Write 权限
				vocabGroup.POST("/settings/maimemo-token", middleware.RequirePermission(util.PermVocabWrite), vocabHandler.SaveToken)
				vocabGroup.GET("/settings/maimemo-token/status", middleware.RequirePermission(util.PermVocabRead), vocabHandler.GetTokenStatus)
				vocabGroup.POST("/settings/maimemo-token/verify", middleware.RequirePermission(util.PermVocabWrite), vocabHandler.VerifyToken)
				vocabGroup.POST("/sync/full", middleware.RequirePermission(util.PermVocabWrite), vocabHandler.SyncFull)
				vocabGroup.POST("/sync/today", middleware.RequirePermission(util.PermVocabWrite), vocabHandler.SyncToday)
				vocabGroup.POST("/generate", middleware.RequirePermission(util.PermVocabWrite), articleHandler.Generate)
				vocabGroup.GET("/tasks/:id", middleware.RequirePermission(util.PermVocabRead), articleHandler.GetTaskStatus)
			}

			// ==================== 💰 财务管理 ====================
			financeGroup := authed.Group("/finance")
			{
				financeGroup.GET("/accounts", financeHandler.ListAccounts)
				financeGroup.POST("/accounts", financeHandler.CreateAccount)
				financeGroup.PUT("/accounts/:id", financeHandler.UpdateAccount)
				financeGroup.DELETE("/accounts/:id", financeHandler.DeleteAccount)

				financeGroup.GET("/transactions", financeHandler.ListTransactions)
				financeGroup.POST("/transactions", financeHandler.CreateTransaction)
				financeGroup.PUT("/transactions/:id", financeHandler.UpdateTransaction)
				financeGroup.DELETE("/transactions/:id", financeHandler.DeleteTransaction)

				financeGroup.POST("/transfers", financeHandler.CreateTransfer)

				financeGroup.GET("/plans", financeHandler.ListPlans)
				financeGroup.POST("/plans", financeHandler.CreatePlan)
				financeGroup.POST("/plans/deposit", financeHandler.DepositToPlan)
				financeGroup.PUT("/plans/:id", financeHandler.UpdatePlan)
				financeGroup.POST("/plans/withdraw", financeHandler.WithdrawFromPlan)

				financeGroup.GET("/categories", financeHandler.ListCategories)
				financeGroup.POST("/categories", financeHandler.CreateCategory)
				financeGroup.PUT("/categories/:id", financeHandler.UpdateCategory)
				financeGroup.DELETE("/categories/:id", financeHandler.DeleteCategory)
			}

			// ==================== 宠物管理 ====================
			pet := authed.Group("/pet")
			{
				pet.GET("/species", petHandler.ListSpecies)
				pet.GET("", petHandler.GetMyPet)
				pet.POST("/adopt", petHandler.Adopt)
				pet.PATCH("/:id", petHandler.Rename)
				pet.POST("/:id/feed", petHandler.Feed)
				pet.POST("/:id/play", petHandler.Play)
				pet.GET("/:id/logs", petHandler.GetLogs)

				pet.GET("/decorations", petHandler.ListDecorations)
				pet.POST("/decorations/:id/buy", petHandler.BuyDecoration)
				pet.GET("/inventory", petHandler.GetInventory)
				pet.POST("/:id/equip", petHandler.Equip)
				pet.POST("/:id/unequip", petHandler.Unequip)
			}
		}
	}

	return r
}
