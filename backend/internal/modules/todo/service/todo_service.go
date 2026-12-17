package service

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"family-planner/backend/internal/model"
	"family-planner/backend/internal/modules/todo/dto"
	workout "family-planner/backend/internal/modules/workout/domain"
	"family-planner/backend/internal/shared/contract"
	"family-planner/backend/internal/util"

	"gorm.io/gorm"
)

// PointAwarder 定义 Todo 完成和撤销时所需的积分能力。
type PointAwarder interface {
	AwardPoints(familyID uint, todo *model.Todo) error
	RevokePoints(familyID uint, todo *model.Todo) error
}

// FragmentAwarder 定义 Todo 完成和撤销时所需的碎片奖励能力。
type FragmentAwarder interface {
	AwardFragmentsForCompletion(familyID uint, todo *model.Todo) error
	RevokeFragments(familyID uint, todo *model.Todo) error
}

// PendingConsumptionManager 定义课程待办对应的待确认消费管理能力。
type PendingConsumptionManager interface {
	Create(familyID, creatorID uint, todo *model.Todo) error
	DeleteByTodo(todoID uint) error
}

type PetExpAwarder interface {
	AwardExpForCompletion(familyID, userID uint, exp int) error
	RevokeExpForUncompletion(familyID, userID uint, exp int) error
}

type TodoService struct {
	repo            contract.TodoRepository
	userRepo        contract.UserRepository
	pointService    PointAwarder
	fragmentService FragmentAwarder
	pendingService  PendingConsumptionManager
	itemRepo        contract.TodoItemRepository
	workoutRepo     contract.WorkoutRepository
	planRepo        contract.WorkoutPlanRepository
	petExpAwarder   PetExpAwarder
}

func NewTodoService(
	repo contract.TodoRepository,
	userRepo contract.UserRepository,
	pointService PointAwarder,
	fragmentService FragmentAwarder,
	pendingService PendingConsumptionManager,
	itemRepo contract.TodoItemRepository,
	workoutRepo contract.WorkoutRepository,
	planRepo contract.WorkoutPlanRepository,
	petExpAwarder PetExpAwarder,
) *TodoService {
	return &TodoService{
		repo:            repo,
		userRepo:        userRepo,
		pointService:    pointService,
		fragmentService: fragmentService,
		pendingService:  pendingService,
		itemRepo:        itemRepo,
		workoutRepo:     workoutRepo,
		planRepo:        planRepo,
		petExpAwarder:   petExpAwarder,
	}
}

type TodoFilter = contract.TodoFilter

// ============ TODO ============

func (s *TodoService) CreateTodo(familyID, creatorID uint, req dto.CreateTodoReq) (*model.Todo, error) {
	// 校验承担人
	assignee, err := s.userRepo.FindByID(req.AssigneeID)
	if err != nil || assignee.FamilyID != familyID {
		return nil, errors.New("承担人无效")
	}

	// 分类处理
	categoryID := req.CategoryID
	if categoryID == 0 {
		defCat, err := s.repo.EnsureDefaultCategory(familyID)
		if err != nil {
			return nil, err
		}
		categoryID = defCat.ID
	}

	// 积分
	points := req.PointsPerCompletion
	if points <= 0 {
		points = 1
	}

	startDate := req.StartDate
	if startDate == nil {
		startDate = req.DueDate
	}

	if startDate != nil && req.DueDate != nil && startDate.After(*req.DueDate) {
		return nil, errors.New("开始日期不能晚于截止日期")
	}

	todo := &model.Todo{
		FamilyID:            familyID,
		CreatorID:           creatorID,
		AssigneeID:          req.AssigneeID,
		Title:               req.Title,
		Description:         req.Description,
		CategoryID:          categoryID,
		Priority:            req.Priority,
		DueDate:             req.DueDate,
		StartDate:           startDate,
		Completed:           false,
		PointsPerCompletion: points,
		IsCourseTask:        req.IsCourseTask,
		LinkedCourseID:      req.LinkedCourseID,
		DefaultNote:         req.DefaultNote,
		TodoType:            req.TodoType,
	}

	if err := s.repo.CreateTodo(todo, req.TagIDs); err != nil {
		return nil, err
	}

	var items []model.TodoItem
	for i, it := range req.Items {
		items = append(items, model.TodoItem{Title: it.Title, Metadata: it.Metadata, SortOrder: i})
	}

	if len(items) > 0 {
		for i := range items {
			items[i].TodoID = todo.ID
		}
		_ = s.itemRepo.CreateBatch(items)
	}

	return s.repo.FindTodoByID(familyID, todo.ID)
}

