package rules

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"testing"

	calcore "mingli.local/platform/pkg/core/calendar"
	"mingli.local/platform/pkg/core/samplecalc"
)

func TestCatalogUsesCodeOwnedConstants(t *testing.T) {
	catalog := Catalog()
	if len(catalog) != 2 {
		t.Fatalf("expected 2 code algorithms, got %d", len(catalog))
	}
	byModule := map[string]Algorithm{}
	for _, algorithm := range catalog {
		byModule[algorithm.Module] = algorithm
	}
	calendar, ok := byModule[ModuleCalendar]
	if !ok {
		t.Fatal("calendar algorithm missing")
	}
	if calendar.Code != "calendar" || calendar.Version != calcore.AlgorithmVersion ||
		calendar.Name != "历法基础" || calendar.Dependency != calcore.LibraryVersion ||
		calendar.RuleKey != RuleKeyCalendar || calendar.SourceRef != "pkg/core/calendar" ||
		calendar.Status != StatusPublished || calendar.CreatedBy != "system" {
		t.Fatalf("unexpected calendar algorithm: %+v", calendar)
	}
	if calendar.ParametersConsumed {
		t.Fatal("R1 calendar engine must not claim to consume published rule params")
	}
	sample, ok := byModule[ModuleSample]
	if !ok {
		t.Fatal("sample algorithm missing")
	}
	if sample.Code != "sample" || sample.Version != samplecalc.AlgorithmVersion ||
		sample.Name != "工程验证样例" || sample.Dependency != samplecalc.Formula ||
		sample.RuleKey != RuleKeySample || sample.SourceRef != "pkg/core/samplecalc" ||
		sample.Status != StatusPublished || sample.CreatedBy != "system" {
		t.Fatalf("unexpected sample algorithm: %+v", sample)
	}
	if sample.ParametersConsumed {
		t.Fatal("R1 sample engine must not claim to consume published rule params")
	}
	if _, ok := AlgorithmByModule("astrology"); ok {
		t.Fatal("unknown module must not resolve")
	}
	if got, ok := AlgorithmByModule(" Calendar "); ok || got.Module != "" {
		t.Fatal("AlgorithmByModule must not normalize on its own")
	}
	if got := NormalizeModule(" Calendar "); got != ModuleCalendar {
		t.Fatalf("NormalizeModule = %q", got)
	}
}

func TestValidationCategoriesExposeAvailableAndPlanned(t *testing.T) {
	service, _ := newTestService(t)
	ctx := testContext()
	categories, err := service.ListValidationCategories(ctx)
	if err != nil {
		t.Fatalf("list categories: %v", err)
	}
	if len(categories) != 8 {
		t.Fatalf("expected 8 categories, got %d", len(categories))
	}
	want := []string{"calendar", "sample", "bazi", "ziwei", "astrology", "naming", "compatibility", "daily"}
	for index, category := range categories {
		if category.Category != want[index] {
			t.Fatalf("category order[%d] = %q, want %q", index, category.Category, want[index])
		}
		available := category.Category == "calendar" || category.Category == "sample"
		if category.Available != available {
			t.Fatalf("category %s available=%v", category.Category, category.Available)
		}
		if available && (category.Status != "available" || category.AlgorithmVersion == "") {
			t.Fatalf("available category %s incomplete: %+v", category.Category, category)
		}
		if !available && (category.Status != "planned" || category.AlgorithmVersion != "" || category.Description == "") {
			t.Fatalf("planned category %s incomplete: %+v", category.Category, category)
		}
		if category.LatestRun != nil {
			t.Fatalf("category %s should have no run before execution", category.Category)
		}
	}
}

