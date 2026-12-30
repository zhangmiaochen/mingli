package main

import (
	"regexp"
	"strings"
	"testing"
	"time"

	"mingli.local/platform/pkg/core/calendar"
	"mingli.local/platform/pkg/core/samplecalc"
)

func TestOfflineVerificationGoldenSuite(t *testing.T) {
	store := newEncryptedTestStore(t)
	ctx := testContext(t)
	run, err := store.RunOfflineVerification(ctx)
	if err != nil {
		t.Fatalf("RunOfflineVerification() error = %v", err)
	}
	cases := goldenCases()
	if run.Total != len(cases) || len(run.Items) != len(cases) {
		t.Fatalf("run total/items = %d/%d, want %d", run.Total, len(run.Items), len(cases))
	}
	if run.Total != 12 {
		t.Errorf("golden case count = %d, want 12 (11 calendar + 1 sample)", run.Total)
	}
	if !run.Passed || run.FailedCount != 0 || run.PassedCount != run.Total {
		t.Fatalf("offline verification did not fully pass: passed=%t passedCount=%d failed=%d", run.Passed, run.PassedCount, run.FailedCount)
	}
	if !regexp.MustCompile(uuidV4Pattern).MatchString(run.ID) {
		t.Errorf("run id %q is not a UUID v4", run.ID)
	}
	if _, err := time.Parse(time.RFC3339Nano, run.RunAt); err != nil {
		t.Errorf("runAt %q is not RFC3339: %v", run.RunAt, err)
	}
	if run.AppVersion != AppVersion || run.SchemaVersion != SchemaVersion ||
		run.AlgorithmVersion != calendar.AlgorithmVersion || run.RuleVersion != calendar.RuleVersion ||
		run.SampleAlgorithmVersion != samplecalc.AlgorithmVersion || run.SampleRuleVersion != samplecalc.RuleVersion {
		t.Errorf("run version stamps = %+v", run)
	}

	calendarCount, sampleCount := 0, 0
	byID := map[string]VerificationItem{}
	for _, item := range run.Items {
		if item.ID == "" || item.Name == "" || item.Expected == "" || item.Actual == "" {
			t.Errorf("incomplete verification item: %+v", item)
		}
		if !item.Passed {
			t.Errorf("golden case %s (%s) failed: expected %q, actual %q", item.ID, item.Name, item.Expected, item.Actual)
		}
		switch item.Category {
		case VerificationCategoryCalendar:
			calendarCount++
		case VerificationCategorySample:
			sampleCount++
		default:
			t.Errorf("unexpected category %q for %s", item.Category, item.ID)
		}
		byID[item.ID] = item
	}
	if calendarCount != 11 || sampleCount != 1 {
		t.Errorf("category counts = calendar %d / sample %d, want 11 / 1", calendarCount, sampleCount)
	}

	// Lock the observed golden values from root pkg/core/calendar, not values
	// invented by the desktop app.
	c01, ok := byID["calendar-c01-solar-lunar-instant"]
	if !ok || !strings.Contains(c01.Actual, "2024-02-10T00:30:00Z") || !strings.Contains(c01.Actual, "2024 年1 月 1 日") {
		t.Errorf("C-01 actual = %q", c01.Actual)
	}
	c03, ok := byID["calendar-c03-lichun-instant"]
	if !ok || !strings.Contains(c03.Actual, "2024-02-04T08:27:07Z") {
		t.Errorf("C-03 立春 actual = %q, want the observed 2024-02-04T08:27:07Z", c03.Actual)
	}
	c05, ok := byID["calendar-c05-unknown-time"]
	if !ok || !strings.Contains(c05.Actual, "未生成 instant") || !strings.Contains(c05.Actual, "时柱=\"\"") {
		t.Errorf("C-05 unknown-time actual = %q", c05.Actual)
	}
	for _, id := range []string{"calendar-c03-lichun-local-date", "calendar-c04-dst-gap", "calendar-c04-dst-overlap", "calendar-c06-historical-date", "sample-formula-vectors"} {
		if _, ok := byID[id]; !ok {
			t.Errorf("golden case %q missing from run", id)
		}
	}

	// The run is persisted and can be listed back.
	runs, err := store.ListVerificationRuns(ctx, 0)
	if err != nil {
		t.Fatalf("ListVerificationRuns() error = %v", err)
	}
	if len(runs) != 1 || runs[0].ID != run.ID || runs[0].PassedCount != run.PassedCount || len(runs[0].Items) != len(run.Items) {
		t.Errorf("persisted runs = %+v", runs)
	}
}

func TestOfflineVerificationRunsArePersistedNewestFirst(t *testing.T) {
	store := newEncryptedTestStore(t)
	ctx := testContext(t)
	base := time.Date(2026, 12, 30, 7, 0, 0, 0, time.UTC)
	clock := base
	store.now = func() time.Time { return clock }

	first, err := store.RunOfflineVerification(ctx)
	if err != nil {
		t.Fatalf("first RunOfflineVerification() error = %v", err)
	}
	clock = base.Add(time.Minute)
	second, err := store.RunOfflineVerification(ctx)
	if err != nil {
		t.Fatalf("second RunOfflineVerification() error = %v", err)
	}
	clock = base.Add(2 * time.Minute)
	third, err := store.RunOfflineVerification(ctx)
	if err != nil {
		t.Fatalf("third RunOfflineVerification() error = %v", err)
	}
	if first.ID == second.ID || second.ID == third.ID || first.ID == third.ID {
		t.Error("verification run ids are not unique")
	}

	all, err := store.ListVerificationRuns(ctx, 0)
	if err != nil {
		t.Fatalf("ListVerificationRuns() error = %v", err)
	}
	if len(all) != 3 || all[0].ID != third.ID || all[1].ID != second.ID || all[2].ID != first.ID {
		t.Errorf("run order = %+v, want newest first", all)
	}
	limited, err := store.ListVerificationRuns(ctx, 2)
	if err != nil {
		t.Fatalf("ListVerificationRuns(2) error = %v", err)
	}
	if len(limited) != 2 || limited[0].ID != third.ID || limited[1].ID != second.ID {
		t.Errorf("limited runs = %+v", limited)
	}
	emptyStore := newEncryptedTestStore(t)
	none, err := emptyStore.ListVerificationRuns(ctx, 0)
	if err != nil {
		t.Fatalf("ListVerificationRuns(empty) error = %v", err)
	}
	if none == nil || len(none) != 0 {
		t.Errorf("empty runs = %#v, want empty non-nil slice", none)
	}
}

func TestOfflineVerificationRunCountFeedsStatus(t *testing.T) {
	service, _ := newR1TestService(t)
	if _, err := service.RunOfflineVerification(); err != nil {
		t.Fatalf("RunOfflineVerification() error = %v", err)
	}
	if _, err := service.RunOfflineVerification(); err != nil {
		t.Fatalf("second RunOfflineVerification() error = %v", err)
	}
	status, err := service.Status()
	if err != nil {
		t.Fatalf("Status() error = %v", err)
	}
	if status.VerificationRunCount != 2 {
		t.Errorf("VerificationRunCount = %d, want 2", status.VerificationRunCount)
	}
}