func (s *TodoService) ListTodos(familyID, currentUserID uint, f TodoFilter) ([]model.Todo, error) {
	todos, err := s.repo.ListTodos(familyID, currentUserID, f)
	if err != nil {
		return nil, err
	}

	for i := range todos {
		if items, err := s.itemRepo.ListByTodoID(todos[i].ID); err == nil {
			todos[i].Items = items
		}
	}
	return todos, nil
}

func (s *TodoService) GetTodo(familyID, currentUserID, id uint) (*model.Todo, error) {
	todo, err := s.repo.FindTodoByID(familyID, id)
	if err != nil {
		return nil, errors.New("待办不存在")
	}
	if todo.CreatorID != currentUserID && todo.AssigneeID != currentUserID {
		return nil, errors.New("无权访问该待办")
	}
	if todo.TemplateID > 0 {
		if tpl, err := s.repo.FindTemplateByID(familyID, todo.TemplateID); err == nil {
			todo.Template = tpl
		}
	}
	// 加载子任务
	if items, err := s.itemRepo.ListByTodoID(id); err == nil {
		todo.Items = items
	}
	return todo, nil
}

func (s *TodoService) UpdateTodo(familyID, currentUserID, id uint, req dto.UpdateTodoReq) error {
	todo, err := s.repo.FindTodoByID(familyID, id)
	if err != nil {
		return errors.New("待办不存在")
	}
	if todo.CreatorID != currentUserID && todo.AssigneeID != currentUserID {
		return errors.New("无权编辑该待办")
	}

	// 承担人校验
	if req.AssigneeID != nil {
		assignee, err := s.userRepo.FindByID(*req.AssigneeID)
		if err != nil || assignee.FamilyID != familyID {
			return errors.New("承担人无效")
		}
	}

	// 反射转 map
	fields := util.StructToUpdateMap(req)

	// 删除只属于 TodoTemplate 的字段（todos 表没有这些列）
	delete(fields, "repeat_type")
	delete(fields, "repeat_interval")
	delete(fields, "repeat_days_of_week")
	delete(fields, "repeat_days_of_month")

	// 特殊逻辑 1：CategoryID = 0 归并到默认分类
	if req.CategoryID != nil && *req.CategoryID == 0 {
		defCat, err := s.repo.EnsureDefaultCategory(familyID)
		if err != nil {
			return err
		}
		fields["category_id"] = defCat.ID
	}

	// 特殊逻辑 2：取消课程待办时清空关联字段
	if req.IsCourseTask != nil && !*req.IsCourseTask {
		fields["linked_course_id"] = 0
		fields["default_note"] = ""
	}

	// ⬇️ 新增特殊逻辑 3：如果前端明确传了将重复改为“不重复”
	if req.RepeatType != nil && (*req.RepeatType == "none" || *req.RepeatType == "") {
		fields["template_id"] = 0 // 切断与模板的关联
	}

	// 更新主表
	if err := s.repo.UpdateFields(id, fields); err != nil {
		return err
	}

	// 更新标签
	if req.TagIDs != nil {
		if err := s.repo.ReplaceTags(id, req.TagIDs); err != nil {
			return err
		}
	}

	// ==========================================
	// 处理子任务的更新（核心改造点）
	// ==========================================
	if req.Items != nil {
		if todo.TodoType == "workout" {
			// 1. 锻炼待办：只能原地更新组数、次数，不能删旧建新
			for _, it := range req.Items {
				if it.ID == 0 {
					continue // 忽略没有 ID 的新增项（防止前端误传）
				}

				existingItem, err := s.itemRepo.FindByID(it.ID)
				if err != nil || existingItem.TodoID != id {
					continue // 不属于当前待办，跳过
				}

				// 解析原来的 Metadata
				var meta map[string]interface{}
				_ = json.Unmarshal([]byte(existingItem.Metadata), &meta)

				// 解析前端传来的新 Metadata
				var newMeta map[string]interface{}
				_ = json.Unmarshal([]byte(it.Metadata), &newMeta)

				// ⚠️ 只更新 sets 和 reps，严禁篡改 level、exercise、modifier
				if sets, ok := newMeta["sets"].(float64); ok {
					meta["sets"] = int(sets)
				}
				if reps, ok := newMeta["reps"].(float64); ok {
					meta["reps"] = int(reps)
				}

				metaJSON, _ := json.Marshal(meta)
				existingItem.Metadata = string(metaJSON)

				// 同步更新 Title，保持与前端显示一致
				exName, _ := meta["exercise"].(string)
				level, _ := meta["level"].(float64)
				newSets, _ := meta["sets"].(int)
				newReps, _ := meta["reps"].(int)
				unit, _ := meta["unit"].(string)
				modifier, _ := meta["modifier"].(string)

				unitLabel := "个"
				if unit == "seconds" {
					unitLabel = "秒"
				}
				modLabel := ""
				switch modifier {
				case "left":
					modLabel = " (左)"
				case "right":
					modLabel = " (右)"
				}

				// 如果组数大于 1，就在标题里显示 "X组×Y个"，否则只显示 "Y个"
				titlePrefix := ""
				if newSets > 1 {
					titlePrefix = fmt.Sprintf("%d组×", newSets)
				}
				title := fmt.Sprintf("%s 等级%d · %s%d%s%s", exName, int(level), titlePrefix, newReps, unitLabel, modLabel)
				if isWarmup, _ := meta["isWarmup"].(bool); isWarmup {
					title = fmt.Sprintf("🔥 %s", title)
				}
				existingItem.Title = title

				_ = s.itemRepo.Update(existingItem)
			}
		} else {
			// 2. 普通待办：维持原有的“删旧建新”逻辑
			_ = s.itemRepo.DeleteByTodoID(id)

			var newItems []model.TodoItem
			for i, it := range req.Items {
				newItems = append(newItems, model.TodoItem{
					Title:     it.Title,
					Metadata:  it.Metadata,
					SortOrder: i,
				})
			}

			if len(newItems) > 0 {
				for i := range newItems {
					newItems[i].TodoID = id
				}
				_ = s.itemRepo.CreateBatch(newItems)
			}
		}
	}

	// 同步到模板
	if todo.TemplateID > 0 {
		if err := s.syncToTemplateByReflect(familyID, todo.TemplateID, req); err != nil {
			slog.Error("同步模板失败", "template", todo.TemplateID, "err", err)
		}
	}
	return nil
}

