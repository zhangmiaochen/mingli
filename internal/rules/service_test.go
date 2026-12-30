package rules

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/jmoiron/sqlx"

	"mingli.local/platform/internal/infrastructure/database"
	calcore "mingli.local/platform/pkg/core/calendar"
	"mingli.local/platform/pkg/core/samplecalc"
)

func testContext() context.Context { return context.Background() }

func newTestService(t *testing.T) (*Service, *sqlx.DB) {
	t.Helper()
	ctx := testContext()
	db, err := database.Open(ctx, "sqlite", filepath.Join(t.TempDir(), "rules-test.db"))
	if err != nil {
		t.Fatalf("open test db: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := database.Migrate(ctx, db, "sqlite"); err != nil {
		t.Fatalf("migrate test db: %v", err)
	}
	service, err := NewService(ctx, db)
	if err != nil {
		t.Fatalf("new rules service: %v", err)
	}
	return service, db
}

func TestEnsureAlgorithmsIsIdempotent(t *testing.T) {
	service, db := newTestService(t)
	ctx := testContext()
	// NewService already ensured once; run ensure twice more and confirm the
	// projection stays at exactly one row per code algorithm, owned by system.
	for i := 0; i < 2; i++ {
		if err := service.EnsureAlgorithms(ctx); err != nil {
			t.Fatalf("ensure #%d: %v", i+1, err)
		}
	}
	count, err := service.ListAlgorithms(ctx)
	if err != nil {
		t.Fatalf("list algorithms: %v", err)
	}
	if len(count) != 2 {
		t.Fatalf("expected 2 algorithms, got %d", len(count))
	}
	var rows int
	if err := db.GetContext(ctx, &rows, `SELECT COUNT(*) FROM algorithm_versions`); err != nil {
		t.Fatalf("count algorithms: %v", err)
	}
	if rows != 2 {
		t.Fatalf("algorithm_versions rows = %d, want 2", rows)
	}
	for _, algorithm := range count {
		if algorithm.CreatedBy != "system" || algorithm.Status != StatusPublished {
			t.Fatalf("algorithm not system/published: %+v", algorithm)
		}
		if algorithm.CreatedAt.IsZero() {
			t.Fatalf("algorithm created_at missing: %+v", algorithm)
		}
		fromCode, ok := AlgorithmByModule(algorithm.Module)
		if !ok || fromCode.Version != algorithm.Version || fromCode.Dependency != algorithm.Dependency {
			t.Fatalf("algorithm rows drifted from code: row=%+v code=%+v", algorithm, fromCode)
		}
	}
}

func TestImpactForDataRef(t *testing.T) {
	service, _ := newTestService(t)
	ctx := testContext()
	root := Actor{UserID: "user-root", Email: "root@example.test", RequestID: "req-root", IP: "127.0.0.1"}
	second := Actor{UserID: "user-second", Email: "second@example.test", RequestID: "req-second", IP: "127.0.0.1"}

	draft, err := service.CreateRule(ctx, root, sampleDraft("1.0.0", `{"coefficient":3,"offset":7}`))
	if err != nil {
		t.Fatalf("create draft: %v", err)
	}
	impact, err := service.ImpactForDataRef(ctx, " hanzi ")
	if err != nil {
		t.Fatalf("impact for hanzi: %v", err)
	}
	if impact.Dataset != "hanzi" || impact.AutoRecompute || impact.PublishedRules != 0 ||
		len(impact.Rules) != 1 || impact.Rules[0].ID != draft.ID || impact.Rules[0].Status != StatusDraft ||
		impact.Rules[0].Module != ModuleSample || impact.Rules[0].Version != "1.0.0" ||
		len(impact.Rules[0].AffectedFields) != 2 || impact.Rules[0].AffectedFields[0] != "result" ||
		impact.Rules[0].AffectedFields[1] != "formula" || impact.Rules[0].DataRefs[0] != "hanzi" {
		t.Fatalf("unexpected draft impact: %+v", impact)
	}
	if len(impact.Modules) != 1 || impact.Modules[0] != ModuleSample ||
		len(impact.AffectedFields) != 2 || impact.AffectedFields[0] != "formula" || impact.AffectedFields[1] != "result" {
		t.Fatalf("unexpected impact modules/fields: %+v", impact)
	}
	if impact.History.Supported || !strings.Contains(impact.History.Note, "R1 计算引擎不消费基础资料") || !strings.Contains(impact.Note, "不会自动改写历史计算结果") {
		t.Fatalf("impact must disclose the R1 data-consumption boundary: %+v", impact)
	}

	// Exact dataRefs matching: another dataset must not inherit the reference,
	// and dataRefs entries are not prefix/substring matched.
	for _, other := range []string{"classics", "hanzi.extra"} {
		empty, err := service.ImpactForDataRef(ctx, other)
		if err != nil {
			t.Fatalf("impact for %s: %v", other, err)
		}
		if len(empty.Rules) != 0 || len(empty.Modules) != 0 || len(empty.AffectedFields) != 0 || empty.PublishedRules != 0 {
			t.Fatalf("dataset %s must have no rule impact: %+v", other, empty)
		}
	}
	if _, err := service.ImpactForDataRef(ctx, "  "); err == nil {
		t.Fatal("empty dataset must fail validation")
	} else {
		mustValidation(t, err)
	}

	if _, err := service.SubmitRule(ctx, root, draft.ID); err != nil {
		t.Fatalf("submit: %v", err)
	}
	if _, err := service.RunValidation(ctx, root, ModuleSample, samplecalc.AlgorithmVersion); err != nil {
		t.Fatalf("run validation: %v", err)
	}
	if _, err := service.ReviewRule(ctx, second, draft.ID, "approve", "数据影响测试通过"); err != nil {
		t.Fatalf("approve: %v", err)
	}
	publishedImpact, err := service.ImpactForDataRef(ctx, "hanzi")
	if err != nil {
		t.Fatalf("impact after publish: %v", err)
	}
	if publishedImpact.PublishedRules != 1 || len(publishedImpact.Rules) != 1 || publishedImpact.Rules[0].Status != StatusPublished {
		t.Fatalf("published rule was not counted: %+v", publishedImpact)
	}
}

func TestEnsureBaselineRulesSeedsPublishedBaselinesIdempotently(t *testing.T) {
	service, db := newTestService(t)
	ctx := testContext()
	for i := 0; i < 3; i++ {
		if err := service.EnsureBaselineRules(ctx); err != nil {
			t.Fatalf("ensure baseline rules #%d: %v", i+1, err)
		}
	}
	items, total, err := service.ListRules(ctx, ListFilter{Limit: 50})
	if err != nil || total != 2 || len(items) != 2 {
		t.Fatalf("baseline rules: total=%d items=%+v err=%v", total, items, err)
	}
	byKey := map[string]RuleVersion{}
	for _, item := range items {
		byKey[item.RuleKey] = item
		if item.Status != StatusPublished || item.CreatedBy != "system" || item.CreatedByEmail != "system" ||
			item.PublishedAt == nil || item.PublishedBy == nil || *item.PublishedBy != "system" ||
			item.SubmittedAt != nil || item.ReviewedAt != nil {
			t.Fatalf("baseline rule is not a system publication: %+v", item)
		}
	}
	calendar, ok := byKey[RuleKeyCalendar]
	if !ok || calendar.Version != calcore.RuleVersion || calendar.AlgorithmVersion != calcore.AlgorithmVersion ||
		calendar.Params["ganZhiBasis"] != calcore.GanZhiBasis || len(calendar.AffectedFields) == 0 {
		t.Fatalf("calendar baseline wrong: %+v", calendar)
	}
	sample, ok := byKey[RuleKeySample]
	if !ok || sample.Version != samplecalc.RuleVersion || sample.AlgorithmVersion != samplecalc.AlgorithmVersion ||
		sample.Params["formula"] != samplecalc.Formula {
		t.Fatalf("sample baseline wrong: %+v", sample)
	}
	var rows, baselineAudits int
	if err := db.GetContext(ctx, &rows, `SELECT COUNT(*) FROM rule_versions`); err != nil || rows != 2 {
		t.Fatalf("rule_versions rows=%d err=%v, want 2", rows, err)
	}
	if err := db.GetContext(ctx, &baselineAudits, `SELECT COUNT(*) FROM audit_logs
		WHERE action = 'rule.created' AND details_json LIKE '%"baseline":true%'`); err != nil || baselineAudits != 2 {
		t.Fatalf("baseline audit rows=%d err=%v, want 2", baselineAudits, err)
	}
	// A fresh deployment has no validation runs yet; the seeded baseline is a
	// code-constant projection and does not pretend to be a reviewed release.
	if _, runTotal, err := service.ListValidationRuns(ctx, "", 50, 0); err != nil || runTotal != 0 {
		t.Fatalf("baseline seeding must not fabricate validation runs: total=%d err=%v", runTotal, err)
	}
}

func TestEnsureBaselineRulesPreservesExistingRuleKeyHistory(t *testing.T) {
	service, _ := newTestService(t)
	ctx := testContext()
	root := Actor{UserID: "user-root", Email: "root@example.test"}
	custom, err := service.CreateRule(ctx, root, sampleDraft("1.0.1", `{"coefficient":4,"offset":7}`))
	if err != nil {
		t.Fatalf("create custom sample rule: %v", err)
	}
	if err := service.EnsureBaselineRules(ctx); err != nil {
		t.Fatalf("ensure baseline rules with existing history: %v", err)
	}
	sampleItems, sampleTotal, err := service.ListRules(ctx, ListFilter{Module: ModuleSample, Limit: 50})
	if err != nil || sampleTotal != 1 || len(sampleItems) != 1 || sampleItems[0].ID != custom.ID {
		t.Fatalf("existing sample rule history was overwritten: total=%d items=%+v err=%v", sampleTotal, sampleItems, err)
	}
	calendarItems, calendarTotal, err := service.ListRules(ctx, ListFilter{Module: ModuleCalendar, Limit: 50})
	if err != nil || calendarTotal != 1 || len(calendarItems) != 1 ||
		calendarItems[0].RuleKey != RuleKeyCalendar || calendarItems[0].Version != calcore.RuleVersion {
		t.Fatalf("calendar baseline missing beside existing sample history: total=%d items=%+v err=%v", calendarTotal, calendarItems, err)
	}
}

func sampleDraft(version string, params string) RuleDraftInput {
	return RuleDraftInput{
		RuleKey: RuleKeySample, Name: "工程验证样例规则", Module: ModuleSample, Version: version,
		AlgorithmVersion: samplecalc.AlgorithmVersion, Scope: "sample 模块工程验证范围",
		Description: "仅用于 R1 版本链路验证的合成规则",
		Params:      json.RawMessage(params),
		DataRefs:    []string{"hanzi"}, AffectedFields: []string{"result", "formula"},
		ChangeNote: "创建合成规则版本 " + version,
	}
}

func auditActionCounts(t *testing.T, db *sqlx.DB) map[string]int {
	t.Helper()
	var actions []string
	if err := db.Select(&actions, `SELECT action FROM audit_logs`); err != nil {
		t.Fatalf("load audit actions: %v", err)
	}
	counts := map[string]int{}
	for _, action := range actions {
		counts[action]++
	}
	return counts
}

func mustConflict(t *testing.T, err error) {
	t.Helper()
	var conflictErr *ConflictError
	if !errors.As(err, &conflictErr) {
		t.Fatalf("expected *ConflictError, got %T %v", err, err)
	}
}

func mustValidation(t *testing.T, err error) {
	t.Helper()
	var validationErr *ValidationError
	if !errors.As(err, &validationErr) {
		t.Fatalf("expected *ValidationError, got %T %v", err, err)
	}
}

func TestRuleLifecyclePublishRollbackAndAudit(t *testing.T) {
	service, db := newTestService(t)
	ctx := testContext()
	root := Actor{UserID: "user-root", Email: "root@example.test", RequestID: "req-root", IP: "127.0.0.1"}
	second := Actor{UserID: "user-second", Email: "second@example.test", RequestID: "req-second", IP: "127.0.0.1"}

	draft, err := service.CreateRule(ctx, root, sampleDraft("1.0.0", `{"coefficient":3,"offset":7}`))
	if err != nil {
		t.Fatalf("create draft: %v", err)
	}
	if draft.Status != StatusDraft || draft.CreatedBy != root.UserID || draft.CreatedByEmail != root.Email || draft.BasedOnID != nil {
		t.Fatalf("unexpected created draft: %+v", draft)
	}
	if draft.Params["coefficient"] != float64(3) || draft.Params["offset"] != float64(7) {
		t.Fatalf("params not stored as object: %+v", draft.Params)
	}
	if len(draft.DataRefs) != 1 || draft.DataRefs[0] != "hanzi" || len(draft.AffectedFields) != 2 {
		t.Fatalf("list fields not stored: %+v", draft)
	}

	// Editing a draft keeps it a draft and records rule.updated.
	name := "工程验证样例规则（修订）"
	params := json.RawMessage(`{"coefficient":4,"offset":7}`)
	updated, err := service.UpdateRule(ctx, root, draft.ID, RulePatch{Name: &name, Params: params})
	if err != nil {
		t.Fatalf("update draft: %v", err)
	}
	if updated.Status != StatusDraft || updated.Name != name || updated.Params["coefficient"] != float64(4) {
		t.Fatalf("draft update not applied: %+v", updated)
	}

	// Duplicate ruleKey+version is a conflict, and unknown modules/scripts are
	// validated away before any row is written.
	if _, err := service.CreateRule(ctx, root, sampleDraft("1.0.0", `{}`)); err == nil {
		t.Fatal("duplicate ruleKey+version must fail")
	} else {
		mustConflict(t, err)
	}
	badModule := sampleDraft("1.0.1", `{}`)
	badModule.Module = "astrology"
	if _, err := service.CreateRule(ctx, root, badModule); err == nil {
		t.Fatal("unknown module must fail")
	} else {
		mustValidation(t, err)
	}
	badParams := sampleDraft("1.0.1", `["not","object"]`)
	if _, err := service.CreateRule(ctx, root, badParams); err == nil {
		t.Fatal("array params must fail")
	} else {
		mustValidation(t, err)
	}

	submitted, err := service.SubmitRule(ctx, root, draft.ID)
	if err != nil {
		t.Fatalf("submit: %v", err)
	}
	if submitted.Status != StatusInReview || submitted.SubmittedBy == nil || *submitted.SubmittedBy != root.UserID || submitted.SubmittedAt == nil {
		t.Fatalf("unexpected submitted version: %+v", submitted)
	}
	if _, err := service.UpdateRule(ctx, root, draft.ID, RulePatch{Name: &name}); err == nil {
		t.Fatal("in_review version must not be editable")
	} else {
		mustConflict(t, err)
	}
	if _, err := service.SubmitRule(ctx, root, draft.ID); err == nil {
		t.Fatal("double submit must fail")
	} else {
		mustConflict(t, err)
	}

	// Self review is forbidden before the validation gate is even consulted.
	if _, err := service.ReviewRule(ctx, root, draft.ID, "approve", "self"); err == nil {
		t.Fatal("creator self-review must be forbidden")
	} else {
		var forbiddenErr *ForbiddenError
		if !errors.As(err, &forbiddenErr) {
			t.Fatalf("expected *ForbiddenError, got %T %v", err, err)
		}
	}

	// Second administrator without a validation run: gate blocks with reason missing.
	if _, err := service.ReviewRule(ctx, second, draft.ID, "approve", "ok"); err == nil {
		t.Fatal("approval without validation must fail")
	} else {
		var gateErr *ValidationRequiredError
		if !errors.As(err, &gateErr) {
			t.Fatalf("expected *ValidationRequiredError, got %T %v", err, err)
		}
		if gateErr.Reason != "missing" || gateErr.Category != ModuleSample || gateErr.AlgorithmVersion != samplecalc.AlgorithmVersion {
			t.Fatalf("unexpected gate details: %+v", gateErr)
		}
	}

	run, err := service.RunValidation(ctx, root, ModuleSample, samplecalc.AlgorithmVersion)
	if err != nil {
		t.Fatalf("run sample validation: %v", err)
	}
	if run.Status != ValidationPassed || run.Total != 3 || run.Passed != 3 || run.Failed != 0 || len(run.Results) != 3 {
		t.Fatalf("unexpected sample validation run: %+v", run)
	}

	published, err := service.ReviewRule(ctx, second, draft.ID, "approve", "验证通过，同意发布")
	if err != nil {
		t.Fatalf("approve: %v", err)
	}
	if published.Status != StatusPublished || published.ReviewedBy == nil || *published.ReviewedBy != second.UserID ||
		published.PublishedBy == nil || *published.PublishedBy != second.UserID ||
		published.ReviewedAt == nil || published.PublishedAt == nil || published.ReviewNote != "验证通过，同意发布" {
		t.Fatalf("unexpected published version: %+v", published)
	}
	if _, err := service.UpdateRule(ctx, root, draft.ID, RulePatch{Name: &name}); err == nil {
		t.Fatal("published version must not be editable")
	} else {
		mustConflict(t, err)
	}

	// Publish a successor: the previous published version is auto-retired and
	// remains readable as history.
	secondDraft, err := service.CreateRule(ctx, root, sampleDraft("1.0.1", `{"coefficient":5,"offset":7}`))
	if err != nil {
		t.Fatalf("create 1.0.1: %v", err)
	}
	if _, err := service.SubmitRule(ctx, root, secondDraft.ID); err != nil {
		t.Fatalf("submit 1.0.1: %v", err)
	}
	if _, err := service.RunValidation(ctx, root, ModuleSample, samplecalc.AlgorithmVersion); err != nil {
		t.Fatalf("run validation for 1.0.1: %v", err)
	}
	publishedSecond, err := service.ReviewRule(ctx, second, secondDraft.ID, "approve", "1.0.1 通过")
	if err != nil {
		t.Fatalf("approve 1.0.1: %v", err)
	}
	if publishedSecond.Status != StatusPublished {
		t.Fatalf("1.0.1 not published: %+v", publishedSecond)
	}
	retiredFirst, err := service.GetRule(ctx, draft.ID)
	if err != nil {
		t.Fatalf("reload retired 1.0.0: %v", err)
	}
	if retiredFirst.Status != StatusRetired || retiredFirst.RetiredBy == nil || *retiredFirst.RetiredBy != second.UserID ||
		retiredFirst.RetiredAt == nil || !strings.Contains(retiredFirst.RetireNote, "自动停用") {
		t.Fatalf("previous published version not auto-retired: %+v", retiredFirst)
	}
	active, total, err := service.ListRules(ctx, ListFilter{Module: ModuleSample, Status: StatusPublished, Limit: 10})
	if err != nil || total != 1 || len(active) != 1 || active[0].ID != secondDraft.ID {
		t.Fatalf("expected exactly one published version: total=%d items=%+v err=%v", total, active, err)
	}

	// Reject path, then edit back to draft with a cleared review snapshot.
	thirdDraft, err := service.CreateRule(ctx, root, sampleDraft("1.0.2", `{"coefficient":6,"offset":7}`))
	if err != nil {
		t.Fatalf("create 1.0.2: %v", err)
	}
	if _, err := service.SubmitRule(ctx, root, thirdDraft.ID); err != nil {
		t.Fatalf("submit 1.0.2: %v", err)
	}
	rejected, err := service.ReviewRule(ctx, second, thirdDraft.ID, "reject", "参数说明不完整")
	if err != nil {
		t.Fatalf("reject 1.0.2: %v", err)
	}
	if rejected.Status != StatusRejected || rejected.ReviewNote != "参数说明不完整" || rejected.ReviewedAt == nil || rejected.PublishedAt != nil {
		t.Fatalf("unexpected rejected version: %+v", rejected)
	}
	editedBack, err := service.UpdateRule(ctx, root, thirdDraft.ID, RulePatch{Description: stringPointer("补充说明后重新提交")})
	if err != nil {
		t.Fatalf("edit rejected: %v", err)
	}
	if editedBack.Status != StatusDraft || editedBack.SubmittedAt != nil || editedBack.ReviewedAt != nil || editedBack.ReviewNote != "" || editedBack.Description != "补充说明后重新提交" {
		t.Fatalf("rejected edit did not return to clean draft: %+v", editedBack)
	}

	// Rollback drafts a new version from a retired version: patch+1, parameters
	// copied, basedOnId set, and it must pass the full gate again.
	if _, err := service.RollbackRule(ctx, root, thirdDraft.ID, "不应成功"); err == nil {
		t.Fatal("rollback from a draft must fail")
	} else {
		mustConflict(t, err)
	}
	if _, err := service.RollbackRule(ctx, root, draft.ID, "   "); err == nil {
		t.Fatal("rollback without note must fail")
	} else {
		mustValidation(t, err)
	}
	rollbackDraft, err := service.RollbackRule(ctx, root, draft.ID, "恢复 1.0.0 的参数组合")
	if err != nil {
		t.Fatalf("rollback 1.0.0: %v", err)
	}
	if rollbackDraft.Status != StatusDraft || rollbackDraft.Version != "1.0.3" {
		t.Fatalf("unexpected rollback draft: %+v", rollbackDraft)
	}
	if rollbackDraft.BasedOnID == nil || *rollbackDraft.BasedOnID != draft.ID {
		t.Fatalf("rollback basedOnId not set: %+v", rollbackDraft.BasedOnID)
	}
	if rollbackDraft.Params["coefficient"] != float64(4) || rollbackDraft.Scope != draft.Scope ||
		rollbackDraft.AlgorithmVersion != draft.AlgorithmVersion || len(rollbackDraft.DataRefs) != 1 ||
		len(rollbackDraft.AffectedFields) != 2 || rollbackDraft.CreatedBy != root.UserID {
		t.Fatalf("rollback did not copy target content: %+v", rollbackDraft)
	}
	if !strings.Contains(rollbackDraft.ChangeNote, "回滚自 sample.formula v1.0.0：恢复 1.0.0 的参数组合") {
		t.Fatalf("rollback changeNote missing source: %q", rollbackDraft.ChangeNote)
	}
	if _, err := service.SubmitRule(ctx, root, rollbackDraft.ID); err != nil {
		t.Fatalf("submit rollback draft: %v", err)
	}
	if _, err := service.RunValidation(ctx, root, ModuleSample, samplecalc.AlgorithmVersion); err != nil {
		t.Fatalf("run validation for rollback: %v", err)
	}
	rollbackPublished, err := service.ReviewRule(ctx, second, rollbackDraft.ID, "approve", "回滚验证通过")
	if err != nil {
		t.Fatalf("approve rollback: %v", err)
	}
	if rollbackPublished.Status != StatusPublished || rollbackPublished.Version != "1.0.3" {
		t.Fatalf("rollback version not published: %+v", rollbackPublished)
	}
	secondRetired, err := service.GetRule(ctx, secondDraft.ID)
	if err != nil || secondRetired.Status != StatusRetired {
		t.Fatalf("1.0.1 should be auto-retired after rollback publish: %+v err=%v", secondRetired, err)
	}
	oldest, err := service.GetRule(ctx, draft.ID)
	if err != nil || oldest.Status != StatusRetired || oldest.Params["coefficient"] != float64(4) {
		t.Fatalf("historical 1.0.0 row must be preserved: %+v err=%v", oldest, err)
	}
	stillDraft, err := service.GetRule(ctx, thirdDraft.ID)
	if err != nil || stillDraft.Status != StatusDraft {
		t.Fatalf("1.0.2 rejected draft must be untouched: %+v err=%v", stillDraft, err)
	}

	// Impact counts come from the real tables: insert two historical sample
	// calculations with the R1 rule version and verify the counts.
	now := time.Now().UTC()
	if _, err := db.ExecContext(ctx, db.Rebind(`INSERT INTO users (id, email, password_hash, display_name, status, created_at, updated_at)
		VALUES (?, ?, ?, ?, 'active', ?, ?)`), "user-root", "root@example.test", "x", "测试管理员", now, now); err != nil {
		t.Fatalf("insert user fixture: %v", err)
	}
	for i := 0; i < 2; i++ {
		if _, err := db.ExecContext(ctx, db.Rebind(`INSERT INTO sample_calculations
			(id, user_id, input_json, output_json, algorithm_version, rule_version, created_at)
			VALUES (?, ?, ?, ?, ?, ?, ?)`),
			fmt.Sprintf("sample-%d", i), "user-root", `{"value":5,"note":""}`, `{"result":22}`, samplecalc.AlgorithmVersion, "1.0.0", now); err != nil {
			t.Fatalf("insert sample calculation fixture: %v", err)
		}
	}
	impactOld, err := service.Impact(ctx, draft.ID)
	if err != nil {
		t.Fatalf("impact 1.0.0: %v", err)
	}
	if impactOld.AutoRecompute || !impactOld.History.VersionTracked || impactOld.History.RecordCount != 2 ||
		impactOld.History.VersionReferences == nil || *impactOld.History.VersionReferences != 2 ||
		impactOld.History.RuleKeyReferences == nil || *impactOld.History.RuleKeyReferences != 2 {
		t.Fatalf("unexpected 1.0.0 impact: %+v", impactOld)
	}
	if impactOld.CurrentPublished == nil || impactOld.CurrentPublished.ID != rollbackDraft.ID || impactOld.CurrentPublished.Version != "1.0.3" {
		t.Fatalf("impact currentPublished mismatch: %+v", impactOld.CurrentPublished)
	}
	impactNew, err := service.Impact(ctx, rollbackDraft.ID)
	if err != nil {
		t.Fatalf("impact 1.0.3: %v", err)
	}
	if impactNew.History.VersionReferences == nil || *impactNew.History.VersionReferences != 0 ||
		impactNew.History.RuleKeyReferences == nil || *impactNew.History.RuleKeyReferences != 2 {
		t.Fatalf("unexpected 1.0.3 impact: %+v", impactNew.History)
	}

	// Manual retire requires a note and only works on the published version.
	if _, err := service.RetireRule(ctx, root, rollbackDraft.ID, "  "); err == nil {
		t.Fatal("retire without note must fail")
	} else {
		mustValidation(t, err)
	}
	retired, err := service.RetireRule(ctx, root, rollbackDraft.ID, "下线回滚版本")
	if err != nil {
		t.Fatalf("retire: %v", err)
	}
	if retired.Status != StatusRetired || retired.RetiredBy == nil || *retired.RetiredBy != root.UserID || retired.RetireNote != "下线回滚版本" || retired.RetiredAt == nil {
		t.Fatalf("unexpected retired version: %+v", retired)
	}
	if _, err := service.RetireRule(ctx, root, rollbackDraft.ID, "重复停用"); err == nil {
		t.Fatal("double retire must fail")
	} else {
		mustConflict(t, err)
	}
	impactAfterRetire, err := service.Impact(ctx, draft.ID)
	if err != nil {
		t.Fatalf("impact after retire: %v", err)
	}
	if impactAfterRetire.CurrentPublished != nil {
		t.Fatalf("currentPublished should be nil after retire: %+v", impactAfterRetire.CurrentPublished)
	}

	// Audit trail: every lifecycle action is recorded with its reason details.
	counts := auditActionCounts(t, db)
	wantAtLeast := map[string]int{
		"rule.created": 3, "rule.updated": 2, "rule.submitted": 4, "rule.reviewed": 4,
		"rule.published": 3, "rule.retired": 3, "rule.rollback_drafted": 1, "validation.run": 3,
	}
	for action, minimum := range wantAtLeast {
		if counts[action] < minimum {
			t.Fatalf("audit action %s count = %d, want >= %d (all: %v)", action, counts[action], minimum, counts)
		}
	}
	var autoRetired int
	if err := db.GetContext(ctx, &autoRetired, `SELECT COUNT(*) FROM audit_logs WHERE action = 'rule.retired' AND details_json LIKE '%auto_replaced%'`); err != nil {
		t.Fatalf("count auto-retired audits: %v", err)
	}
	if autoRetired != 2 {
		t.Fatalf("auto-retired audit count = %d, want 2", autoRetired)
	}

	// Calendar impact: persisted birth snapshots are attributed by rule key and
	// version; this fixture has no birth rows, so every real count is zero.
	calendarDraft, err := service.CreateRule(ctx, root, RuleDraftInput{
		RuleKey: RuleKeyCalendar, Name: "历法基线规则", Module: ModuleCalendar, Version: "1.0.0",
		AlgorithmVersion: "0.1.0", Scope: "历法基础", Params: json.RawMessage(`{"baseline":"lunar-calendar-v1"}`),
		DataRefs: []string{}, AffectedFields: []string{"birth.calendar.lunarDate"}, ChangeNote: "历法基线",
	})
	if err != nil {
		t.Fatalf("create calendar rule: %v", err)
	}
	calendarImpact, err := service.Impact(ctx, calendarDraft.ID)
	if err != nil {
		t.Fatalf("calendar impact: %v", err)
	}
	if !calendarImpact.History.VersionTracked ||
		calendarImpact.History.VersionReferences == nil || *calendarImpact.History.VersionReferences != 0 ||
		calendarImpact.History.RuleKeyReferences == nil || *calendarImpact.History.RuleKeyReferences != 0 ||
		len(calendarImpact.AffectedProfileFields) == 0 ||
		calendarImpact.AutoRecompute {
		t.Fatalf("unexpected calendar impact: %+v", calendarImpact)
	}
	if calendarImpact.History.RecordCount != 0 {
		t.Fatalf("birth_infos recordCount = %d, want 0 for empty fixture", calendarImpact.History.RecordCount)
	}
}

func stringPointer(value string) *string { return &value }

func insertValidationRun(t *testing.T, db *sqlx.DB, id, category, algorithmVersion, status string, createdAt time.Time) {
	t.Helper()
	passed, failed := 1, 0
	if status == ValidationFailed {
		passed, failed = 0, 1
	}
	if _, err := db.Exec(`INSERT INTO validation_runs
		(id, category, algorithm_version, status, total, passed, failed, duration_ms, results_json, run_by, run_by_email, created_at)
		VALUES (?, ?, ?, ?, 1, ?, ?, 0, '[]', 'user-root', 'root@example.test', ?)`,
		id, category, algorithmVersion, status, passed, failed, createdAt); err != nil {
		t.Fatalf("insert validation run fixture: %v", err)
	}
}

// TestApprovalGateReasons drives every non-passing gate branch: missing runs,
// runs for the wrong category/version, a newer failed run, and a fresh pass.
func TestApprovalGateReasons(t *testing.T) {
	service, db := newTestService(t)
	ctx := testContext()
	root := Actor{UserID: "user-root", Email: "root@example.test"}
	second := Actor{UserID: "user-second", Email: "second@example.test"}

	rule, err := service.CreateRule(ctx, root, sampleDraft("1.0.0", `{"coefficient":3}`))
	if err != nil {
		t.Fatalf("create rule: %v", err)
	}
	if _, err := service.SubmitRule(ctx, root, rule.ID); err != nil {
		t.Fatalf("submit rule: %v", err)
	}
	assertGate := func(reason string) *ValidationRequiredError {
		t.Helper()
		_, err := service.ReviewRule(ctx, second, rule.ID, "approve", "门禁检查")
		var gateErr *ValidationRequiredError
		if !errors.As(err, &gateErr) {
			t.Fatalf("expected *ValidationRequiredError, got %T %v", err, err)
		}
		if gateErr.Reason != reason {
			t.Fatalf("gate reason = %q, want %q (%v)", gateErr.Reason, reason, gateErr.Message)
		}
		return gateErr
	}

	// A passing run for another category does not unlock the sample gate, and a
	// sample run for a different algorithm version does not match either.
	if _, err := service.RunValidation(ctx, root, ModuleCalendar, calcore.AlgorithmVersion); err != nil {
		t.Fatalf("run calendar validation: %v", err)
	}
	insertValidationRun(t, db, "run-other-version", ModuleSample, "0.0.1", ValidationPassed, Now())
	gateErr := assertGate("missing")
	if gateErr.LatestRunID != "" || gateErr.LatestRunStatus != "" || gateErr.LatestRunAt != nil {
		t.Fatalf("missing gate must not report a latest run: %+v", gateErr)
	}
	if got, err := service.GetRule(ctx, rule.ID); err != nil || got.Status != StatusInReview {
		t.Fatalf("missing gate must leave the rule in review: %+v err=%v", got, err)
	}

	// An earlier passing sample run followed by a newer failed sample run still
	// blocks: the latest run for module+algorithmVersion is the decisive one.
	insertValidationRun(t, db, "run-pass-1", ModuleSample, samplecalc.AlgorithmVersion, ValidationPassed, Now())
	insertValidationRun(t, db, "run-fail-1", ModuleSample, samplecalc.AlgorithmVersion, ValidationFailed, Now())
	gateErr = assertGate("failed")
	if gateErr.LatestRunID != "run-fail-1" || gateErr.LatestRunStatus != ValidationFailed || gateErr.LatestRunAt == nil ||
		gateErr.Category != ModuleSample || gateErr.AlgorithmVersion != samplecalc.AlgorithmVersion {
		t.Fatalf("failed gate details wrong: %+v", gateErr)
	}
	if got, err := service.GetRule(ctx, rule.ID); err != nil || got.Status != StatusInReview {
		t.Fatalf("failed gate must leave the rule in review: %+v err=%v", got, err)
	}

	// The newest run now passes, so the second administrator can publish.
	insertValidationRun(t, db, "run-pass-2", ModuleSample, samplecalc.AlgorithmVersion, ValidationPassed, Now())
	published, err := service.ReviewRule(ctx, second, rule.ID, "approve", "最新验证通过")
	if err != nil {
		t.Fatalf("approve after fresh pass: %v", err)
	}
	if published.Status != StatusPublished || published.PublishedAt == nil || published.ReviewedBy == nil || *published.ReviewedBy != second.UserID {
		t.Fatalf("unexpected published rule: %+v", published)
	}
}

// TestCreatorCanRejectOwnSubmission documents the deliberate asymmetry: only
// approval/publishing requires a second administrator; a creator or submitter
// may reject their own in-review version (for example to withdraw it).
func TestCreatorCanRejectOwnSubmission(t *testing.T) {
	service, _ := newTestService(t)
	ctx := testContext()
	root := Actor{UserID: "user-root", Email: "root@example.test"}
	second := Actor{UserID: "user-second", Email: "second@example.test"}
	rule, err := service.CreateRule(ctx, root, sampleDraft("1.0.0", `{"coefficient":3}`))
	if err != nil {
		t.Fatalf("create rule: %v", err)
	}
	if _, err := service.SubmitRule(ctx, root, rule.ID); err != nil {
		t.Fatalf("submit rule: %v", err)
	}
	rejected, err := service.ReviewRule(ctx, root, rule.ID, "reject", "撤回本次提交")
	if err != nil {
		t.Fatalf("creator reject own submission: %v", err)
	}
	if rejected.Status != StatusRejected || rejected.ReviewNote != "撤回本次提交" || rejected.ReviewedBy == nil || *rejected.ReviewedBy != root.UserID {
		t.Fatalf("unexpected self-rejected rule: %+v", rejected)
	}
	// A rejected version cannot be approved/published until it is edited back to
	// draft and submitted again.
	_, err = service.ReviewRule(ctx, second, rule.ID, "approve", "重复审核")
	var conflictErr *ConflictError
	if !errors.As(err, &conflictErr) {
		t.Fatalf("expected *ConflictError for approving a rejected version, got %T %v", err, err)
	}
}
