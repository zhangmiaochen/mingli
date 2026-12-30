package database_test

import (
	"context"
	"os"
	"sync"
	"testing"
	"time"

	"mingli.local/platform/internal/infrastructure/database"
	"mingli.local/platform/internal/modules/audit"
	"mingli.local/platform/internal/modules/identity"
	"mingli.local/platform/internal/modules/tasks"
)

// TestPostgresFoundation runs only against a disposable PostgreSQL test
// database. CI supplies POSTGRES_TEST_DSN and this test resets its public schema.
func TestPostgresFoundation(t *testing.T) {
	dsn := os.Getenv("POSTGRES_TEST_DSN")
	if dsn == "" {
		t.Skip("POSTGRES_TEST_DSN is not set")
	}
	ctx := context.Background()
	db, err := database.Open(ctx, "postgres", dsn)
	if err != nil {
		t.Fatalf("open postgres: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if _, err := db.ExecContext(ctx, `DROP SCHEMA public CASCADE`); err != nil {
		t.Fatalf("drop test schema: %v", err)
	}
	if _, err := db.ExecContext(ctx, `CREATE SCHEMA public`); err != nil {
		t.Fatalf("create test schema: %v", err)
	}
	if err := database.Migrate(ctx, db, "postgres"); err != nil {
		t.Fatalf("postgres migrations: %v", err)
	}
	if err := identity.SeedRBAC(ctx, db); err != nil {
		t.Fatalf("seed rbac: %v", err)
	}
	auth, err := identity.NewService(db, 4, time.Hour)
	if err != nil {
		t.Fatalf("identity service: %v", err)
	}
	created, err := auth.EnsureAdmin(ctx, "root@example.test", "StrongPassw0rd-2026!", "测试管理员")
	if err != nil || !created {
		t.Fatalf("bootstrap admin: created=%v err=%v", created, err)
	}
	session, err := auth.Login(ctx, "root@example.test", "StrongPassw0rd-2026!", "admin", identity.LoginMeta{Kind: "admin", RequestID: "integration"})
	if err != nil {
		t.Fatalf("admin login: %v", err)
	}
	principal, err := auth.Authenticate(ctx, session.Token, "admin")
	if err != nil || !principal.HasPermission(identity.PermAuditRead) {
		t.Fatalf("authenticate admin: principal=%+v err=%v", principal.User.Email, err)
	}
	now := time.Now().UTC()
	if _, _, err := tasks.Enqueue(ctx, db, tasks.EnqueueInput{
		Type: "system.echo", Payload: map[string]any{"message": "postgres"}, MaxAttempts: 3, Timeout: 30 * time.Second,
	}); err != nil {
		t.Fatalf("enqueue postgres task: %v", err)
	}
	var (
		wg     sync.WaitGroup
		mu     sync.Mutex
		claims []string
	)
	wg.Add(1)
	go func() {
		defer wg.Done()
		task, err := tasks.Claim(ctx, db, "postgres", "worker-pg", now)
		if err != nil {
			t.Errorf("claim postgres task: %v", err)
			return
		}
		if task == nil {
			return
		}
		mu.Lock()
		claims = append(claims, task.ID)
		mu.Unlock()
		if err := tasks.Complete(ctx, db, *task, "worker-pg", map[string]any{"verified": true}); err != nil {
			t.Errorf("complete postgres task: %v", err)
		}
	}()
	wg.Wait()
	if len(claims) != 1 {
		t.Fatalf("expected one claimed task, got %v", claims)
	}
	if extra, err := tasks.Claim(ctx, db, "postgres", "worker-pg", now); err != nil || extra != nil {
		t.Fatalf("queue should be empty: task=%v err=%v", extra, err)
	}
	items, total, err := tasks.List(ctx, db, 10, 0)
	if err != nil || total != 1 || items[0].Status != "succeeded" {
		t.Fatalf("list postgres tasks: total=%d items=%+v err=%v", total, items, err)
	}
	entries, total, err := audit.List(ctx, db, 10, 0)
	if err != nil || total < 2 || len(entries) == 0 {
		t.Fatalf("list postgres audit: total=%d err=%v", total, err)
	}
}
