package tests

import (
	"testing"
	"time"

	"pet-community/config"
	"pet-community/service"

	"github.com/golang-jwt/jwt/v5"
)

func TestUserTokenTTLFollowsConfig(t *testing.T) {
	if config.Cfg == nil {
		config.Cfg = &config.Config{}
	}
	old := config.Cfg.JWT
	config.Cfg.JWT.Secret = "ttl-test-secret-key-16"
	t.Cleanup(func() { config.Cfg.JWT = old })

	t.Run("access and refresh ttl from config", func(t *testing.T) {
		config.Cfg.JWT.UserAccessTTLHours = 3
		config.Cfg.JWT.UserRefreshTTLHours = 5
		config.Cfg.JWT.UserRefreshRememberTTLHours = 36

		access, refresh, err := service.GenerateUserToken(1, 0, "dev", false)
		if err != nil {
			t.Fatalf("generate: %v", err)
		}
		aExp, _ := parseExpClaims(t, access)
		rExp, _ := parseExpClaims(t, refresh)
		assertTTL(t, "access", aExp, 3*time.Hour)
		assertTTL(t, "refresh(no remember)", rExp, 5*time.Hour)

		_, rememberRefresh, err := service.GenerateUserToken(1, 0, "dev", true)
		if err != nil {
			t.Fatalf("generate remember: %v", err)
		}
		mExp, _ := parseExpClaims(t, rememberRefresh)
		assertTTL(t, "refresh(remember)", mExp, 36*time.Hour)
	})
}

func parseExpClaims(t *testing.T, token string) (int64, jwt.MapClaims) {
	t.Helper()
	parsed, err := jwt.Parse(token, func(token *jwt.Token) (interface{}, error) {
		return []byte(config.Cfg.JWT.Secret), nil
	})
	if err != nil {
		t.Fatalf("parse token: %v", err)
	}
	claims, ok := parsed.Claims.(jwt.MapClaims)
	if !ok {
		t.Fatalf("unexpected claims type")
	}
	exp, ok := claims["exp"].(float64)
	if !ok {
		t.Fatalf("missing exp claim")
	}
	return int64(exp), claims
}

func assertTTL(t *testing.T, name string, exp int64, want time.Duration) {
	t.Helper()
	got := time.Until(time.Unix(exp, 0))
	if diff := got - want; diff > time.Minute || diff < -time.Minute {
		t.Errorf("%s TTL = %v, want ~%v", name, got, want)
	}
}
