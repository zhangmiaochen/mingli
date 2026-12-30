package api_test

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"strings"
	"testing"
)

// postLoginRaw posts a JSON login without a cookie jar so the test can inspect
// throttle headers (the shared test client helpers only return status and body).
func postLoginRaw(t *testing.T, url, email, password string) (int, http.Header, []byte) {
	t.Helper()
	payload, err := json.Marshal(map[string]string{"email": email, "password": password})
	if err != nil {
		t.Fatalf("marshal login: %v", err)
	}
	request, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(payload))
	if err != nil {
		t.Fatalf("create login request: %v", err)
	}
	request.Header.Set("Content-Type", "application/json")
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatalf("login request: %v", err)
	}
	defer func() { _ = response.Body.Close() }()
	body, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatalf("read login response: %v", err)
	}
	return response.StatusCode, response.Header, body
}

func TestUserLoginThrottledPerAccountIPAndResetBySuccess(t *testing.T) {
	env := newTestEnv(t)
	admin, csrf := env.adminLogin()
	env.createUser(admin, csrf, "throttle-user@example.test", "ThrottlePassw0rd-2026!", "限流用户", []string{"user"})
	env.createUser(admin, csrf, "throttle-other@example.test", "ThrottleOtherPassw0rd-2026!", "同 IP 用户", []string{"user"})
	env.createUser(admin, csrf, "throttle-reset@example.test", "ThrottleResetPassw0rd-2026!", "重置用户", []string{"user"})
	base := env.server.URL + "/api/v1/auth/login"

	const email = "throttle-user@example.test"
	for attempt := 1; attempt <= 10; attempt++ {
		status, _, body := postLoginRaw(t, base, email, "WrongPassw0rd-2026!")
		if status != http.StatusUnauthorized {
			t.Fatalf("failed attempt %d: status=%d body=%s", attempt, status, body)
		}
	}
	status, headers, body := postLoginRaw(t, base, email, "ThrottlePassw0rd-2026!")
	expectError(t, status, body, http.StatusTooManyRequests, "too_many_attempts")
	retryAfter, err := strconv.Atoi(headers.Get("Retry-After"))
	if err != nil || retryAfter < 1 || retryAfter > 900 {
		t.Fatalf("Retry-After=%q err=%v", headers.Get("Retry-After"), err)
	}
	if !strings.Contains(string(body), `"retryAfterSeconds"`) {
		t.Fatalf("throttle response should expose retryAfterSeconds: %s", body)
	}

	// A different account on the same IP is unaffected while the IP bucket is
	// below its 50-failure limit.
	status, _, body = postLoginRaw(t, base, "throttle-other@example.test", "ThrottleOtherPassw0rd-2026!")
	if status != http.StatusOK {
		t.Fatalf("other account on same IP: status=%d body=%s", status, body)
	}

	// Success resets the account+IP bucket: 9 failures + success, twice, must
	// never reach the 10-failure threshold.
	for round := 1; round <= 2; round++ {
		for attempt := 1; attempt <= 9; attempt++ {
			status, _, body := postLoginRaw(t, base, "throttle-reset@example.test", "WrongResetPassw0rd-2026!")
			if status != http.StatusUnauthorized {
				t.Fatalf("reset round %d attempt %d: status=%d body=%s", round, attempt, status, body)
			}
		}
		status, _, body := postLoginRaw(t, base, "throttle-reset@example.test", "ThrottleResetPassw0rd-2026!")
		if status != http.StatusOK {
			t.Fatalf("reset round %d success: status=%d body=%s", round, status, body)
		}
	}
}

func TestAdminLoginThrottledPerAccount(t *testing.T) {
	env := newTestEnv(t)
	admin, csrf := env.adminLogin()
	env.createReviewer(admin, csrf, "throttle-reviewer@example.test", "ThrottleReviewerPassw0rd-2026!")
	base := env.server.URL + "/api/v1/admin/auth/login"

	for attempt := 1; attempt <= 10; attempt++ {
		status, _, body := postLoginRaw(t, base, "throttle-reviewer@example.test", "WrongReviewerPassw0rd-2026!")
		if status != http.StatusUnauthorized {
			t.Fatalf("admin failed attempt %d: status=%d body=%s", attempt, status, body)
		}
	}
	status, headers, body := postLoginRaw(t, base, "throttle-reviewer@example.test", "ThrottleReviewerPassw0rd-2026!")
	expectError(t, status, body, http.StatusTooManyRequests, "too_many_attempts")
	if headers.Get("Retry-After") == "" {
		t.Fatalf("throttled admin login must set Retry-After")
	}
}

func TestAdminLoginRoleRefusalCountsTowardThrottle(t *testing.T) {
	env := newTestEnv(t)
	admin, csrf := env.adminLogin()
	env.createUser(admin, csrf, "throttle-member@example.test", "ThrottleMemberPassw0rd-2026!", "普通成员", []string{"user"})
	base := env.server.URL + "/api/v1/admin/auth/login"

	// A valid user without an admin role is refused; those refusals also count so
	// the admin endpoint cannot be used to probe credentials without limit.
	for attempt := 1; attempt <= 10; attempt++ {
		status, _, body := postLoginRaw(t, base, "throttle-member@example.test", "ThrottleMemberPassw0rd-2026!")
		if status != http.StatusForbidden {
			t.Fatalf("role refusal %d: status=%d body=%s", attempt, status, body)
		}
	}
	status, headers, body := postLoginRaw(t, base, "throttle-member@example.test", "ThrottleMemberPassw0rd-2026!")
	expectError(t, status, body, http.StatusTooManyRequests, "too_many_attempts")
	if headers.Get("Retry-After") == "" {
		t.Fatalf("throttled role refusal must set Retry-After")
	}
}
