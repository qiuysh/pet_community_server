package config

import (
	"testing"
	"time"
)

func TestJWTConfigTTLDefaultsAndOverrides(t *testing.T) {
	cases := []struct {
		name                                             string
		cfg                                              JWTConfig
		wantAdmin, wantAccess, wantRefresh, wantRemember time.Duration
	}{
		{
			name:         "empty config falls back to built-in defaults",
			cfg:          JWTConfig{},
			wantAdmin:    24 * time.Hour,
			wantAccess:   24 * time.Hour,
			wantRefresh:  2 * time.Hour,
			wantRemember: 168 * time.Hour,
		},
		{
			name: "custom hours override defaults",
			cfg: JWTConfig{
				AdminTokenTTLHours:          8,
				UserAccessTTLHours:          12,
				UserRefreshTTLHours:         3,
				UserRefreshRememberTTLHours: 72,
			},
			wantAdmin:    8 * time.Hour,
			wantAccess:   12 * time.Hour,
			wantRefresh:  3 * time.Hour,
			wantRemember: 72 * time.Hour,
		},
		{
			name: "negative hours fall back to defaults",
			cfg: JWTConfig{
				AdminTokenTTLHours:          -1,
				UserAccessTTLHours:          -1,
				UserRefreshTTLHours:         -1,
				UserRefreshRememberTTLHours: -1,
			},
			wantAdmin:    24 * time.Hour,
			wantAccess:   24 * time.Hour,
			wantRefresh:  2 * time.Hour,
			wantRemember: 168 * time.Hour,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.cfg.AdminTokenTTL(); got != tc.wantAdmin {
				t.Errorf("AdminTokenTTL = %v, want %v", got, tc.wantAdmin)
			}
			if got := tc.cfg.UserAccessTTL(); got != tc.wantAccess {
				t.Errorf("UserAccessTTL = %v, want %v", got, tc.wantAccess)
			}
			if got := tc.cfg.UserRefreshTTL(false); got != tc.wantRefresh {
				t.Errorf("UserRefreshTTL(false) = %v, want %v", got, tc.wantRefresh)
			}
			if got := tc.cfg.UserRefreshTTL(true); got != tc.wantRemember {
				t.Errorf("UserRefreshTTL(true) = %v, want %v", got, tc.wantRemember)
			}
		})
	}
}