func (s *TodoService) BatchPostpone(familyID uint, req dto.BatchPostponeTodosReq) (int64, error) {
	return s.repo.BatchPostpone(familyID, req.BeforeDate, req.TargetDate, req.ChildUserID)
}

func (s *TodoService) syncToTemplateByReflect(familyID, templateID uint, req dto.UpdateTodoReq) error {
	tpl, err := s.repo.FindTemplateByID(familyID, templateID)
	if err != nil {
		return err
	}

	if req.RepeatType != nil && (*req.RepeatType == "none" || *req.RepeatType == "") {
		// 直接把模板停用（Active = false），这样以后就不会再生成新的待办了
		tpl.Active = false
		if err := s.repo.UpdateTemplate(tpl); err != nil {
			return err
		}
		return nil // 不需要再走下面的 reflect 更新
	}

	fields := util.StructToUpdateMap(req)

	// 不同步到模板
	delete(fields, "due_date")

	// 特殊逻辑：取消课程待办
	if req.IsCourseTask != nil && !*req.IsCourseTask {
		fields["linked_course_id"] = 0
		fields["default_note"] = ""
	}

	// 标签 JSON
	if req.TagIDs != nil {
		if len(req.TagIDs) > 0 {
			b, _ := json.Marshal(req.TagIDs)
			fields["tag_ids_json"] = string(b)
		} else {
			fields["tag_ids_json"] = ""
		}
	}

	return s.repo.UpdateTemplateFields(tpl.ID, fields)
}

func (s *TodoService) DeleteTodo(familyID, currentUserID, id uint) error {
	todo, err := s.repo.FindTodoByID(familyID, id)
	if err != nil {
		return errors.New("待办不存在")
	}
	if todo.CreatorID != currentUserID && todo.AssigneeID != currentUserID {
		return errors.New("无权删除该待办")
	}
	if todo.TemplateID > 0 && !todo.Completed {
		remaining, err := s.repo.HasPendingInstance(familyID, todo.TemplateID, todo.ID)
		if err == nil && !remaining {
			_ = s.repo.DeleteTemplate(familyID, todo.TemplateID)
		}
	}
	return s.repo.DeleteTodo(familyID, id)
}

