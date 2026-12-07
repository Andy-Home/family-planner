//go:build integration

package repository_test

import (
	"testing"

	"family-planner/backend/internal/integration/testutil"
	"family-planner/backend/internal/model"
	"family-planner/backend/internal/modules/todo/repository"
	"family-planner/backend/internal/shared/contract"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestTodoRepo_ListTodos_StatusFilter 验证 ListTodos 的 Status 过滤：
//   - "pending" 只返回 completed=false AND abandoned=false
//   - "completed" 只返回 completed=true
//
// 业务规则：列表页的"待办/已完成"Tab 依赖这个过滤。
func TestTodoRepo_ListTodos_StatusFilter(t *testing.T) {
	repo := repository.NewTodoRepo(testDB)
	familyID := uint(1)

	// 准备：先建 family/user/category（外键要求），再建 3 条不同状态的待办
	creatorID, assigneeID, categoryID := testutil.SeedTodoPrerequisites(t, testDB, familyID)

	require.NoError(t, testDB.Create(&model.Todo{
		FamilyID: familyID, CreatorID: creatorID, AssigneeID: assigneeID,
		CategoryID: categoryID,
		Title:      "待办-1", Completed: false, Abandoned: false,
	}).Error)
	require.NoError(t, testDB.Create(&model.Todo{
		FamilyID: familyID, CreatorID: creatorID, AssigneeID: assigneeID,
		CategoryID: categoryID,
		Title:      "已完成-1", Completed: true, Abandoned: false,
	}).Error)
	require.NoError(t, testDB.Create(&model.Todo{
		FamilyID: familyID, CreatorID: creatorID, AssigneeID: assigneeID,
		CategoryID: categoryID,
		Title:      "已放弃-1", Completed: false, Abandoned: true,
	}).Error)

	// 执行：查 pending
	pending, err := repo.ListTodos(familyID, assigneeID, contract.TodoFilter{Status: "pending"})
	require.NoError(t, err)
	assert.Len(t, pending, 1, "pending 应只返回未完成未放弃的那条")
	assert.Equal(t, "待办-1", pending[0].Title)

	// 执行：查 completed
	completed, err := repo.ListTodos(familyID, assigneeID, contract.TodoFilter{Status: "completed"})
	require.NoError(t, err)
	assert.Len(t, completed, 1, "completed 应只返回已完成的那条")
	assert.Equal(t, "已完成-1", completed[0].Title)
}

// TestTodoRepo_CreateTodo_WithTags 验证创建待办时的标签关联：
//   - Association("Tags").Replace 是否正确写入中间表
//   - Preload("Tags") 是否能正确读回
//
// 业务规则：标签是待办分类的关键维度，关联丢失会导致筛选失效。
func TestTodoRepo_CreateTodo_WithTags(t *testing.T) {
	repo := repository.NewTodoRepo(testDB)
	familyID := uint(100)

	// 准备：前置数据 + 两个标签
	creatorID, assigneeID, categoryID := testutil.SeedTodoPrerequisites(t, testDB, familyID)

	tag1 := &model.TodoTag{FamilyID: familyID, Name: "紧急", Color: "#f00"}
	tag2 := &model.TodoTag{FamilyID: familyID, Name: "重要", Color: "#0f0"}
	require.NoError(t, testDB.Create(tag1).Error)
	require.NoError(t, testDB.Create(tag2).Error)

	// 执行：创建带标签的待办
	todo := &model.Todo{
		FamilyID: familyID, CreatorID: creatorID, AssigneeID: assigneeID,
		CategoryID: categoryID,
		Title:      "带标签的待办",
	}
	require.NoError(t, repo.CreateTodo(todo, []uint{tag1.ID, tag2.ID}))

	// 断言：通过 Preload 读回标签
	found, err := repo.FindTodoByID(familyID, todo.ID)
	require.NoError(t, err)
	require.Len(t, found.Tags, 2, "应关联 2 个标签")
	assert.ElementsMatch(t, []string{"紧急", "重要"},
		[]string{found.Tags[0].Name, found.Tags[1].Name})
}

// TestTodoRepo_DeleteTemplate 验证删除模板时的级联处理：
//   - 未完成且未放弃的实例 → 软删除
//   - 已完成的实例 → 保留，template_id 解绑为 0
//   - 已放弃但未完成的实例 → 保留，template_id 解绑为 0
//   - 模板本身 → 删除
//
// 业务规则：
//  1. 已完成的实例是"任务历史"，不能因为删模板就消失
//  2. 已放弃的实例是"用户主动放弃"的痕迹，同样属于历史，需要保留
//  3. 只有"还没开始做"的实例才随模板一起清理
func TestTodoRepo_DeleteTemplate(t *testing.T) {
	repo := repository.NewTodoRepo(testDB)
	familyID := uint(500)
	creatorID, assigneeID, categoryID := testutil.SeedTodoPrerequisites(t, testDB, familyID)

	tpl := &model.TodoTemplate{
		FamilyID: familyID, CreatorID: creatorID, AssigneeID: assigneeID,
		Title: "测试模板", RepeatType: "daily",
	}
	require.NoError(t, testDB.Create(tpl).Error)

	completedTodo := &model.Todo{
		FamilyID: familyID, CreatorID: creatorID, AssigneeID: assigneeID,
		CategoryID: categoryID, TemplateID: tpl.ID,
		Title: "已完成实例", Completed: true,
	}
	require.NoError(t, testDB.Create(completedTodo).Error)

	pendingTodo := &model.Todo{
		FamilyID: familyID, CreatorID: creatorID, AssigneeID: assigneeID,
		CategoryID: categoryID, TemplateID: tpl.ID,
		Title: "未完成实例", Completed: false,
	}
	require.NoError(t, testDB.Create(pendingTodo).Error)

	abandonedTodo := &model.Todo{
		FamilyID: familyID, CreatorID: creatorID, AssigneeID: assigneeID,
		CategoryID: categoryID, TemplateID: tpl.ID,
		Title: "已放弃实例", Completed: false, Abandoned: true,
	}
	require.NoError(t, testDB.Create(abandonedTodo).Error)

	// 执行
	require.NoError(t, repo.DeleteTemplate(familyID, tpl.ID))

	// 断言 1：模板本身已被删除
	var tplCount int64
	testDB.Model(&model.TodoTemplate{}).Where("id = ?", tpl.ID).Count(&tplCount)
	assert.Equal(t, int64(0), tplCount, "模板本身应被删除")

	// 断言 2：未完成且未放弃的实例被软删除（默认查询查不到）
	var pendingNormalCount int64
	testDB.Model(&model.Todo{}).Where("id = ?", pendingTodo.ID).Count(&pendingNormalCount)
	assert.Equal(t, int64(0), pendingNormalCount, "未完成且未放弃的实例应被软删除")

	// 断言 3：确认是软删而非物理删（Unscoped 还能查到）
	var pendingUnscopedCount int64
	testDB.Unscoped().Model(&model.Todo{}).Where("id = ?", pendingTodo.ID).Count(&pendingUnscopedCount)
	assert.Equal(t, int64(1), pendingUnscopedCount, "应是软删除，记录仍在")

	// 断言 4：已完成实例保留，template_id 解绑为 0
	var completedFound model.Todo
	require.NoError(t, testDB.First(&completedFound, completedTodo.ID).Error)
	assert.Equal(t, uint(0), completedFound.TemplateID, "已完成实例的 template_id 应解绑为 0")
	assert.True(t, completedFound.Completed, "已完成状态不应被破坏")

	// 断言 5：已放弃实例保留，template_id 解绑为 0（本次修复的核心）
	var abandonedFound model.Todo
	require.NoError(t, testDB.First(&abandonedFound, abandonedTodo.ID).Error,
		"已放弃实例必须保留，不能被软删除")
	assert.Equal(t, uint(0), abandonedFound.TemplateID, "已放弃实例的 template_id 应解绑为 0")
	assert.True(t, abandonedFound.Abandoned, "已放弃状态不应被破坏")
	assert.False(t, abandonedFound.Completed, "不应误改 completed 状态")
}

// TestTodoRepo_UpdateFields 验证"部分更新"的语义：
//   - 空 map 是 no-op，不报错、不改字段
//   - 非空 map 精确更新指定字段，其他字段保持不变
//
// 业务规则：这是 UpdateTodo API 的底层实现，前端只传改动字段时依赖它精确更新。
func TestTodoRepo_UpdateFields(t *testing.T) {
	repo := repository.NewTodoRepo(testDB)
	familyID := uint(600)
	creatorID, assigneeID, categoryID := testutil.SeedTodoPrerequisites(t, testDB, familyID)

	todo := &model.Todo{
		FamilyID: familyID, CreatorID: creatorID, AssigneeID: assigneeID,
		CategoryID: categoryID, Title: "原始标题", Priority: 0,
	}
	require.NoError(t, testDB.Create(todo).Error)

	t.Run("空 map 不报错且不改字段", func(t *testing.T) {
		err := repo.UpdateFields(todo.ID, map[string]interface{}{})
		require.NoError(t, err)

		var got model.Todo
		require.NoError(t, testDB.First(&got, todo.ID).Error)
		assert.Equal(t, "原始标题", got.Title, "空 map 不应改动任何字段")
	})

	t.Run("非空 map 只更新指定字段", func(t *testing.T) {
		err := repo.UpdateFields(todo.ID, map[string]interface{}{
			"title":    "新标题",
			"priority": 3,
		})
		require.NoError(t, err)

		var got model.Todo
		require.NoError(t, testDB.First(&got, todo.ID).Error)
		assert.Equal(t, "新标题", got.Title, "map 中指定的字段应被更新")
		assert.Equal(t, 3, got.Priority)
		assert.Equal(t, uint(categoryID), got.CategoryID, "未在 map 中的字段不受影响")
	})
}

// TestTodoRepo_HasPendingInstance 验证"是否还有未完成实例"的判断：
//   - 排除指定 ID 后仍有一个 completed=false && abandoned=false 的实例 → true
//   - 唯一未完成实例被排除 → false
//   - completed=true 不算 pending
//   - abandoned=true 不算 pending
//
// 业务规则：决定"完成当前实例后，是否还需要生成下一个实例"。
// 判断错了要么重复生成（多出任务）、要么永远不生成（断链）。
func TestTodoRepo_HasPendingInstance(t *testing.T) {
	repo := repository.NewTodoRepo(testDB)
	familyID := uint(700)
	creatorID, assigneeID, categoryID := testutil.SeedTodoPrerequisites(t, testDB, familyID)

	tplID := uint(7000)      // 独立模板 ID，避免与其他测试冲突
	excludeID := uint(99999) // 一个不存在的排除 ID

	// 准备：一个未完成实例
	pending := &model.Todo{
		FamilyID: familyID, CreatorID: creatorID, AssigneeID: assigneeID,
		CategoryID: categoryID, TemplateID: tplID, Title: "其他未完成", Completed: false,
	}
	require.NoError(t, testDB.Create(pending).Error)

	// 场景 1：除 exclude 外有一个未完成 → true
	has, err := repo.HasPendingInstance(familyID, tplID, excludeID)
	require.NoError(t, err)
	assert.True(t, has, "有一个未完成实例且不在排除列表，应返回 true")

	// 场景 2：唯一未完成实例被排除 → false
	has, err = repo.HasPendingInstance(familyID, tplID, pending.ID)
	require.NoError(t, err)
	assert.False(t, has, "唯一未完成实例被排除后应返回 false")

	// 场景 3：加一个已完成实例，不影响结果
	completed := &model.Todo{
		FamilyID: familyID, CreatorID: creatorID, AssigneeID: assigneeID,
		CategoryID: categoryID, TemplateID: tplID, Title: "已完成", Completed: true,
	}
	require.NoError(t, testDB.Create(completed).Error)

	has, err = repo.HasPendingInstance(familyID, tplID, pending.ID)
	require.NoError(t, err)
	assert.False(t, has, "已完成实例不算 pending，所以仍应是 false")

	// 场景 4：加一个已放弃实例（completed=false, abandoned=true），不应算 pending
	abandoned := &model.Todo{
		FamilyID: familyID, CreatorID: creatorID, AssigneeID: assigneeID,
		CategoryID: categoryID, TemplateID: tplID,
		Title: "已放弃", Completed: false, Abandoned: true,
	}
	require.NoError(t, testDB.Create(abandoned).Error)

	has, err = repo.HasPendingInstance(familyID, tplID, pending.ID)
	require.NoError(t, err)
	assert.False(t, has, "已放弃实例不算 pending，所以仍应是 false")
}

// TestTodoRepo_ListTodos_ViewFilter 验证 View 过滤的两种语义：
//   - view=own（默认）：返回"我创建的 OR 分配给我的"待办
//   - view=assignee：只返回"分配给我的"待办（我创建的、给了别人的不算）
//
// 业务规则：待办列表页有"我负责的 / 全部我可见的"两个 Tab，
// 它们的分界就是这条 SQL 的 `creator_id OR assignee_id` vs `assignee_id`。
func TestTodoRepo_ListTodos_ViewFilter(t *testing.T) {
	repo := repository.NewTodoRepo(testDB)
	familyID := uint(1200)
	creatorID, assigneeID, categoryID := testutil.SeedTodoPrerequisites(t, testDB, familyID)

	// 用户 A = creatorID，用户 B = assigneeID
	// 三条待办覆盖所有组合：
	//   1. 我建给我自己的   → creator=A, assignee=A
	//   2. 我建给别人的     → creator=A, assignee=B
	//   3. 别人建给我的     → creator=B, assignee=A
	todoSelf := &model.Todo{
		FamilyID: familyID, CreatorID: creatorID, AssigneeID: creatorID,
		CategoryID: categoryID, Title: "自建自接",
	}
	todoAssignedOut := &model.Todo{
		FamilyID: familyID, CreatorID: creatorID, AssigneeID: assigneeID,
		CategoryID: categoryID, Title: "我建给别人",
	}
	todoAssignedIn := &model.Todo{
		FamilyID: familyID, CreatorID: assigneeID, AssigneeID: creatorID,
		CategoryID: categoryID, Title: "别人建给我",
	}
	require.NoError(t, testDB.Create(todoSelf).Error)
	require.NoError(t, testDB.Create(todoAssignedOut).Error)
	require.NoError(t, testDB.Create(todoAssignedIn).Error)

	// 场景 1：view=own（默认），以 creatorID 的视角查
	// 预期：能看到所有"跟我有关的"待办（我建的 + 给我的）
	own, err := repo.ListTodos(familyID, creatorID, contract.TodoFilter{View: "own"})
	require.NoError(t, err)
	assert.Len(t, own, 3, "own 视角应看到 creator 或 assignee 是我的全部待办")
	ownTitles := []string{own[0].Title, own[1].Title, own[2].Title}
	assert.ElementsMatch(t, []string{"自建自接", "我建给别人", "别人建给我"}, ownTitles)

	// 场景 2：view=assignee，以 creatorID 的视角查
	// 预期：只看"分配给我的"（别人建给我的 + 自建自接），不看"我建给别人的"
	mine, err := repo.ListTodos(familyID, creatorID, contract.TodoFilter{View: "assignee"})
	require.NoError(t, err)
	assert.Len(t, mine, 2, "assignee 视角只看分配给我的，不看分配出去的")
	mineTitles := []string{mine[0].Title, mine[1].Title}
	assert.ElementsMatch(t, []string{"自建自接", "别人建给我"}, mineTitles)
	assert.NotContains(t, mineTitles, "我建给别人", "我建给别人不算'分配给我的'")
}

// 追加到这个测试文件的末尾
func TestTodoRepo_UpdateAttachmentSortOrders(t *testing.T) {
	repo := repository.NewTodoRepo(testDB)
	familyID := uint(1500)
	creatorID, assigneeID, categoryID := testutil.SeedTodoPrerequisites(t, testDB, familyID)

	todo := &model.Todo{
		FamilyID: familyID, CreatorID: creatorID, AssigneeID: assigneeID,
		CategoryID: categoryID, Title: "带附件的待办",
	}
	require.NoError(t, testDB.Create(todo).Error)

	// 创建 3 个附件
	att1 := &model.TodoAttachment{TodoID: todo.ID, FamilyID: familyID, FileName: "A.txt", SortOrder: 0}
	att2 := &model.TodoAttachment{TodoID: todo.ID, FamilyID: familyID, FileName: "B.txt", SortOrder: 1}
	att3 := &model.TodoAttachment{TodoID: todo.ID, FamilyID: familyID, FileName: "C.txt", SortOrder: 2}
	require.NoError(t, testDB.Create(att1).Error)
	require.NoError(t, testDB.Create(att2).Error)
	require.NoError(t, testDB.Create(att3).Error)

	// 执行排序：把 C 放到最前面
	require.NoError(t, repo.UpdateAttachmentSortOrders(todo.ID, []uint{att3.ID, att1.ID, att2.ID}))

	// 断言查询结果按 SortOrder 排序
	list, err := repo.ListAttachments(todo.ID)
	require.NoError(t, err)
	require.Len(t, list, 3)

	assert.Equal(t, "C.txt", list[0].FileName)
	assert.Equal(t, "A.txt", list[1].FileName)
	assert.Equal(t, "B.txt", list[2].FileName)
}
