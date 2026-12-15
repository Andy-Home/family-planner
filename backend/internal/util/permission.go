package util

const (
	PermCourseRead     = "course:read"
	PermCourseWrite    = "course:write"
	PermCourseDelete   = "course:delete"
	PermCourseConfirm  = "course:confirm"
	PermChildRead      = "child:read"
	PermChildWrite     = "child:write"
	PermWorkoutReadOwn = "workout:read_own"
	PermWorkoutReadAll = "workout:read_all"
	PermWorkoutWrite   = "workout:write"
	PermAdminUsers     = "admin:users"
	PermAdminImport    = "admin:import"
	PermAdminExport    = "admin:export"
	PermTodoReadOwn    = "todo:read_own"
	PermTodoWrite      = "todo:write"
	PermTodoDelete     = "todo:delete"
	PermTodoCategory   = "todo:category"
	PermTodoUpload     = "todo:upload"
	PermRewardRead     = "reward:read"
	PermRewardRedeem   = "reward:redeem"
	PermRewardManage   = "reward:manage"
	PermRewardConfirm  = "reward:confirm"
	PermVocabRead      = "vocab:read"
	PermVocabWrite     = "vocab:write"
	PermPetManage      = "pet:manage"
)

const (
	RoleAdmin  = "admin"
	RoleMember = "member"
	RoleViewer = "viewer"
	RoleChild  = "child"
)

var RoleDefaultPermissions = map[string][]string{
	RoleAdmin: {
		PermCourseRead, PermCourseWrite, PermCourseDelete, PermCourseConfirm,
		PermChildRead, PermChildWrite,
		PermWorkoutReadOwn, PermWorkoutReadAll, PermWorkoutWrite,
		PermTodoReadOwn, PermTodoWrite, PermTodoDelete, PermTodoCategory, PermTodoUpload,
		PermAdminUsers, PermAdminImport, PermAdminExport,
		PermRewardRead, PermRewardRedeem, PermRewardManage, PermRewardConfirm,
		PermVocabRead, PermVocabWrite,
		PermPetManage,
	},
	RoleMember: {
		PermCourseRead, PermCourseWrite,
		PermChildRead, PermChildWrite,
		PermWorkoutReadOwn, PermWorkoutWrite,
		PermTodoReadOwn, PermTodoWrite, PermTodoDelete, PermTodoCategory, PermTodoUpload,
		PermAdminExport,
		PermRewardRead, PermRewardRedeem,
		PermVocabRead, PermVocabWrite,
	},
	RoleViewer: {
		PermCourseRead, PermChildRead, PermWorkoutReadOwn,
		PermTodoReadOwn, PermTodoCategory,
		PermRewardRead,
	},
	RoleChild: {
		PermCourseRead,
		PermWorkoutReadOwn, PermWorkoutWrite,
		PermTodoReadOwn, PermTodoWrite, PermTodoDelete, PermTodoCategory, PermTodoUpload,
		PermRewardRead, PermRewardRedeem,
		PermVocabRead, PermVocabWrite,
	},
}

func ResolvePermissions(role string, override []string) map[string]bool {
	result := make(map[string]bool)
	for _, p := range RoleDefaultPermissions[role] {
		result[p] = true
	}
	for _, p := range override {
		if p == "" {
			continue
		}
		if p[0] == '-' {
			delete(result, p[1:])
		} else {
			result[p] = true
		}
	}
	return result
}

func HasPermission(role string, override []string, perm string) bool {
	return ResolvePermissions(role, override)[perm]
}
