package tests

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"pet-community/config"
	"pet-community/middleware"
	"pet-community/model"
	"pet-community/router"
	"pet-community/service"
	"pet-community/tests/testutil"
	"pet-community/utils"
)

func setupAdminAuthGuard(t *testing.T) {
	t.Helper()
	prevCfg, prevDB := config.Cfg, config.DB
	config.Cfg = &config.Config{}
	config.Cfg.JWT.Secret = "admin-guard-test-secret"
	config.DB = nil
	t.Cleanup(func() {
		config.Cfg = prevCfg
		config.DB = prevDB
	})
	gin.SetMode(gin.TestMode)
}

func adminGuardToken(t *testing.T, adminID uint, role string) string {
	t.Helper()
	token, err := utils.GenerateToken(adminID, "guard-test-admin", role)
	if err != nil {
		t.Fatalf("generate admin token: %v", err)
	}
	return token
}

func adminGuardRequest(e *gin.Engine, method, path, token string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	e.ServeHTTP(w, req)
	return w
}

// 前台用户 token 与后台共用 JWT secret，曾能读到未挂 RequireRole 的后台查询接口。
func TestAdminRoutesRejectFrontUserToken(t *testing.T) {
	setupAdminAuthGuard(t)
	e := gin.New()
	router.RegisterRoutes(e, router.Handlers{})

	userToken, _, err := service.GenerateUserToken(7, 0, "dev-guard", false)
	if err != nil {
		t.Fatalf("generate user token: %v", err)
	}

	paths := []string{
		"/api/v1/admin/dashboard/overview",
		"/api/v1/admin/dashboard/todo",
		"/api/v1/admin/ad-positions",
		"/api/v1/admin/ads",
		"/api/v1/admin/ads/stats",
		"/api/v1/admin/users",
	}
	for _, path := range paths {
		w := adminGuardRequest(e, http.MethodGet, path, userToken)
		if w.Code != http.StatusUnauthorized {
			t.Errorf("GET %s with user token: status %d, want 401; body %s", path, w.Code, w.Body.String())
		}
	}
}

func TestAdminAuthMiddlewareRoleWhiteList(t *testing.T) {
	setupAdminAuthGuard(t)
	e := gin.New()
	g := e.Group("/api/v1/admin", middleware.AuthMiddleware(), middleware.RequireRole(middleware.RoleSuperAdmin))
	g.GET("/users", func(ctx *gin.Context) { ctx.Status(http.StatusOK) })

	userToken, _, err := service.GenerateUserToken(7, 0, "dev-guard", false)
	if err != nil {
		t.Fatalf("generate user token: %v", err)
	}

	cases := []struct {
		name  string
		token string
		want  int
	}{
		{"super admin", adminGuardToken(t, 1, middleware.RoleSuperAdmin), http.StatusOK},
		{"legacy admin", adminGuardToken(t, 2, "admin"), http.StatusOK},
		{"content admin", adminGuardToken(t, 3, middleware.RoleContentAdmin), http.StatusForbidden},
		{"unknown role", adminGuardToken(t, 4, "hacker"), http.StatusUnauthorized},
		{"empty role", adminGuardToken(t, 5, ""), http.StatusUnauthorized},
		{"front user", userToken, http.StatusUnauthorized},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := adminGuardRequest(e, http.MethodGet, "/api/v1/admin/users", tc.token)
			if w.Code != tc.want {
				t.Errorf("status %d, want %d; body %s", w.Code, tc.want, w.Body.String())
			}
		})
	}
}

// 禁用、改角色、删除账号后，签发时携带旧角色的 token 必须立即失效或按库内角色鉴权。
func TestAdminTokenReactsToStatusAndRoleChanges(t *testing.T) {
	prevCfg := config.Cfg
	config.Cfg = &config.Config{}
	config.Cfg.JWT.Secret = "admin-guard-test-secret"
	db := testutil.SetupTestDB(t)
	testutil.SetGlobalDB(db)
	t.Cleanup(func() {
		config.Cfg = prevCfg
		testutil.SetGlobalDB(nil)
	})
	gin.SetMode(gin.TestMode)

	admin := &model.AdminUser{
		Username: "guard-live", Password: "x", Email: "guard@test.local",
		Role: middleware.RoleContentAdmin, Status: 1,
	}
	if err := db.Create(admin).Error; err != nil {
		t.Fatalf("create admin: %v", err)
	}
	token, err := utils.GenerateToken(admin.ID, admin.Username, admin.Role)
	if err != nil {
		t.Fatalf("generate token: %v", err)
	}

	e := gin.New()
	g := e.Group("/api/v1/admin", middleware.AuthMiddleware(), middleware.RequireRole(middleware.RoleSuperAdmin))
	g.GET("/users", func(ctx *gin.Context) { ctx.Status(http.StatusOK) })
	check := func(want int, label string) {
		t.Helper()
		w := adminGuardRequest(e, http.MethodGet, "/api/v1/admin/users", token)
		if w.Code != want {
			t.Errorf("%s: status %d, want %d; body %s", label, w.Code, want, w.Body.String())
		}
	}

	check(http.StatusForbidden, "content admin before role change")
	if err := db.Model(admin).Update("role", middleware.RoleSuperAdmin).Error; err != nil {
		t.Fatalf("promote admin: %v", err)
	}
	check(http.StatusOK, "same token after role change")
	if err := db.Model(admin).Update("status", 0).Error; err != nil {
		t.Fatalf("disable admin: %v", err)
	}
	check(http.StatusUnauthorized, "disabled admin")
	if err := db.Model(admin).Update("status", 1).Error; err != nil {
		t.Fatalf("enable admin: %v", err)
	}
	if err := db.Delete(admin).Error; err != nil {
		t.Fatalf("delete admin: %v", err)
	}
	check(http.StatusUnauthorized, "deleted admin")
}

// 原有按域角色白名单不受本次改动影响。
func TestAdminRoutesKeepDomainRoleGates(t *testing.T) {
	setupAdminAuthGuard(t)
	e := gin.New()
	router.RegisterRoutes(e, router.Handlers{})

	cases := []struct {
		name  string
		path  string
		token string
	}{
		{"content cannot manage admins", "/api/v1/admin/users", adminGuardToken(t, 1, middleware.RoleContentAdmin)},
		{"service cannot export logs", "/api/v1/admin/logs/export", adminGuardToken(t, 2, middleware.RoleService)},
		{"data cannot edit site settings", "/api/v1/admin/settings/site", adminGuardToken(t, 3, middleware.RoleDataAdmin)},
	}
	for _, tc := range cases {
		w := adminGuardRequest(e, http.MethodGet, tc.path, tc.token)
		if w.Code != http.StatusForbidden {
			t.Errorf("%s: status %d, want 403; body %s", tc.name, w.Code, w.Body.String())
		}
	}
}
