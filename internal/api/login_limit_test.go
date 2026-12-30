package api

import (
	"testing"
	"time"
)

func TestLoginLimiterAccountBucketResetAndExpiry(t *testing.T) {
	now := time.Date(2026, 12, 30, 12, 0, 0, 0, time.UTC)
	limiter := newLoginLimiter(2, 10, 15*time.Minute)
	limiter.now = func() time.Time { return now }
	const kind, email, ip = "admin", "account@example.test", "203.0.113.10"

	limiter.fail(kind, email, ip)
	if _, blocked := limiter.retryAfter(kind, email, ip); blocked {
		t.Fatalf("one failure must not block")
	}
	// A successful login clears the account+IP bucket.
	limiter.succeed(kind, email, ip)
	limiter.fail(kind, email, ip)
	if _, blocked := limiter.retryAfter(kind, email, ip); blocked {
		t.Fatalf("success must reset the account bucket")
	}
	limiter.fail(kind, email, ip)
	wait, blocked := limiter.retryAfter(kind, email, ip)
	if !blocked || wait != 15*time.Minute {
		t.Fatalf("second failure after reset should block for the full window: wait=%v blocked=%v", wait, blocked)
	}
	// Another IP, another kind and another account stay independent.
	if _, blocked := limiter.retryAfter(kind, email, "203.0.113.11"); blocked {
		t.Fatalf("different IP must not share the account+IP bucket")
	}
	if _, blocked := limiter.retryAfter("user", email, ip); blocked {
		t.Fatalf("different login kind must not share the account+IP bucket")
	}
	if _, blocked := limiter.retryAfter(kind, "other@example.test", ip); blocked {
		t.Fatalf("different account must not share the account+IP bucket")
	}

	now = now.Add(14 * time.Minute)
	wait, blocked = limiter.retryAfter(kind, email, ip)
	if !blocked || wait != time.Minute {
		t.Fatalf("expected one minute remaining, got wait=%v blocked=%v", wait, blocked)
	}
	now = now.Add(time.Minute)
	if _, blocked := limiter.retryAfter(kind, email, ip); blocked {
		t.Fatalf("bucket must expire after its window")
	}
	// After expiry a new failure starts a fresh window.
	limiter.fail(kind, email, ip)
	if _, blocked := limiter.retryAfter(kind, email, ip); blocked {
		t.Fatalf("a single failure after expiry must not block")
	}
}

func TestLoginLimiterIPBucketAcrossAccounts(t *testing.T) {
	now := time.Date(2026, 12, 30, 12, 0, 0, 0, time.UTC)
	limiter := newLoginLimiter(2, 4, 15*time.Minute)
	limiter.now = func() time.Time { return now }
	const ip = "203.0.113.20"

	for i, email := range []string{"a@example.test", "b@example.test", "c@example.test", "d@example.test"} {
		limiter.fail("user", email, ip)
		wait, blocked := limiter.retryAfter("user", "fresh@example.test", ip)
		if i < 3 && blocked {
			t.Fatalf("IP bucket blocked after %d failures", i+1)
		}
		if i == 3 && (!blocked || wait != 15*time.Minute) {
			t.Fatalf("fourth failure should block the IP bucket: wait=%v blocked=%v", wait, blocked)
		}
	}
	if _, blocked := limiter.retryAfter("user", "fresh@example.test", "203.0.113.21"); blocked {
		t.Fatalf("another IP must remain usable")
	}
	// A successful login does not clear the IP-wide bucket.
	limiter.succeed("user", "a@example.test", ip)
	if _, blocked := limiter.retryAfter("user", "fresh@example.test", ip); !blocked {
		t.Fatalf("success must not clear the IP bucket")
	}
	now = now.Add(15 * time.Minute)
	if _, blocked := limiter.retryAfter("user", "fresh@example.test", ip); blocked {
		t.Fatalf("IP bucket must expire after the window")
	}
}

func TestLoginLimiterDefaultsAndRetryAfterSeconds(t *testing.T) {
	limiter := newLoginLimiter(0, 0, 0)
	if limiter.maxAccount != 10 || limiter.maxIP != 50 || limiter.window != 15*time.Minute {
		t.Fatalf("unexpected defaults: account=%d ip=%d window=%v", limiter.maxAccount, limiter.maxIP, limiter.window)
	}
	lowered := newLoginLimiter(20, 5, time.Minute)
	if lowered.maxIP != 20 {
		t.Fatalf("IP limit must not be lower than account limit: %d", lowered.maxIP)
	}
	cases := []struct {
		wait time.Duration
		want int
	}{
		{0, 1},
		{time.Millisecond, 1},
		{1500 * time.Millisecond, 2},
		{15 * time.Minute, 900},
	}
	for _, c := range cases {
		if got := loginRetryAfterSeconds(c.wait); got != c.want {
			t.Fatalf("loginRetryAfterSeconds(%v)=%d want=%d", c.wait, got, c.want)
		}
	}
}
