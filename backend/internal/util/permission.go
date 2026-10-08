package util

const (
	PermCourseRead     = "course:read"
	PermCourseWrite    = "course:write"
	PermCourseDelete   = "course:delete"
	PermChildRead      = "child:read"
	PermChildWrite     = "child:write"
	PermWorkoutReadOwn = "workout:read_own"
	PermWorkoutReadAll = "workout:read_all"
	PermWorkoutWrite   = "workout:write"
	PermAdminUsers     = "admin:users"
	PermAdminImport    = "admin:import"
	PermAdminExport    = "admin:export"
)

const (
	RoleAdmin  = "admin"
	RoleMember = "member"
	RoleViewer = "viewer"
	RoleChild  = "child"
)

var RoleDefaultPermissions = map[string][]string{
	RoleAdmin: {
		PermCourseRead, PermCourseWrite, PermCourseDelete,
		PermChildRead, PermChildWrite,
		PermWorkoutReadOwn, PermWorkoutReadAll, PermWorkoutWrite,
		PermAdminUsers, PermAdminImport, PermAdminExport,
	},
	RoleMember: {
		PermCourseRead, PermCourseWrite,
		PermChildRead, PermChildWrite,
		PermWorkoutReadOwn, PermWorkoutWrite,
		PermAdminExport,
	},
	RoleViewer: {
		PermCourseRead, PermChildRead, PermWorkoutReadOwn,
	},
	RoleChild: {
		PermCourseRead,
		PermWorkoutReadOwn, PermWorkoutWrite,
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
