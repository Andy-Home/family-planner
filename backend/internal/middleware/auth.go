package middleware

import (
	"encoding/json"
	"net/http"
	"strings"

	"family-planner/backend/internal/modules/auth/repository"
	"family-planner/backend/internal/util"

	"github.com/gin-gonic/gin"
)

func JWTAuth(secret string, userRepo *repository.UserRepo) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, util.Response{Code: http.StatusUnauthorized, Message: "未登录"})
			return
		}
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "无效的认证头"})
			return
		}
		claims, err := util.ParseToken(secret, parts[1])
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Token 无效或已过期"})
			return
		}

		// 加载用户权限
		user, err := userRepo.FindByID(claims.UserID)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "用户不存在"})
			return
		}
		var override []string
		if user.Permissions != "" {
			_ = json.Unmarshal([]byte(user.Permissions), &override)
		}
		perms := util.ResolvePermissions(user.Role, override)

		c.Set("user_id", claims.UserID)
		c.Set("family_id", claims.FamilyID)
		c.Set("role", claims.Role)
		c.Set("permissions", perms)
		c.Next()
	}
}

func RequirePermission(perm string) gin.HandlerFunc {
	return func(c *gin.Context) {
		permsAny, ok := c.Get("permissions")
		if !ok {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "无权限"})
			return
		}
		perms, ok := permsAny.(map[string]bool)
		if !ok {
			return // 或抛出错误
		}
		if !perms[perm] {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "无权限"})
			return
		}
		c.Next()
	}
}
