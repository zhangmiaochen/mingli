package config

import (
	"strings"
	"testing"
	"time"
)

func TestLoadDefaults(t *testing.T) {
	t.Setenv("APP_ENV", "development")
	t.Setenv("DB_DRIVER", "sqlite")
	t.Setenv("COOKIE_SECURE", "false")
	t.Setenv("DATA_ENCRYPTION_KEY", "")
	t.Setenv("BOOTSTRAP_ADMIN_EMAIL", "")
	t.Setenv("BOOTSTRAP_ADMIN_PASSWORD", "")
	cfg, err := Load()
	if err != nil {
		t.Fatalf("load defaults: %v", err)
	}
	if cfg.HTTPAddr != ":8080" || cfg.DBDriver != "sqlite" || cfg.SessionTTL != 12*time.Hour {
		t.Fatalf("unexpected defaults: %+v", cfg)
	}
}

func TestProductionRequiresSecureCookies(t *testing.T) {
	t.Setenv("APP_ENV", "production")
	t.Setenv("COOKIE_SECURE", "false")
	t.Setenv("DATA_ENCRYPTION_KEY", "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=")
	_, err := Load()
	if err == nil || !strings.Contains(err.Error(), "COOKIE_SECURE") {
		t.Fatalf("expected secure cookie validation error, got %v", err)
	}
}

func TestDataEncryptionKeyValidation(t *testing.T) {
	t.Setenv("APP_ENV", "development")
	t.Setenv("DATA_ENCRYPTION_KEY", "not-a-32-byte-key")
	if _, err := Load(); err == nil || !strings.Contains(err.Error(), "DATA_ENCRYPTION_KEY") {
		t.Fatalf("expected encryption key validation error, got %v", err)
	}
}

func TestBootstrapCredentialsMustBePaired(t *testing.T) {
	t.Setenv("APP_ENV", "development")
	t.Setenv("BOOTSTRAP_ADMIN_EMAIL", "root@example.test")
	t.Setenv("BOOTSTRAP_ADMIN_PASSWORD", "")
	_, err := Load()
	if err == nil || !strings.Contains(err.Error(), "must be set together") {
		t.Fatalf("expected paired bootstrap validation error, got %v", err)
	}
}

func TestLoginThrottleDefaultsAndValidation(t *testing.T) {
	t.Setenv("APP_ENV", "development")
	cfg, err := Load()
	if err != nil {
		t.Fatalf("load defaults: %v", err)
	}
	if cfg.LoginMaxFailures != 10 || cfg.LoginMaxIPFailures != 50 || cfg.LoginFailureWindow != 15*time.Minute {
		t.Fatalf("unexpected login throttle defaults: %+v", cfg)
	}

	t.Setenv("LOGIN_MAX_FAILURES", "0")
	if _, err := Load(); err == nil || !strings.Contains(err.Error(), "LOGIN_MAX_FAILURES") {
		t.Fatalf("expected LOGIN_MAX_FAILURES validation error, got %v", err)
	}
	t.Setenv("LOGIN_MAX_FAILURES", "10")
	t.Setenv("LOGIN_MAX_IP_FAILURES", "5")
	if _, err := Load(); err == nil || !strings.Contains(err.Error(), "LOGIN_MAX_IP_FAILURES") {
		t.Fatalf("expected LOGIN_MAX_IP_FAILURES validation error, got %v", err)
	}
	t.Setenv("LOGIN_MAX_IP_FAILURES", "50")
	t.Setenv("LOGIN_FAILURE_WINDOW", "30s")
	if _, err := Load(); err == nil || !strings.Contains(err.Error(), "LOGIN_FAILURE_WINDOW") {
		t.Fatalf("expected LOGIN_FAILURE_WINDOW validation error, got %v", err)
	}
}
