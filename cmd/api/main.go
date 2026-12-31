package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"mingli.local/platform/internal/admin"
	"mingli.local/platform/internal/api"
	"mingli.local/platform/internal/infrastructure/buildinfo"
	"mingli.local/platform/internal/infrastructure/config"
	"mingli.local/platform/internal/infrastructure/cryptox"
	"mingli.local/platform/internal/infrastructure/database"
	"mingli.local/platform/internal/infrastructure/logging"
	"mingli.local/platform/internal/modules/almanac"
	"mingli.local/platform/internal/modules/bazi"
	"mingli.local/platform/internal/modules/datacenter"
	"mingli.local/platform/internal/modules/identity"
	"mingli.local/platform/internal/modules/naming"
	"mingli.local/platform/internal/modules/profiles"
	"mingli.local/platform/internal/modules/samplecalc"
	"mingli.local/platform/internal/rules"
	core "mingli.local/platform/pkg/core/samplecalc"
)

func main() {
	if err := run(); err != nil {
		slog.Error("api terminated", "error", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}
	logger := logging.New(cfg.Environment)
	slog.SetDefault(logger)
	rootCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	db, err := database.Open(rootCtx, cfg.DBDriver, cfg.DBDSN)
	if err != nil {
		return err
	}
	defer func() { _ = db.Close() }()
	if err := database.Migrate(rootCtx, db, cfg.DBDriver); err != nil {
		return fmt.Errorf("migrate database: %w", err)
	}
	if err := identity.SeedRBAC(rootCtx, db); err != nil {
		return fmt.Errorf("seed rbac: %w", err)
	}
	identityService, err := identity.NewService(db, cfg.BcryptCost, cfg.SessionTTL)
	if err != nil {
		return err
	}
	if cfg.BootstrapAdminEmail != "" {
		created, err := identityService.EnsureAdmin(rootCtx, cfg.BootstrapAdminEmail, cfg.BootstrapAdminPassword, cfg.BootstrapAdminName)
		if err != nil {
			return fmt.Errorf("bootstrap admin: %w", err)
		}
		if created {
			logger.Info("bootstrap administrator created", "email", strings.ToLower(cfg.BootstrapAdminEmail))
		} else {
			logger.Info("bootstrap administrator email already exists; existing account left unchanged", "email", strings.ToLower(cfg.BootstrapAdminEmail))
		}
	}
	var box *cryptox.Box
	if cfg.DataEncryptionKey != "" {
		box, err = cryptox.NewFromBase64(cfg.DataEncryptionKey)
		if err != nil {
			return fmt.Errorf("configure profile encryption: %w", err)
		}
	} else {
		logger.Warn("DATA_ENCRYPTION_KEY is not configured; profile endpoints will return 503")
	}
	profileService := profiles.NewService(db, box, cfg.DBDriver)
	sampleService := samplecalc.New(db)
	dataService := datacenter.NewService(db, cfg.DBDriver)
	ruleService, err := rules.NewService(rootCtx, db)
	if err != nil {
		return fmt.Errorf("initialize rule center: %w", err)
	}
	namingService, err := naming.NewService()
	if err != nil {
		return fmt.Errorf("initialize naming module: %w", err)
	}
	almanacService, err := almanac.NewService()
	if err != nil {
		return fmt.Errorf("initialize almanac module: %w", err)
	}
	baziService := bazi.NewService()
	if err := ruleService.EnsureBaselineRules(rootCtx); err != nil {
		return fmt.Errorf("seed baseline rules: %w", err)
	}
	adminService := admin.NewService(db, admin.RuntimeInfo{
		AppVersion: buildinfo.Version, Commit: buildinfo.Commit,
		AlgorithmVersion: core.AlgorithmVersion, RuleVersion: core.RuleVersion,
		Database: cfg.DBDriver, Environment: cfg.Environment,
	})
	router := api.NewHandler(api.Dependencies{
		Config: cfg, DB: db, Identity: identityService, Sample: sampleService, Profiles: profileService,
		Data: dataService, Rules: ruleService, Naming: namingService, Almanac: almanacService, Bazi: baziService, Admin: adminService, Logger: logger,
	})
	server := &http.Server{
		Addr: cfg.HTTPAddr, Handler: router,
		ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 20 * time.Second, WriteTimeout: 60 * time.Second, IdleTimeout: 90 * time.Second,
	}
	serverErr := make(chan error, 1)
	go func() {
		logger.Info("api listening", "addr", cfg.HTTPAddr, "environment", cfg.Environment, "database", cfg.DBDriver, "version", buildinfo.Version)
		serverErr <- server.ListenAndServe()
	}()
	select {
	case <-rootCtx.Done():
	case err := <-serverErr:
		if !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("http server: %w", err)
		}
	}
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("graceful shutdown: %w", err)
	}
	logger.Info("api stopped")
	return nil
}
