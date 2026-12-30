package rules

import (
	"sync"
	"time"
)

var (
	timestampMu sync.Mutex
	lastStamp   time.Time
)

// Now returns the current UTC time guaranteed to be strictly later than every
// timestamp previously returned by Now in this process, with a minimum step of
// one microsecond (the storage precision of PostgreSQL TIMESTAMPTZ).
//
// The Windows wall clock is only updated about every 15.6ms, so two consecutive
// time.Now calls can return identical values. The publish gate ("a passing
// validation run after submission") and the run history must be totally
// ordered, therefore rule and validation timestamps come from this clock.
// Timestamps only ever advance ahead of the wall clock by the number of rapid
// calls in the same tick.
func Now() time.Time {
	timestampMu.Lock()
	defer timestampMu.Unlock()
	now := time.Now().UTC()
	if !now.After(lastStamp) {
		now = lastStamp.Add(time.Microsecond)
	}
	lastStamp = now
	return now
}
