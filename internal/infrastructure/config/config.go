package config

import (
	"encoding/base64"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// Config contains process-level settings. Secrets are read from the environment
// and are never logged by the application.
type Config struct {
	Environment string
	HTTPAddr    string

	DBDriver string
	DBDSN    string

	CookieSecure bool
	SessionTTL   time.Duration
	BcryptCost   int
	MaxBodyBytes int64

	// Login throttling: failed attempts allowed per (kind, email, IP) and per
	// IP within LoginFailureWindow. Counters are per API process (R1 single API).
	LoginMaxFailures   int
	LoginMaxIPFailures int
	LoginFailureWindow time.Duration

	BootstrapAdminEmail    string
	BootstrapAdminPassword string
	BootstrapAdminName     string
	DataEncryptionKey      string

	WorkerID         string
	WorkerPoll       time.Duration
	TaskLeaseTimeout time.Duration
}

func Load() (Config, error) {
	cfg := Config{
		Environment:            env("APP_ENV", "development"),
		HTTPAddr:               env("HTTP_ADDR", ":8080"),
		DBDriver:               strings.ToLower(env("DB_DRIVER", "sqlite")),
		DBDSN:                  env("DATABASE_DSN", ".work/mingli.db"),
		BootstrapAdminEmail:    env("BOOTSTRAP_ADMIN_EMAIL", ""),
		BootstrapAdminPassword: env("BOOTSTRAP_ADMIN_PASSWORD", ""),
		BootstrapAdminName:     env("BOOTSTRAP_ADMIN_NAME", "系统管理员"),
		DataEncryptionKey:      env("DATA_ENCRYPTION_KEY", ""),
		WorkerID:               env("WORKER_ID", defaultWorkerID()),
	}
	var err error
	if cfg.CookieSecure, err = envBool("COOKIE_SECURE", false); err != nil {
		return Config{}, err
	}
	if cfg.SessionTTL, err = envDuration("SESSION_TTL", 12*time.Hour); err != nil {
		return Config{}, err
	}
	if cfg.BcryptCost, err = envInt("BCRYPT_COST", 12); err != nil {
		return Config{}, err
	}
	if cfg.MaxBodyBytes, err = envInt64("MAX_BODY_BYTES", 1<<20); err != nil {
		return Config{}, err
	}
	if cfg.LoginMaxFailures, err = envInt("LOGIN_MAX_FAILURES", 10); err != nil {
		return Config{}, err
	}
	if cfg.LoginMaxIPFailures, err = envInt("LOGIN_MAX_IP_FAILURES", 50); err != nil {
		return Config{}, err
	}
	if cfg.LoginFailureWindow, err = envDuration("LOGIN_FAILURE_WINDOW", 15*time.Minute); err != nil {
		return Config{}, err
	}
	if cfg.WorkerPoll, err = envDuration("WORKER_POLL_INTERVAL", time.Second); err != nil {
		return Config{}, err
	}
	if cfg.TaskLeaseTimeout, err = envDuration("TASK_LEASE_TIMEOUT", 60*time.Second); err != nil {
		return Config{}, err
	}
	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func (c Config) Validate() error {
	switch c.DBDriver {
	case "sqlite", "postgres":
	default:
		return fmt.Errorf("DB_DRIVER must be sqlite or postgres")
	}
	if strings.TrimSpace(c.DBDSN) == "" {
		return fmt.Errorf("DATABASE_DSN is required")
	}
	if strings.TrimSpace(c.HTTPAddr) == "" {
		return fmt.Errorf("HTTP_ADDR is required")
	}
	if c.SessionTTL < 5*time.Minute || c.SessionTTL > 30*24*time.Hour {
		return fmt.Errorf("SESSION_TTL must be between 5 minutes and 30 days")
	}
	if c.BcryptCost < 4 || c.BcryptCost > 15 {
		return fmt.Errorf("BCRYPT_COST must be between 4 and 15")
	}
	if c.MaxBodyBytes < 1024 || c.MaxBodyBytes > 16<<20 {
		return fmt.Errorf("MAX_BODY_BYTES must be between 1 KiB and 16 MiB")
	}
	if c.LoginMaxFailures < 1 || c.LoginMaxFailures > 1000 {
		return fmt.Errorf("LOGIN_MAX_FAILURES must be between 1 and 1000")
	}
	if c.LoginMaxIPFailures < c.LoginMaxFailures || c.LoginMaxIPFailures > 10000 {
		return fmt.Errorf("LOGIN_MAX_IP_FAILURES must be at least LOGIN_MAX_FAILURES and at most 10000")
	}
	if c.LoginFailureWindow < time.Minute || c.LoginFailureWindow > 24*time.Hour {
		return fmt.Errorf("LOGIN_FAILURE_WINDOW must be between 1m and 24h")
	}
	if c.WorkerPoll < 20*time.Millisecond || c.WorkerPoll > time.Minute {
		return fmt.Errorf("WORKER_POLL_INTERVAL must be between 20ms and 1m")
	}
	if c.TaskLeaseTimeout < c.WorkerPoll || c.TaskLeaseTimeout > 24*time.Hour {
		return fmt.Errorf("TASK_LEASE_TIMEOUT must be at least WORKER_POLL_INTERVAL and at most 24h")
	}
	if c.Environment == "production" && !c.CookieSecure {
		return fmt.Errorf("COOKIE_SECURE must be true when APP_ENV=production")
	}
	if c.DataEncryptionKey == "" {
		if c.Environment == "production" {
			return fmt.Errorf("DATA_ENCRYPTION_KEY is required when APP_ENV=production")
		}
	} else {
		key, err := base64.StdEncoding.DecodeString(c.DataEncryptionKey)
		if err != nil || len(key) != 32 {
			return fmt.Errorf("DATA_ENCRYPTION_KEY must be base64 encoding of exactly 32 bytes")
		}
	}
	hasEmail := strings.TrimSpace(c.BootstrapAdminEmail) != ""
	hasPassword := c.BootstrapAdminPassword != ""
	if hasEmail != hasPassword {
		return fmt.Errorf("BOOTSTRAP_ADMIN_EMAIL and BOOTSTRAP_ADMIN_PASSWORD must be set together")
	}
	return nil
}

func env(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return strings.TrimSpace(value)
	}
	return fallback
}

func envBool(key string, fallback bool) (bool, error) {
	raw, ok := os.LookupEnv(key)
	if !ok || strings.TrimSpace(raw) == "" {
		return fallback, nil
	}
	value, err := strconv.ParseBool(strings.TrimSpace(raw))
	if err != nil {
		return false, fmt.Errorf("%s must be a boolean", key)
	}
	return value, nil
}

func envInt(key string, fallback int) (int, error) {
	raw, ok := os.LookupEnv(key)
	if !ok || strings.TrimSpace(raw) == "" {
		return fallback, nil
	}
	value, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil {
		return 0, fmt.Errorf("%s must be an integer", key)
	}
	return value, nil
}

func envInt64(key string, fallback int64) (int64, error) {
	raw, ok := os.LookupEnv(key)
	if !ok || strings.TrimSpace(raw) == "" {
		return fallback, nil
	}
	value, err := strconv.ParseInt(strings.TrimSpace(raw), 10, 64)
	if err != nil {
		return 0, fmt.Errorf("%s must be an integer", key)
	}
	return value, nil
}

func envDuration(key string, fallback time.Duration) (time.Duration, error) {
	raw, ok := os.LookupEnv(key)
	if !ok || strings.TrimSpace(raw) == "" {
		return fallback, nil
	}
	value, err := time.ParseDuration(strings.TrimSpace(raw))
	if err != nil {
		return 0, fmt.Errorf("%s must be a duration such as 12h or 500ms", key)
	}
	return value, nil
}

func defaultWorkerID() string {
	host, err := os.Hostname()
	if err != nil || host == "" {
		host = "worker"
	}
	return host + "-" + strconv.Itoa(os.Getpid())
}
