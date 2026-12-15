package scheduler

import (
	"log/slog"

	petrepo "family-planner/backend/internal/modules/pet/repository"

	"github.com/robfig/cron/v3"
)

func startPetScheduler(c *cron.Cron, petRepo *petrepo.PetRepo) {
	if petRepo == nil {
		slog.Warn("⚠️ PetRepo 未初始化，跳过宠物定时任务")
		return
	}

	// 每小时执行
	_, err := c.AddFunc("0 * * * *", func() {
		slog.Info("⏰ 宠物状态更新")
		if err := petRepo.UpdateAllHungerAndMood(); err != nil {
			slog.Error("更新宠物状态失败", "err", err)
		}
	})
	if err != nil {
		slog.Error("注册宠物定时任务失败", "err", err)
	}
}
