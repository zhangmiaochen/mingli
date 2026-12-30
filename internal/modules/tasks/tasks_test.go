package tasks

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/jmoiron/sqlx"

	"mingli.local/platform/internal/infrastructure/database"
)

func testDB(t *testing.T) *sqlx.DB {
	t.Helper()
	db, err := database.Open(context.Background(), "sqlite", filepath.Join(t.TempDir(), "tasks.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	if err := database.Migrate(context.Background(), db, "sqlite"); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func TestLeaseRecoveryAndRetry(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	enqueued, created, err := Enqueue(ctx, db, EnqueueInput{
		Type: "system.echo", Payload: map[string]any{"message": "retry"}, MaxAttempts: 3, Timeout: 30 * time.Second,
	})
	if err != nil || !created || enqueued.Status != "queued" {
		t.Fatalf("enqueue: task=%+v created=%v err=%v", enqueued, created, err)
	}
	// Enqueue stamps available_at with its own current time. Anchoring the test
	// clock to that value avoids a claim slightly before available_at under load.
	now := enqueued.AvailableAt.UTC()
	claimed, err := Claim(ctx, db, "sqlite", "worker-a", now)
	if err != nil || claimed == nil || claimed.Attempts != 1 {
		t.Fatalf("first claim: task=%+v err=%v", claimed, err)
	}
	if err := Fail(ctx, db, *claimed, "worker-a", errors.New("temporary failure"), now); err != nil {
		t.Fatalf("fail first attempt: %v", err)
	}
	// Retry backoff for attempt 1 is one second; claim after the backoff.
	claimedAgain, err := Claim(ctx, db, "sqlite", "worker-a", now.Add(2*time.Second))
	if err != nil || claimedAgain == nil || claimedAgain.Attempts != 2 || claimedAgain.ID != enqueued.ID {
		t.Fatalf("second claim: task=%+v err=%v", claimedAgain, err)
	}
	recovered, err := RecoverExpired(ctx, db, now.Add(3*time.Minute), 30*time.Second)
	if err != nil || recovered != 1 {
		t.Fatalf("recover expired: count=%d err=%v", recovered, err)
	}
	reclaimed, err := Claim(ctx, db, "sqlite", "worker-b", now.Add(3*time.Minute))
	if err != nil || reclaimed == nil || reclaimed.LockedBy != "worker-b" {
		t.Fatalf("reclaim after lease recovery: task=%+v err=%v", reclaimed, err)
	}
	if err := Fail(ctx, db, *reclaimed, "worker-b", errors.New("final failure"), now.Add(3*time.Minute)); err != nil {
		t.Fatalf("fail max attempts: %v", err)
	}
	items, total, err := List(ctx, db, 10, 0)
	if err != nil || total != 1 {
		t.Fatalf("list tasks: total=%d err=%v", total, err)
	}
	if items[0].Status != "failed" || items[0].Attempts != 3 || items[0].LastError != "final failure" {
		t.Fatalf("task should be failed after exhausted and recovery: %+v", items[0])
	}
}