func (s *TodoService) CompleteTodo(familyID, userID, todoID uint, req dto.CompleteTodoReq) error {
	todo, err := s.repo.FindTodoByID(familyID, todoID)
	if err != nil {
		return errors.New("待办不存在")
	}
	if todo.Completed {
		return errors.New("待办已完成")
	}

	// 1. workout 子任务处理
	if todo.TodoType == "workout" {
		if err := s.completeAllTodoItems(nil, todoID); err != nil {
			return err
		}
	}

	// 2. 上浮
	if todo.TodoType == "workout" && len(req.UpdatePlanItemIDs) > 0 {
		if err := s.applyPlanUpdate(familyID, todoID, req.UpdatePlanItemIDs); err != nil {
			return err
		}
	}

	// 3. 生成运动记录（这里传 nil，跳过事务）
	if todo.TodoType == "workout" {
		if err := s.generateWorkoutRecordTx(s.repo.GetDB(), familyID, todo, "todo", todoID); err != nil {
			return err
		}
	}

	// 4. 标记完成
	wasCompleted := todo.Completed
	if err := s.repo.CompleteTodo(familyID, todoID, true); err != nil {
		return err
	}

	// 5. 奖励
	if !wasCompleted {
		if !todo.PointsAwarded {
			_ = s.pointService.AwardPoints(familyID, todo)
			_ = s.fragmentService.AwardFragmentsForCompletion(familyID, todo)
			_ = s.repo.MarkPointsAwarded(todoID)
		}
		if s.petExpAwarder != nil {
			_ = s.petExpAwarder.AwardExpForCompletion(familyID, todo.AssigneeID, 10)
		}
		if todo.IsCourseTask && todo.LinkedCourseID > 0 {
			_ = s.pendingService.Create(familyID, userID, todo)
		}
	}

	// 6. 模板生成下一个
	if todo.TemplateID > 0 && !todo.Abandoned {
		_ = s.generateNextFromTemplate(familyID, todo)
	}

	return nil
}

// completeAllTodoItems 批量标记所有未完成子任务
func (s *TodoService) completeAllTodoItems(_ *gorm.DB, todoID uint) error {
	items, _ := s.itemRepo.ListByTodoID(todoID)
	for i := range items {
		if !items[i].Completed {
			items[i].Completed = true
			now := time.Now()
			items[i].CompletedAt = &now
		}
	}
	return s.itemRepo.BatchUpdate(items)
}

// applyPlanUpdate 处理差异上浮
func (s *TodoService) applyPlanUpdate(familyID, todoID uint, planItemIDs []uint) error {
	items, _ := s.itemRepo.ListByTodoID(todoID)

	// 统计实际执行： [动作名] -> {SidesData}
	type ExData struct {
		LeftSets, LeftReps     int
		RightSets, RightReps   int
		NormalSets, NormalReps int
	}
	actualMap := make(map[string]*ExData)

	for _, it := range items {
		var meta map[string]interface{}
		_ = json.Unmarshal([]byte(it.Metadata), &meta)
		if isWarmup, _ := meta["isWarmup"].(bool); isWarmup {
			continue
		}
		ex, _ := meta["exercise"].(string)
		mod, _ := meta["modifier"].(string)
		setsF, _ := meta["sets"].(float64)
		repsF, _ := meta["reps"].(float64)

		if _, ok := actualMap[ex]; !ok {
			actualMap[ex] = &ExData{}
		}
		d := actualMap[ex]

		switch mod {
		case "left":
			d.LeftSets += int(setsF)
			d.LeftReps = int(repsF)
		case "right":
			d.RightSets += int(setsF)
			d.RightReps = int(repsF)
		default:
			d.NormalSets += int(setsF)
			d.NormalReps = int(repsF)
		}
	}

	var updateItems []*model.WorkoutPlanItem
	for _, pid := range planItemIDs {
		planItem, err := s.planRepo.FindItemByID(familyID, pid)
		if err != nil {
			continue
		}
		if actual, ok := actualMap[planItem.ExerciseName]; ok {
			// 判断基线是否是单侧
			if workout.IsUnilateral(planItem.ExerciseName, planItem.Level) {
				// 单侧取两边较大值
				planItem.Sets = max(actual.LeftSets, actual.RightSets)
				planItem.Reps = max(actual.LeftReps, actual.RightReps)
			} else {
				planItem.Sets = actual.NormalSets
				planItem.Reps = actual.NormalReps
			}
			updateItems = append(updateItems, planItem)
		}
	}
	return s.planRepo.BatchUpdateItems(updateItems)
}

