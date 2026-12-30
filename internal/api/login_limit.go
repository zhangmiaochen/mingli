package api

import (
	"sync"
	"time"
)

const (
	defaultLoginMaxFailures   = 10
	defaultLoginMaxIPFailures = 50
	defaultLoginFailureWindow = 15 * time.Minute
)

// loginLimiter throttles repeated failed logins for one API process. Failed
// attempts are counted in a fixed window that starts at the first failure:
//   - per (kind, normalized email, client IP): default 10 failures / 15 min;
//   - per client IP across accounts: default 50 failures / 15 min.
//
// A successful login clears the account+IP bucket, so a legitimate user is not
// locked out by earlier typos. The IP bucket is not cleared by a success. This
// is an in-process control: under the R1 single-API deployment it limits online
// guessing/credential stuffing per node; a multi-replica deployment would need a
// shared store (recorded as a boundary).
type loginLimiter struct {
	mu         sync.Mutex
	maxAccount int
	maxIP      int
	window     time.Duration
	now        func() time.Time

	accounts  map[string]*loginFailureBucket
	ips       map[string]*loginFailureBucket
	lastSweep time.Time
}

type loginFailureBucket struct {
	failures int
	first    time.Time
}

func newLoginLimiter(maxAccount, maxIP int, window time.Duration) *loginLimiter {
	if maxAccount <= 0 {
		maxAccount = defaultLoginMaxFailures
	}
	if maxIP <= 0 {
		maxIP = defaultLoginMaxIPFailures
	}
	if maxIP < maxAccount {
		maxIP = maxAccount
	}
	if window <= 0 {
		window = defaultLoginFailureWindow
	}
	return &loginLimiter{
		maxAccount: maxAccount,
		maxIP:      maxIP,
		window:     window,
		now:        time.Now,
		accounts:   make(map[string]*loginFailureBucket),
		ips:        make(map[string]*loginFailureBucket),
	}
}

func loginAccountKey(kind, email, ip string) string {
	return kind + "\x00" + email + "\x00" + ip
}

// retryAfter reports whether a login attempt must be refused now and, if so,
// how long until the blocking bucket expires.
func (l *loginLimiter) retryAfter(kind, email, ip string) (time.Duration, bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	l.sweepLocked(now)
	if wait, blocked := l.blockedFor(l.accounts[loginAccountKey(kind, email, ip)], now, l.maxAccount); blocked {
		return wait, true
	}
	if wait, blocked := l.blockedFor(l.ips[ip], now, l.maxIP); blocked {
		return wait, true
	}
	return 0, false
}

// fail records one rejected login attempt for both buckets.
func (l *loginLimiter) fail(kind, email, ip string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	l.sweepLocked(now)
	l.bumpLocked(l.accounts, loginAccountKey(kind, email, ip), now)
	if ip != "" {
		l.bumpLocked(l.ips, ip, now)
	}
}

// succeed clears the account+IP bucket after a successful login. The IP bucket
// intentionally keeps its failures so a successful login from a shared address
// cannot reset credential-stuffing protection for other accounts.
func (l *loginLimiter) succeed(kind, email, ip string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.accounts, loginAccountKey(kind, email, ip))
}

func (l *loginLimiter) blockedFor(bucket *loginFailureBucket, now time.Time, limit int) (time.Duration, bool) {
	if bucket == nil || bucket.failures < limit {
		return 0, false
	}
	elapsed := now.Sub(bucket.first)
	if elapsed >= l.window {
		return 0, false
	}
	return l.window - elapsed, true
}

func (l *loginLimiter) bumpLocked(buckets map[string]*loginFailureBucket, key string, now time.Time) {
	bucket := buckets[key]
	if bucket == nil || now.Sub(bucket.first) >= l.window {
		buckets[key] = &loginFailureBucket{failures: 1, first: now}
		return
	}
	bucket.failures++
}

// sweepLocked drops expired buckets. It runs at most once per minute unless the
// maps grow beyond 1024 keys, keeping per-request work small.
func (l *loginLimiter) sweepLocked(now time.Time) {
	recent := !l.lastSweep.IsZero() && now.Sub(l.lastSweep) < time.Minute
	if recent && len(l.accounts) < 1024 && len(l.ips) < 1024 {
		return
	}
	l.lastSweep = now
	for key, bucket := range l.accounts {
		if now.Sub(bucket.first) >= l.window {
			delete(l.accounts, key)
		}
	}
	for key, bucket := range l.ips {
		if now.Sub(bucket.first) >= l.window {
			delete(l.ips, key)
		}
	}
}

func loginRetryAfterSeconds(wait time.Duration) int {
	if wait <= 0 {
		return 1
	}
	seconds := int((wait + time.Second - 1) / time.Second)
	if seconds < 1 {
		return 1
	}
	return seconds
}
