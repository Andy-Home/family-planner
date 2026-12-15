package app

import (
	"family-planner/backend/internal/client/deepseek"
	"family-planner/backend/internal/client/maimemo"
	"family-planner/backend/internal/config"

	"family-planner/backend/internal/modules/auth"
	"family-planner/backend/internal/modules/content"
	"family-planner/backend/internal/modules/course"
	"family-planner/backend/internal/modules/finance"
	"family-planner/backend/internal/modules/pet"
	"family-planner/backend/internal/modules/reward"
	"family-planner/backend/internal/modules/todo"
	"family-planner/backend/internal/modules/workout"

	"gorm.io/gorm"
)

// Container 持有所有 Repo / Service / Handler 实例
// 在 Initialize 时一次性创建，后续任何地方都可以通过 Container 访问
type Container struct {
	DB      *gorm.DB
	Auth    *auth.AuthModule
	Content *content.ContentModule
	Course  *course.CourseModule
	Finance *finance.FinanceModule
	Pet     *pet.PetModule
	Reward  *reward.RewardModule
	Todo    *todo.TodoModule
	Workout *workout.WorkoutModule

	// ============ 外部客户端 ============
	DeepSeekClient *deepseek.Client
	MaiMemoClient  *maimemo.Client
}

// Init 初始化所有依赖
func Init(db *gorm.DB, cfg *config.Config, uploadDir string) *Container {
	c := &Container{
		Auth:    &auth.AuthModule{},
		Content: &content.ContentModule{},
		Course:  &course.CourseModule{},
		Finance: &finance.FinanceModule{},
		Pet:     &pet.PetModule{},
		Reward:  &reward.RewardModule{},
		Todo:    &todo.TodoModule{},
		Workout: &workout.WorkoutModule{},
		DB:      db,
	}

	c.DeepSeekClient = deepseek.NewClient(cfg.DeepSeekAPIKey, cfg.DeepSeekBaseURL)
	c.MaiMemoClient = maimemo.NewClient(cfg.MaimemoBaseURL)

	// ============================================================
	// 阶段 1：所有 Repo
	// ============================================================
	c.Auth.InitRepo(c.DB)
	c.Content.InitRepo(c.DB)
	c.Course.InitRepo(c.DB)
	c.Finance.InitRepo(c.DB)
	c.Pet.InitRepo(c.DB)
	c.Reward.InitRepo(c.DB)
	c.Todo.InitRepo(c.DB)
	c.Workout.InitRepo(c.DB)

	// ============================================================
	// 阶段 2：所有 Service（按依赖顺序）
	// ============================================================
	c.Auth.InitService(cfg)
	c.Content.InitService(cfg, c.DeepSeekClient, c.MaiMemoClient)
	c.Course.InitService(c.Auth.UserRepo, c.Todo.TodoRepo)
	c.Finance.InitService()
	c.Reward.InitService(c.Auth.SettingRepo)
	c.Pet.InitService(c.Reward.PointService)

	c.Todo.InitService(c.Auth.UserRepo, c.Reward.PointService,
		c.Reward.FragmentService, c.Course.PendingService, c.Workout.WorkoutRepo,
		c.Workout.WorkoutPlanRepo, c.Pet.PetService)
	c.Workout.InitService(c.Todo.TodoRepo, c.Todo.TodoItemRepo)

	// ============================================================
	// 阶段 3：所有 Handler
	// ============================================================
	c.Auth.InitHandler()
	c.Content.InitHandler()
	c.Course.InitHandler()
	c.Finance.InitHandler()
	c.Pet.InitHandler()
	c.Reward.InitHandler(uploadDir, c.Course.PendingService)
	c.Todo.InitHandler(uploadDir)
	c.Workout.InitHandler()

	return c
}