// 辅助函数
func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// UncompleteTodo 取消完成：删除运动记录、撤销积分/碎片、子任务回退
func (s *TodoService) UncompleteTodo(familyID, userID, todoID uint) error {
	todo, err := s.repo.FindTodoByID(familyID, todoID)
	if err != nil {
		return errors.New("待办不存在")
	}
	if !todo.Completed {
		return errors.New("待办未完成")
	}
	if todo.CreatorID != userID && todo.AssigneeID != userID {
		return errors.New("无权操作该待办")
	}

	// 1. workout：删除关联运动记录
	if todo.TodoType == "workout" && todo.WorkoutSessionID > 0 {
		if db := s.repo.GetDB(); db != nil {
			// 先删 sets，再删 session
			_ = db.Where("session_id = ?", todo.WorkoutSessionID).Delete(&model.WorkoutSet{}).Error
			_ = db.Delete(&model.WorkoutSession{}, todo.WorkoutSessionID).Error
		}
		_ = s.repo.UpdateFields(todoID, map[string]interface{}{"workout_session_id": 0})
	}

	// 2. 撤销积分
	_ = s.pointService.RevokePoints(familyID, todo)
	_ = s.repo.ResetPointsAwarded(todoID)

	// 3. 撤销碎片
	_ = s.fragmentService.RevokeFragments(familyID, todo)

	if s.petExpAwarder != nil {
		_ = s.petExpAwarder.RevokeExpForUncompletion(familyID, todo.AssigneeID, 10)
	}

	// 4. 如果是课程待办，删掉待确认记录
	if todo.IsCourseTask {
		_ = s.pendingService.DeleteByTodo(todoID)
	}

	// 5. 子任务全部回退为未完成
	if todo.TodoType == "workout" {
		items, _ := s.itemRepo.ListByTodoID(todoID)
		for i := range items {
			items[i].Completed = false
			items[i].CompletedAt = nil
		}
		_ = s.itemRepo.BatchUpdate(items)
	} else {
		_ = s.itemRepo.ToggleAllByTodoID(todoID, false)
	}

	// 6. 主待办标记为未完成
	return s.repo.CompleteTodo(familyID, todoID, false)
}

func (s *TodoService) AbandonTodo(familyID, currentUserID, id uint, abandoned bool) error {
	todo, err := s.repo.FindTodoByID(familyID, id)
	if err != nil {
		return errors.New("待办不存在")
	}
	if todo.CreatorID != currentUserID && todo.AssigneeID != currentUserID {
		return errors.New("无权操作该待办")
	}

	// 状态没有变化则直接返回
	if todo.Abandoned == abandoned {
		return nil
	}

	// 更新状态
	if err := s.repo.AbandonTodo(familyID, id, abandoned); err != nil {
		return err
	}

	// ★ 修复：如果是“标记未上课/放弃”，且属于重复任务，需要推进任务链
	if abandoned && todo.TemplateID > 0 {
		// 触发下一个任务的生成
		_ = s.generateNextFromTemplate(familyID, todo)
	}

	return nil
}

// ToggleTodoItem 通用勾选子任务（同时兼容普通待办和锻炼待办）
func (s *TodoService) ToggleItem(familyID, userID, todoID, itemID uint) (*dto.ToggleItemResp, error) {
	// 1. 校验主待办归属
	todo, err := s.repo.FindTodoByID(familyID, todoID)
	if err != nil {
		return nil, errors.New("待办不存在")
	}

	// 2. 校验子任务归属
	item, err := s.itemRepo.FindByID(itemID)
	if err != nil || item.TodoID != todoID {
		return nil, errors.New("子任务不存在")
	}

	// 3. 切换状态
	newStatus := !item.Completed
	if err := s.itemRepo.ToggleComplete(itemID, newStatus); err != nil {
		return nil, err
	}

	// 4. 检查是否全完成
	allDone, _ := s.itemRepo.CheckAllCompleted(todoID)
	if !allDone {
		return &dto.ToggleItemResp{Completed: false}, nil
	}

	// 5. 如果全完成了，判断是否需要差异弹窗
	//    普通待办：直接调用 CompleteTodo 完成
	//    锻炼待办：返回 needConfirm，等前端弹窗后调 complete
	if todo.TodoType == "workout" {
		items, _ := s.itemRepo.ListByTodoID(todoID)
		diffs, _ := s.calcWorkoutDiff(todo, items)
		return &dto.ToggleItemResp{
			Completed:   false, // 待办还没真正完成
			NeedConfirm: len(diffs) > 0,
			Diff:        diffs,
		}, nil
	}

	// 普通待办：无差异校验，直接完成
	if err := s.CompleteTodo(familyID, userID, todoID, dto.CompleteTodoReq{}); err != nil {
		return nil, err
	}
	return &dto.ToggleItemResp{Completed: true}, nil
}
