package middleware

import (
	"pet-community/types"
	"pet-community/utils"

	"github.com/gin-gonic/gin"
)

const (
	RoleSuperAdmin   = "super_admin"
	RoleContentAdmin = "content_admin"
	RoleDataAdmin    = "data_admin"
	RoleService      = "service"
)

// NormalizeRole 遗留 role=admin 视同 super_admin
func NormalizeRole(role string) string {
	if role == "admin" {
		return RoleSuperAdmin
	}
	return role
}

func RequireRole(allowedRoles ...string) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		role, exists := ctx.Get("role")
		if !exists {
			utils.RespondError(ctx, types.CodeUnauthorized, "未授权")
			ctx.Abort()
			return
		}

		userRole, ok := role.(string)
		if !ok {
			utils.RespondError(ctx, types.CodeUnauthorized, "角色信息无效")
			ctx.Abort()
			return
		}
		userRole = NormalizeRole(userRole)

		for _, allowedRole := range allowedRoles {
			if userRole == allowedRole {
				ctx.Next()
				return
			}
		}

		utils.RespondError(ctx, types.CodeForbidden, "权限不足")
		ctx.Abort()
	}
}

func GetAllRoles() []string {
	return []string{RoleSuperAdmin, RoleContentAdmin, RoleDataAdmin, RoleService}
}

// IsKnownAdminRole 判断角色是否属于后台白名单（含遗留的 admin）。
// AuthMiddleware 借此拒绝前台用户 token：用户 token 只带 user_id，不带 role。
func IsKnownAdminRole(role string) bool {
	normalized := NormalizeRole(role)
	for _, r := range GetAllRoles() {
		if normalized == r {
			return true
		}
	}
	return false
}
