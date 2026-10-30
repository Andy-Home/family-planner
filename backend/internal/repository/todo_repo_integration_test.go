//go:build integration

package repository_test

import (
	"testing"

	"family-planner/backend/internal/model"
	"family-planner/backend/internal/repository"
	"family-planner/backend/internal/repository/testutil"
	"family-planner/backend/internal/service/contract"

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