func TestGoldenSuitesUseRealVectors(t *testing.T) {
	calendarCases := goldenCases(ModuleCalendar)
	if len(calendarCases) < 4 {
		t.Fatalf("calendar golden suite must cover at least the required vectors, got %d", len(calendarCases))
	}
	calendarResults, calendarPassed, calendarFailed := executeGoldenCases(calendarCases)
	if calendarFailed != 0 || calendarPassed != len(calendarCases) {
		t.Fatalf("calendar golden suite: passed=%d failed=%d results=%+v", calendarPassed, calendarFailed, calendarResults)
	}
	byID := map[string]ValidationCaseResult{}
	for _, result := range calendarResults {
		byID[result.CaseID] = result
	}
	c01 := byID["C-01"]
	if c01.Actual["utc"] != "2024-02-10T00:30:00Z" || c01.Actual["localTime"] != "08:30:00" {
		t.Fatalf("C-01 actual mismatch: %+v", c01.Actual)
	}
	if c01.Actual["lunarYear"] != 2024 || c01.Actual["lunarMonth"] != 1 || c01.Actual["lunarDay"] != 1 {
		t.Fatalf("C-01 lunar mismatch: %+v", c01.Actual)
	}
	if c01.Actual["yearPillar"] != "甲辰" {
		t.Fatalf("C-01 year pillar mismatch: %+v", c01.Actual)
	}
	if byID["C-03"].Actual["lichunInstantUtc"] != "2024-02-04T08:27:07Z" {
		t.Fatalf("C-03 lichun mismatch: %+v", byID["C-03"].Actual)
	}
	if byID["C-04"].Actual["rejected"] != true || byID["C-04"].Actual["errorContains"] != "不存在" {
		t.Fatalf("C-04 DST gap mismatch: %+v", byID["C-04"].Actual)
	}
	if byID["C-06"].Actual["instantGenerated"] != false || byID["C-06"].Actual["hourPillarGenerated"] != false {
		t.Fatalf("C-06 unknown time mismatch: %+v", byID["C-06"].Actual)
	}
	if byID["C-09"].Actual["winterSolsticeUtc"] != "2024-12-21T09:20:35Z" ||
		byID["C-09"].Actual["shanghaiTerm"] != "冬至" || byID["C-09"].Actual["honoluluTerm"] != "冬至" {
		t.Fatalf("C-09 winter solstice canonical name mismatch: %+v", byID["C-09"].Actual)
	}

	// Re-derive the expected SHA-256 digests from the documented canonical input
	// JSON instead of trusting the constants in the suite.
	expected := map[int]string{
		0:  "c3b495f2025c8f4caa2afcd7486c2aa96c3a6e9d77f1e2a256f3aea470471b99",
		42: "57a542825768c775f3e7f6d97dffff0d0d072dcd82806e9287f55acdc0d3b0f7",
		-3: "a58082e37c2c2ccb67f7867dd833fc32818fde46d6078c98f858be29a21ae4fe",
	}
	canonical := map[int]string{
		0:  `{"value":0,"note":""}`,
		42: `{"value":42,"note":""}`,
		-3: `{"value":-3,"note":""}`,
	}
	for value, want := range expected {
		sum := sha256.Sum256([]byte(canonical[value]))
		if got := hex.EncodeToString(sum[:]); got != want {
			t.Fatalf("digest for value %d: derived %s, constant %s", value, got, want)
		}
	}

	sampleCases := goldenCases(ModuleSample)
	if len(sampleCases) != 3 {
		t.Fatalf("expected 3 sample golden cases, got %d", len(sampleCases))
	}
	sampleResults, samplePassed, sampleFailed := executeGoldenCases(sampleCases)
	if sampleFailed != 0 || samplePassed != 3 {
		t.Fatalf("sample golden suite: passed=%d failed=%d results=%+v", samplePassed, sampleFailed, sampleResults)
	}
	wantResults := map[string]int{"S-01": 7, "S-02": 133, "S-03": -2}
	for _, result := range sampleResults {
		if result.Actual["result"] != wantResults[result.CaseID] {
			t.Fatalf("%s result mismatch: %+v", result.CaseID, result.Actual)
		}
		if result.Actual["deterministic"] != true || result.Actual["digestHexLength"] != 64 {
			t.Fatalf("%s determinism/digest mismatch: %+v", result.CaseID, result.Actual)
		}
	}
}

func TestValidationRejectsPlannedAndMismatchedRequests(t *testing.T) {
	service, _ := newTestService(t)
	ctx := testContext()
	actor := Actor{UserID: "user-1", Email: "root@example.test"}
	cases := []struct {
		name, category, version string
	}{
		{"unknown category", "unknown", "0.1.0"},
		{"planned category", "bazi", "0.1.0"},
		{"missing version", "sample", ""},
		{"mismatched version", "sample", "9.9.9"},
	}
	for _, tc := range cases {
		if _, err := service.RunValidation(ctx, actor, tc.category, tc.version); err == nil {
			t.Fatalf("%s: expected validation error", tc.name)
		} else if _, ok := err.(*ValidationError); !ok {
			t.Fatalf("%s: expected *ValidationError, got %T %v", tc.name, err, err)
		}
	}
	if _, _, err := service.ListValidationRuns(ctx, "nope", 10, 0); err == nil {
		t.Fatal("unknown category filter must fail")
	}
}

func TestNextPatchVersion(t *testing.T) {
	cases := []struct {
		versions []string
		want     string
	}{
		{[]string{"1.0.0"}, "1.0.1"},
		{[]string{"1.0.0", "1.0.1"}, "1.0.2"},
		{[]string{"1.0.5", "1.1.0", "1.0.9"}, "1.1.1"},
		{[]string{"2.0.0", "1.9.9"}, "2.0.1"},
	}
	for _, tc := range cases {
		got, err := nextPatchVersion(tc.versions)
		if err != nil {
			t.Fatalf("nextPatchVersion(%v): %v", tc.versions, err)
		}
		if got != tc.want {
			t.Fatalf("nextPatchVersion(%v) = %q, want %q", tc.versions, got, tc.want)
		}
	}
	if _, err := nextPatchVersion(nil); err == nil {
		t.Fatal("empty version list must fail")
	}
	if _, err := nextPatchVersion([]string{"1.0"}); err == nil {
		t.Fatal("malformed version must fail")
	}
}

func TestCanonicalParams(t *testing.T) {
	valid := map[string]string{
		`{"b":2,"a":1}`:                 `{"a":1,"b":2}`,
		` { "nested": {"x": [1, 2]} } `: `{"nested":{"x":[1,2]}}`,
		`{}`:                            `{}`,
	}
	for input, want := range valid {
		got, err := canonicalParams([]byte(input))
		if err != nil {
			t.Fatalf("canonicalParams(%s): %v", input, err)
		}
		if got != want {
			t.Fatalf("canonicalParams(%s) = %s, want %s", input, got, want)
		}
	}
	invalid := []string{"", "null", "[]", `"text"`, "42", "true", `{"a":1} {"b":2}`, "not json"}
	for _, input := range invalid {
		if _, err := canonicalParams([]byte(input)); err == nil {
			t.Fatalf("canonicalParams(%q) should be rejected", input)
		}
	}
	oversized := `{"pad":"` + strings.Repeat("x", MaxParamsBytes) + `"}`
	if _, err := canonicalParams([]byte(oversized)); err == nil {
		t.Fatal("oversized params must be rejected")
	}
}
