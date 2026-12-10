package middleware

import (
	"errors"
	"pet-community/config"
	"pet-community/model"
	"pet-community/service"
	"pet-community/types"
	"pet-community/utils"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func UserAuthMiddleware() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		authHeader := ctx.GetHeader("Authorization")
		if authHeader == "" {
			utils.RespondError(ctx, types.CodeUnauthorized, "未授权")
			ctx.Abort()
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if !(len(parts) == 2 && parts[0] == "Bearer") {
			utils.RespondError(ctx, types.CodeUnauthorized, "授权格式错误")
			ctx.Abort()
			return
		}

		userID, err := service.ParseUserToken(parts[1])
		if err != nil {
			utils.RespondError(ctx, types.CodeUnauthorized, "Token无效或已过期")
			ctx.Abort()
			return
		}

		route := ctx.FullPath()
		if route == "" {
			route = ctx.Request.URL.Path
		}
		if !AllowUserRate(userID, route) {
			utils.RespondError(ctx, types.CodeTooManyRequests, "请求过于频繁，请稍后再试")
			ctx.Abort()
			return
		}

		ctx.Set("user_id", userID)
		ctx.Next()
	}
}

// OptionalUserAuthMiddleware 公开接口可选登录：有有效 Token 则注入 user_id，否则按游客继续
func OptionalUserAuthMiddleware() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		authHeader := ctx.GetHeader("Authorization")
		if authHeader == "" {
			ctx.Next()
			return
		}
		parts := strings.SplitN(authHeader, " ", 2)
		if !(len(parts) == 2 && parts[0] == "Bearer") {
			ctx.Next()
			return
		}
		userID, err := service.ParseUserToken(parts[1])
		if err == nil {
			ctx.Set("user_id", userID)
		}
		ctx.Next()
	}
}

func AuthMiddleware() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		authHeader := ctx.GetHeader("Authorization")
		if authHeader == "" {
			utils.RespondError(ctx, types.CodeUnauthorized, "未授权")
			ctx.Abort()
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if !(len(parts) == 2 && parts[0] == "Bearer") {
			utils.RespondError(ctx, types.CodeUnauthorized, "授权格式错误")
			ctx.Abort()
			return
		}

		claims, err := utils.ParseToken(parts[1])
		if err != nil {
			utils.RespondError(ctx, types.CodeUnauthorized, "Token无效或已过期")
			ctx.Abort()
			return
		}

		// 前后台共用 JWT secret：前台 token 也能通过验签，必须在此挡住，
		// 否则未挂 RequireRole 的后台查询接口会被普通用户读到。
		if claims.Type != "" && claims.Type != "admin" {
			utils.RespondError(ctx, types.CodeUnauthorized, "未授权")
			ctx.Abort()
			return
		}
		if claims.AdminID == 0 || !IsKnownAdminRole(claims.Role) {
			utils.RespondError(ctx, types.CodeUnauthorized, "未授权")
			ctx.Abort()
			return
		}

		ctx.Set("admin_id", claims.AdminID)
		// 以库内状态与角色为准：禁用、改角色、删除账号后旧 token 立即失效，
		// 不需要新增表字段或依赖 Redis 版本号。
		if config.DB != nil {
			var admin model.AdminUser
			if err := config.DB.Select("username", "role", "status").First(&admin, claims.AdminID).Error; err != nil {
				// 账号已删除是预期的失效场景，不当作系统错误刷日志
				if !errors.Is(err, gorm.ErrRecordNotFound) {
					utils.LogError(err, "AuthMiddleware.loadAdmin")
				}
				utils.RespondError(ctx, types.CodeUnauthorized, "未授权")
				ctx.Abort()
				return
			}
			if admin.Status != 1 || !IsKnownAdminRole(admin.Role) {
				utils.RespondError(ctx, types.CodeUnauthorized, "未授权")
				ctx.Abort()
				return
			}
			ctx.Set("username", admin.Username)
			ctx.Set("role", NormalizeRole(admin.Role))
		} else {
			ctx.Set("username", claims.Username)
			ctx.Set("role", claims.Role)
		}
		ctx.Next()
	}
}
