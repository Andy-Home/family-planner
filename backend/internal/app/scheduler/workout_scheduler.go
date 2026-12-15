package scheduler

import (
	"log/slog"

	"github.com/robfig/cron/v3"
)

// WorkoutPlanSyncer 训练计划同步接口
// *service.WorkoutPlanSyncService 自动满足
type WorkoutPlanSyncer interface {
	SyncTodos(familyID uint) (success []string, failed []string)
}

// FamilyIDLister 获取所有家庭 ID
// *repository.UserRepo 自动满足
type FamilyIDLister interface {
	ListAllIDs() ([]uint, error)
}

func startWorkoutPlanScheduler(
	c *cron.Cron,
	planSyncSvc WorkoutPlanSyncer,
	familyLister FamilyIDLister,
) {
	if planSyncSvc == nil || familyLister == nil {
		slog.Warn("⚠️ WorkoutPlanSyncSvc 或 FamilyIDLister 未初始化，跳过训练计划定时任务")
		return
	}

	// 每天 00:05 执行
	_, err := c.AddFunc("5 0 * * *", func() {
		slog.Info("⏰ 开始执行每日训练计划生成任务")

		familyIDs, err := familyLister.ListAllIDs()
		if err != nil {
			slog.Error("获取家庭列表失败", "err", err)
			return
		}

		for _, fid := range familyIDs {
			success, failed := planSyncSvc.SyncTodos(fid)
			if len(failed) > 0 {
				slog.Error("计划生成失败", "family_id", fid, "failed", failed)
			}
			if len(success) > 0 {
				slog.Info("计划生成成功", "family_id", fid, "success", success)
			}
		}
	})

	if err != nil {
		slog.Error("❌ 注册训练计划定时任务失败", "err", err)
		return
	}
	slog.Info("⏰ 训练计划定时任务已注册 (每天 00:05 执行)")
}
