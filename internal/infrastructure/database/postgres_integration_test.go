package database_test

import (
	"context"
	"os"
	"sync"
	"testing"
	"time"

	"mingli.local/platform/internal/infrastructure/cryptox"
	"mingli.local/platform/internal/infrastructure/database"
	"mingli.local/platform/internal/modules/audit"
	"mingli.local/platform/internal/modules/identity"
	"mingli.local/platform/internal/modules/profiles"
	"mingli.local/platform/internal/modules/tasks"
	core "mingli.local/platform/pkg/core/calendar"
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
	enqueued, _, err := tasks.Enqueue(ctx, db, tasks.EnqueueInput{
		Type: "system.echo", Payload: map[string]any{"message": "postgres"}, MaxAttempts: 3, Timeout: 30 * time.Second,
	})
	if err != nil {
		t.Fatalf("enqueue postgres task: %v", err)
	}
	// Enqueue stamps available_at with its own clock. Anchoring the claim to
	// the stored value avoids claiming a moment before the task is due when
	// enqueue and claim run on different clocks or under scheduler delay.
	now := enqueued.AvailableAt.UTC()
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
	entries, total, err := audit.List(ctx, db, audit.Filter{}, 10, 0)
	if err != nil || total < 2 || len(entries) == 0 {
		t.Fatalf("list postgres audit: total=%d err=%v", total, err)
	}
	filtered, filteredTotal, err := audit.List(ctx, db, audit.Filter{
		Action: "identity.login", ResourceType: "session", Result: "success", Actor: "ROOT@EXAMPLE.TEST",
	}, 10, 0)
	if err != nil || filteredTotal < 1 || len(filtered) != filteredTotal {
		t.Fatalf("filtered postgres audit: total=%d items=%d err=%v", filteredTotal, len(filtered), err)
	}
	for _, entry := range filtered {
		if entry.Action != "identity.login_succeeded" || entry.ResourceType != "session" ||
			entry.Result != "success" || entry.ActorEmail != "root@example.test" {
			t.Fatalf("unexpected filtered postgres audit entry: %+v", entry)
		}
	}
	// LIKE wildcards in the actor value must stay literal on PostgreSQL too.
	wildcard, wildcardTotal, err := audit.List(ctx, db, audit.Filter{Actor: "%"}, 10, 0)
	if err != nil || wildcardTotal != 0 || len(wildcard) != 0 {
		t.Fatalf("postgres audit actor wildcard was not literal: total=%d items=%d err=%v", wildcardTotal, len(wildcard), err)
	}
	sharedUser, err := auth.CreateUser(ctx, principal, identity.CreateUserInput{
		Email: "shared.pg@example.test", Password: "StrongPassw0rd-2026!", DisplayName: "共享测试用户", RoleCodes: []string{identity.RoleUser},
	})
	if err != nil {
		t.Fatalf("create shared user: %v", err)
	}
	box, err := cryptox.NewFromBase64("MDEyMzQ1Njc4OWFiY2RlZjAxMjM0NTY3ODlhYmNkZWY=")
	if err != nil {
		t.Fatalf("encryption box: %v", err)
	}
	profileService := profiles.NewService(db, box, "postgres")
	ownerActor := profiles.Actor{UserID: principal.User.ID, Email: principal.User.Email, RequestID: "integration"}
	profile, err := profileService.Create(ctx, ownerActor, "PostgreSQL 档案", "self", "unspecified", "", profiles.BirthInfoPayload{
		Calendar:          core.Input{CalendarType: core.CalendarGregorian, Year: 2024, Month: 2, Day: 10, TimeAccuracy: core.AccuracyExact, Time: "08:30", Timezone: "Asia/Shanghai"},
		TimezoneConfirmed: true,
	})
	if err != nil {
		t.Fatalf("create postgres profile: %v", err)
	}
	if profile.CurrentBirth.Calendar == nil || profile.CurrentBirth.Calendar.Instant == nil ||
		profile.CurrentBirth.CalendarRuleKey != core.RuleKey ||
		profile.CurrentBirth.CalendarRuleVersion != core.RuleVersion ||
		profile.CurrentBirth.CalendarAlgorithmVersion != core.AlgorithmVersion ||
		profile.CurrentBirth.CalendarDataVersion != core.DataVersion {
		t.Fatalf("postgres birth calendar snapshot missing: %+v", profile.CurrentBirth)
	}
	var snapshotCount int
	if err := db.GetContext(ctx, &snapshotCount, db.Rebind(`SELECT COUNT(*) FROM birth_infos
		WHERE profile_id = ? AND calendar_snapshot_encrypted LIKE 'enc:v1:%'
		AND calendar_rule_key = ? AND calendar_rule_version = ?`),
		profile.ID, core.RuleKey, core.RuleVersion); err != nil {
		t.Fatalf("count postgres birth snapshots: %v", err)
	}
	if snapshotCount != 1 {
		t.Fatalf("postgres encrypted birth snapshots = %d, want 1", snapshotCount)
	}
	if _, err := profileService.Share(ctx, ownerActor, profile.ID, sharedUser.Email, "view"); err != nil {
		t.Fatalf("share postgres profile: %v", err)
	}
	if _, err := profileService.Get(ctx, sharedUser.ID, profile.ID); err != nil {
		t.Fatalf("shared get postgres profile: %v", err)
	}
	profile, err = profileService.AddBirthInfo(ctx, ownerActor, profile.ID, profiles.BirthInfoPayload{
		Calendar: core.Input{CalendarType: core.CalendarGregorian, Year: 2024, Month: 2, Day: 10, TimeAccuracy: core.AccuracyUnknown, Timezone: "Asia/Shanghai"},
	})
	if err != nil || profile.CurrentVersion != 2 {
		t.Fatalf("add postgres birth version: profile=%+v err=%v", profile.CurrentVersion, err)
	}
	if profile.CurrentBirth.Calendar == nil || profile.CurrentBirth.Calendar.Instant != nil ||
		len(profile.CurrentBirth.Calendar.Warnings) == 0 {
		t.Fatalf("postgres unknown-time snapshot fabricated or missing result: %+v", profile.CurrentBirth)
	}
	if _, err := profileService.Update(ctx, ownerActor, profile.ID, profiles.ProfilePatch{Notes: ptr("postgres note")}); err != nil {
		t.Fatalf("update postgres profile: %v", err)
	}
	if err := profileService.Delete(ctx, ownerActor, profile.ID); err != nil {
		t.Fatalf("delete postgres profile: %v", err)
	}
	if _, err := profileService.Get(ctx, sharedUser.ID, profile.ID); err == nil {
		t.Fatal("deleted postgres profile is still visible")
	}
	// Lease recovery must also work on PostgreSQL: the first expired claim is
	// requeued, the second exhausts max attempts and records completed_at.
	recoveryTask, _, err := tasks.Enqueue(ctx, db, tasks.EnqueueInput{
		Type: "system.echo", Payload: map[string]any{"message": "recover"}, MaxAttempts: 2, Timeout: 30 * time.Second,
	})
	if err != nil {
		t.Fatalf("enqueue recovery task: %v", err)
	}
	recoveryNow := recoveryTask.AvailableAt.UTC()
	firstRecoveryClaim, err := tasks.Claim(ctx, db, "postgres", "worker-pg", recoveryNow)
	if err != nil || firstRecoveryClaim == nil {
		t.Fatalf("claim recovery task: task=%+v err=%v", firstRecoveryClaim, err)
	}
	recovered, err := tasks.RecoverExpired(ctx, db, recoveryNow.Add(3*time.Minute), 30*time.Second)
	if err != nil || recovered != 1 {
		t.Fatalf("recover expired lease: count=%d err=%v", recovered, err)
	}
	secondRecoveryClaim, err := tasks.Claim(ctx, db, "postgres", "worker-pg", recoveryNow.Add(3*time.Minute))
	if err != nil || secondRecoveryClaim == nil || secondRecoveryClaim.Attempts != 2 {
		t.Fatalf("reclaim recovered task: task=%+v err=%v", secondRecoveryClaim, err)
	}
	recovered, err = tasks.RecoverExpired(ctx, db, recoveryNow.Add(6*time.Minute), 30*time.Second)
	if err != nil || recovered != 1 {
		t.Fatalf("fail exhausted task: count=%d err=%v", recovered, err)
	}
	items, total, err = tasks.List(ctx, db, 10, 0)
	if err != nil || total != 2 {
		t.Fatalf("list tasks after recovery: total=%d err=%v", total, err)
	}
	var failedTask *tasks.Task
	for i := range items {
		if items[i].ID == recoveryTask.ID {
			failedTask = &items[i]
		}
	}
	if failedTask == nil || failedTask.Status != "failed" || failedTask.CompletedAt == nil {
		t.Fatalf("exhausted recovered task not failed with completed_at: %+v", failedTask)
	}
}

func ptr(value string) *string { return &value }
