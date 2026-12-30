package rules

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"sort"
	"strings"
	"time"

	"github.com/jmoiron/sqlx"

	"mingli.local/platform/internal/infrastructure/database"
	"mingli.local/platform/internal/infrastructure/ids"
	"mingli.local/platform/internal/modules/audit"
	calcore "mingli.local/platform/pkg/core/calendar"
	"mingli.local/platform/pkg/core/samplecalc"
)

// Validation run outcomes.
const (
	ValidationPassed = "passed"
	ValidationFailed = "failed"
)

// ValidationCaseResult keeps the expected/actual summaries of one golden case so
// the admin surface can show exactly which assertion passed or drifted.
type ValidationCaseResult struct {
	CaseID      string         `json:"caseId"`
	Name        string         `json:"name"`
	Passed      bool           `json:"passed"`
	Expected    map[string]any `json:"expected"`
	Actual      map[string]any `json:"actual"`
	Differences []string       `json:"differences"`
}

// ValidationRunSummary is the compact form embedded in the category list.
type ValidationRunSummary struct {
	ID               string    `json:"id"`
	Category         string    `json:"category"`
	AlgorithmVersion string    `json:"algorithmVersion"`
	Status           string    `json:"status"`
	Total            int       `json:"total"`
	Passed           int       `json:"passed"`
	Failed           int       `json:"failed"`
	DurationMs       int64     `json:"durationMs"`
	RunBy            string    `json:"runBy"`
	RunByEmail       string    `json:"runByEmail"`
	CreatedAt        time.Time `json:"createdAt"`
}

// ValidationRun is a persisted execution of the read-only golden suite.
type ValidationRun struct {
	ID               string                 `json:"id"`
	Category         string                 `json:"category"`
	AlgorithmVersion string                 `json:"algorithmVersion"`
	Status           string                 `json:"status"`
	Total            int                    `json:"total"`
	Passed           int                    `json:"passed"`
	Failed           int                    `json:"failed"`
	DurationMs       int64                  `json:"durationMs"`
	Results          []ValidationCaseResult `json:"results"`
	RunBy            string                 `json:"runBy"`
	RunByEmail       string                 `json:"runByEmail"`
	CreatedAt        time.Time              `json:"createdAt"`
}

// ValidationCategory describes one R1 validation category. Only the two
// available categories execute; the rest are explicit R2/R4 placeholders and
// never report results.
type ValidationCategory struct {
	Category         string                `json:"category"`
	Name             string                `json:"name"`
	Status           string                `json:"status"`
	Available        bool                  `json:"available"`
	Description      string                `json:"description"`
	AlgorithmVersion string                `json:"algorithmVersion"`
	LatestRun        *ValidationRunSummary `json:"latestRun"`
}

type categoryDef struct {
	category    string
	name        string
	available   bool
	description string
}

var validationCategoryDefs = []categoryDef{
	{ModuleCalendar, "历法", true, "历法基础：精确/未知时间、农历、闰月、IANA 时区、夏令时、节气与历史日期；Go 内只读黄金样例。"},
	{ModuleSample, "工程验证样例", true, "工程验证样例（result = value * 3 + 7）：校验输入摘要、版本与确定性；不是命理业务。"},
	{"bazi", "八字", false, "规划中：待 R2 八字流派规则（换日、子时、真太阳时）与标准样例签署后接入。"},
	{"ziwei", "紫微", false, "规划中：待 R4 紫微安星、四化、闰月与命身宫规则签署后接入。"},
	{"astrology", "占星", false, "规划中：待 R2 星历、宫位制、容许度与高纬度口径签署后接入。"},
	{"naming", "起名", false, "规划中：待字库授权、流派与姓名评价口径签署后接入。"},
	{"compatibility", "合盘", false, "规划中：待 D-04 人数口径与关系场景规则签署后接入。"},
	{"daily", "每日黄历", false, "规划中：待 OPEN-03 黄历规则与宜忌范围签署后接入。"},
}

func validationCategoryDef(category string) (categoryDef, bool) {
	for _, def := range validationCategoryDefs {
		if def.category == category {
			return def, true
		}
	}
	return categoryDef{}, false
}

type validationRunRecord struct {
	ID               string    `db:"id"`
	Category         string    `db:"category"`
	AlgorithmVersion string    `db:"algorithm_version"`
	Status           string    `db:"status"`
	Total            int       `db:"total"`
	Passed           int       `db:"passed"`
	Failed           int       `db:"failed"`
	DurationMs       int64     `db:"duration_ms"`
	ResultsJSON      string    `db:"results_json"`
	RunBy            string    `db:"run_by"`
	RunByEmail       string    `db:"run_by_email"`
	CreatedAt        time.Time `db:"created_at"`
}

const validationRunColumns = `id, category, algorithm_version, status, total, passed, failed, duration_ms, results_json, run_by, run_by_email, created_at`

func decodeValidationRun(row validationRunRecord) (ValidationRun, error) {
	results := []ValidationCaseResult{}
	if err := json.Unmarshal([]byte(row.ResultsJSON), &results); err != nil {
		return ValidationRun{}, fmt.Errorf("decode validation results: %w", err)
	}
	if results == nil {
		results = []ValidationCaseResult{}
	}
	for i := range results {
		if results[i].Expected == nil {
			results[i].Expected = map[string]any{}
		}
		if results[i].Actual == nil {
			results[i].Actual = map[string]any{}
		}
		if results[i].Differences == nil {
			results[i].Differences = []string{}
		}
	}
	return ValidationRun{
		ID: row.ID, Category: row.Category, AlgorithmVersion: row.AlgorithmVersion, Status: row.Status,
		Total: row.Total, Passed: row.Passed, Failed: row.Failed, DurationMs: row.DurationMs,
		Results: results, RunBy: row.RunBy, RunByEmail: row.RunByEmail, CreatedAt: row.CreatedAt,
	}, nil
}

func validationRunSummary(row validationRunRecord) ValidationRunSummary {
	return ValidationRunSummary{
		ID: row.ID, Category: row.Category, AlgorithmVersion: row.AlgorithmVersion, Status: row.Status,
		Total: row.Total, Passed: row.Passed, Failed: row.Failed, DurationMs: row.DurationMs,
		RunBy: row.RunBy, RunByEmail: row.RunByEmail, CreatedAt: row.CreatedAt,
	}
}

// ListValidationCategories returns every validation category with its latest
// run summary (latest overall for that category, regardless of the run version).
func (s *Service) ListValidationCategories(ctx context.Context) ([]ValidationCategory, error) {
	out := make([]ValidationCategory, 0, len(validationCategoryDefs))
	for _, def := range validationCategoryDefs {
		item := ValidationCategory{
			Category: def.category, Name: def.name, Status: "planned", Available: false, Description: def.description,
		}
		if def.available {
			item.Status = "available"
			item.Available = true
			if algorithm, ok := AlgorithmByModule(def.category); ok {
				item.AlgorithmVersion = algorithm.Version
			}
		}
		latest, err := s.latestValidationRun(ctx, s.db, def.category, "")
		if err != nil {
			return nil, err
		}
		if latest != nil {
			summary := validationRunSummary(*latest)
			item.LatestRun = &summary
		}
		out = append(out, item)
	}
	return out, nil
}

// RunValidation executes the code-registered golden suite for an available
// category. Arbitrary scripts are never accepted: the only inputs are the
// category name and the code-owned algorithm version.
func (s *Service) RunValidation(ctx context.Context, actor Actor, category, algorithmVersion string) (ValidationRun, error) {
	category = strings.ToLower(strings.TrimSpace(category))
	algorithmVersion = strings.TrimSpace(algorithmVersion)
	def, ok := validationCategoryDef(category)
	if !ok {
		return ValidationRun{}, validation("未知的验证类别 %q", category)
	}
	if !def.available {
		return ValidationRun{}, validation("类别 %q 当前为规划项，尚无已实现的黄金样例，不能运行验证", category)
	}
	algorithm, ok := AlgorithmByModule(category)
	if !ok {
		return ValidationRun{}, validation("类别 %q 没有对应的代码算法基线", category)
	}
	if algorithmVersion == "" {
		return ValidationRun{}, validation("必须提供 algorithmVersion")
	}
	if algorithmVersion != algorithm.Version {
		return ValidationRun{}, validation("algorithmVersion 必须为 %s 的当前代码算法版本 %s", category, algorithm.Version)
	}
	cases := goldenCases(category)
	if len(cases) == 0 {
		return ValidationRun{}, validation("类别 %q 没有注册的黄金样例", category)
	}

	started := time.Now()
	results, passed, failed := executeGoldenCases(cases)
	durationMs := time.Since(started).Milliseconds()
	status := ValidationPassed
	if failed > 0 {
		status = ValidationFailed
	}
	encoded, err := json.Marshal(results)
	if err != nil {
		return ValidationRun{}, fmt.Errorf("encode validation results: %w", err)
	}
	run := ValidationRun{
		ID: ids.New(), Category: category, AlgorithmVersion: algorithmVersion, Status: status,
		Total: len(results), Passed: passed, Failed: failed, DurationMs: durationMs, Results: results,
		RunBy: actor.UserID, RunByEmail: actor.Email, CreatedAt: Now(),
	}
	err = database.WithTx(ctx, s.db, func(tx *sqlx.Tx) error {
		insert := tx.Rebind(`INSERT INTO validation_runs
			(id, category, algorithm_version, status, total, passed, failed, duration_ms, results_json, run_by, run_by_email, created_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`)
		if _, err := tx.ExecContext(ctx, insert, run.ID, run.Category, run.AlgorithmVersion, run.Status,
			run.Total, run.Passed, run.Failed, run.DurationMs, string(encoded), run.RunBy, run.RunByEmail, run.CreatedAt); err != nil {
			return fmt.Errorf("insert validation run: %w", err)
		}
		return audit.Record(ctx, tx, audit.Entry{
			ActorUserID: actor.UserID, ActorEmail: actor.Email, Action: "validation.run", CreatedAt: run.CreatedAt,
			ResourceType: "validation_run", ResourceID: run.ID, RequestID: actor.RequestID, IP: actor.IP,
			Details: map[string]any{
				"category": run.Category, "algorithmVersion": run.AlgorithmVersion, "status": run.Status,
				"total": run.Total, "passed": run.Passed, "failed": run.Failed, "durationMs": run.DurationMs,
			},
		})
	})
	if err != nil {
		return ValidationRun{}, err
	}
	return run, nil
}

// ListValidationRuns pages the run history, newest first.
func (s *Service) ListValidationRuns(ctx context.Context, category string, limit, offset int) ([]ValidationRun, int, error) {
	category = strings.ToLower(strings.TrimSpace(category))
	where := ""
	args := []any{}
	if category != "" {
		if _, ok := validationCategoryDef(category); !ok {
			return nil, 0, validation("未知的验证类别 %q", category)
		}
		where = " WHERE category = ?"
		args = append(args, category)
	}
	// SQLite stores Go times as RFC3339Nano text, whose variable fractional
	// width does not sort chronologically. Order and page in Go instead.
	query := s.db.Rebind(`SELECT ` + validationRunColumns + ` FROM validation_runs` + where)
	var rows []validationRunRecord
	if err := s.db.SelectContext(ctx, &rows, query, args...); err != nil {
		return nil, 0, fmt.Errorf("list validation runs: %w", err)
	}
	sort.SliceStable(rows, func(i, j int) bool {
		if rows[i].CreatedAt.Equal(rows[j].CreatedAt) {
			return rows[i].ID > rows[j].ID
		}
		return rows[i].CreatedAt.After(rows[j].CreatedAt)
	})
	total := len(rows)
	if limit <= 0 {
		limit = defaultPageLimit
	}
	if offset < 0 {
		offset = 0
	}
	if offset >= total {
		return []ValidationRun{}, total, nil
	}
	end := offset + limit
	if end > total {
		end = total
	}
	items := make([]ValidationRun, 0, end-offset)
	for _, row := range rows[offset:end] {
		item, err := decodeValidationRun(row)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, item)
	}
	return items, total, nil
}

// latestValidationRun loads the newest run for a category, optionally filtered
// by algorithm version. It returns (nil, nil) when no run exists.
func (s *Service) latestValidationRun(ctx context.Context, q database.Querier, category, algorithmVersion string) (*validationRunRecord, error) {
	query := `SELECT ` + validationRunColumns + ` FROM validation_runs WHERE category = ?`
	args := []any{category}
	if algorithmVersion != "" {
		query += ` AND algorithm_version = ?`
		args = append(args, algorithmVersion)
	}
	// SQLite stores Go times as RFC3339Nano text, whose variable fractional
	// width does not sort chronologically; choose the maximum in Go instead.
	query += ` ORDER BY id`
	var rows []validationRunRecord
	if err := q.SelectContext(ctx, &rows, q.Rebind(query), args...); err != nil {
		return nil, fmt.Errorf("load validation runs: %w", err)
	}
	var best *validationRunRecord
	for index := range rows {
		row := rows[index]
		if best == nil || row.CreatedAt.After(best.CreatedAt) ||
			(row.CreatedAt.Equal(best.CreatedAt) && row.ID > best.ID) {
			candidate := row
			best = &candidate
		}
	}
	return best, nil
}

// ---------------------------------------------------------------------------
// Read-only golden suites. Every expected value below comes from the real
// verification vectors in pkg/core/calendar/calendar_test.go,
// docs/r1-golden-samples.md and observed samplecalc output; none are invented.
// ---------------------------------------------------------------------------

type goldenCase struct {
	id   string
	name string
	run  func() (expected, actual map[string]any)
}

func goldenCases(category string) []goldenCase {
	switch category {
	case ModuleCalendar:
		return []goldenCase{
			{id: "C-01", name: "精确民用时间、农历新年与干支", run: calendarCaseC01},
			{id: "C-02", name: "农历闰月往返", run: calendarCaseC02},
			{id: "C-03", name: "2024 立春节气时刻与当地日期", run: calendarCaseC03},
			{id: "C-04", name: "夏令时缺口必须拒绝", run: calendarCaseC04},
			{id: "C-05", name: "夏令时回拨重叠必须拒绝", run: calendarCaseC05},
			{id: "C-06", name: "未知时间不生成 instant 或时柱", run: calendarCaseC06},
			{id: "C-07", name: "历史日期农历与干支", run: calendarCaseC07},
			{id: "C-08", name: "夏令时夏季偏移", run: calendarCaseC08},
			{id: "C-09", name: "冬至规范名称与当地日期", run: calendarCaseC09},
		}
	case ModuleSample:
		return []goldenCase{
			{id: "S-01", name: "value 0 → 7 与输入摘要", run: sampleCase(0, 7, "c3b495f2025c8f4caa2afcd7486c2aa96c3a6e9d77f1e2a256f3aea470471b99")},
			{id: "S-02", name: "value 42 → 133 与输入摘要", run: sampleCase(42, 133, "57a542825768c775f3e7f6d97dffff0d0d072dcd82806e9287f55acdc0d3b0f7")},
			{id: "S-03", name: "value -3 → -2 与输入摘要", run: sampleCase(-3, -2, "a58082e37c2c2ccb67f7867dd833fc32818fde46d6078c98f858be29a21ae4fe")},
		}
	default:
		return nil
	}
}

func executeGoldenCases(cases []goldenCase) ([]ValidationCaseResult, int, int) {
	results := make([]ValidationCaseResult, 0, len(cases))
	passed, failed := 0, 0
	for _, c := range cases {
		expected, actual := runGoldenCase(c)
		differences := compareExpected(expected, actual)
		ok := len(differences) == 0
		result := ValidationCaseResult{
			CaseID: c.id, Name: c.name, Passed: ok, Expected: expected, Actual: actual, Differences: differences,
		}
		if result.Expected == nil {
			result.Expected = map[string]any{}
		}
		if result.Actual == nil {
			result.Actual = map[string]any{}
		}
		if result.Differences == nil {
			result.Differences = []string{}
		}
		results = append(results, result)
		if ok {
			passed++
		} else {
			failed++
		}
	}
	return results, passed, failed
}

func runGoldenCase(c goldenCase) (expected, actual map[string]any) {
	defer func() {
		if recovered := recover(); recovered != nil {
			expected = map[string]any{"noPanic": true}
			actual = map[string]any{"noPanic": false, "error": fmt.Sprintf("panic: %v", recovered)}
		}
	}()
	return c.run()
}

func compareExpected(expected, actual map[string]any) []string {
	differences := make([]string, 0)
	for key, want := range expected {
		got, ok := actual[key]
		if !ok {
			differences = append(differences, fmt.Sprintf("%s：期望 %v，实际缺少该字段", key, want))
			continue
		}
		if !reflect.DeepEqual(want, got) {
			differences = append(differences, fmt.Sprintf("%s：期望 %v，实际 %v", key, want, got))
		}
	}
	sort.Strings(differences)
	return differences
}

func calendarCaseC01() (map[string]any, map[string]any) {
	expected := map[string]any{
		"localTime":                  "08:30:00",
		"utc":                        "2024-02-10T00:30:00Z",
		"offsetSeconds":              28800,
		"dst":                        false,
		"lunarYear":                  2024,
		"lunarMonth":                 1,
		"lunarDay":                   1,
		"lunarLeapMonth":             false,
		"yearPillar":                 "甲辰",
		"monthPillar":                "丙寅",
		"dayPillar":                  "甲辰",
		"hourPillarPresent":          true,
		"provenanceAlgorithmVersion": calcore.AlgorithmVersion,
		"provenanceCalendarLibrary":  calcore.LibraryVersion,
		"provenanceSolarTermZone":    "UTC+08:00",
	}
	actual := map[string]any{}
	result, err := calcore.Convert(calcore.Input{
		CalendarType: calcore.CalendarGregorian, Year: 2024, Month: 2, Day: 10,
		TimeAccuracy: calcore.AccuracyExact, Time: "08:30", Timezone: "Asia/Shanghai",
	})
	if err != nil {
		actual["error"] = err.Error()
		return expected, actual
	}
	actual["localTime"] = result.Input.Time
	if result.Instant != nil {
		actual["utc"] = result.Instant.UTC
		actual["offsetSeconds"] = result.Instant.OffsetSeconds
		actual["dst"] = result.Instant.DST
	} else {
		actual["utc"] = ""
		actual["offsetSeconds"] = 0
		actual["dst"] = false
	}
	actual["lunarYear"] = result.LunarDate.Year
	actual["lunarMonth"] = result.LunarDate.Month
	actual["lunarDay"] = result.LunarDate.Day
	actual["lunarLeapMonth"] = result.LunarDate.IsLeapMonth
	actual["yearPillar"] = result.GanZhi.Year
	actual["monthPillar"] = result.GanZhi.Month
	actual["dayPillar"] = result.GanZhi.Day
	actual["hourPillarPresent"] = result.GanZhi.Time != ""
	actual["provenanceAlgorithmVersion"] = result.Provenance.AlgorithmVersion
	actual["provenanceCalendarLibrary"] = result.Provenance.CalendarLibrary
	actual["provenanceSolarTermZone"] = result.Provenance.SolarTermZone
	return expected, actual
}

func calendarCaseC02() (map[string]any, map[string]any) {
	expected := map[string]any{
		"solarYear": 2023, "solarMonth": 3, "solarDay": 22,
		"lunarYear": 2023, "lunarMonth": 2, "lunarDay": 1, "lunarLeapMonth": true,
		"reverseLunarYear": 2023, "reverseLunarMonth": 2, "reverseLunarDay": 1, "reverseLunarLeapMonth": true,
	}
	actual := map[string]any{}
	forward, err := calcore.Convert(calcore.Input{
		CalendarType: calcore.CalendarLunar, Year: 2023, Month: 2, Day: 1, IsLeapMonth: true,
		TimeAccuracy: calcore.AccuracyExact, Time: "09:15:30", Timezone: "Asia/Shanghai",
	})
	if err != nil {
		actual["error"] = err.Error()
		return expected, actual
	}
	actual["solarYear"] = forward.SolarDate.Year
	actual["solarMonth"] = forward.SolarDate.Month
	actual["solarDay"] = forward.SolarDate.Day
	actual["lunarYear"] = forward.LunarDate.Year
	actual["lunarMonth"] = forward.LunarDate.Month
	actual["lunarDay"] = forward.LunarDate.Day
	actual["lunarLeapMonth"] = forward.LunarDate.IsLeapMonth
	back, err := calcore.Convert(calcore.Input{
		CalendarType: calcore.CalendarGregorian, Year: 2023, Month: 3, Day: 22,
		TimeAccuracy: calcore.AccuracyExact, Time: "09:15", Timezone: "Asia/Shanghai",
	})
	if err != nil {
		actual["error"] = err.Error()
		return expected, actual
	}
	actual["reverseLunarYear"] = back.LunarDate.Year
	actual["reverseLunarMonth"] = back.LunarDate.Month
	actual["reverseLunarDay"] = back.LunarDate.Day
	actual["reverseLunarLeapMonth"] = back.LunarDate.IsLeapMonth
	return expected, actual
}

func calendarCaseC03() (map[string]any, map[string]any) {
	expected := map[string]any{
		"lichunInstantUtc":   "2024-02-04T08:27:07Z",
		"referenceZone":      "UTC+08:00",
		"shanghaiLocalDate":  "2024-02-04",
		"honoluluLocalDate":  "2024-02-03",
		"shanghaiTermOnDate": "立春",
		"honoluluTermOnDate": "立春",
	}
	actual := map[string]any{}
	terms, err := calcore.SolarTerms(2024)
	if err != nil {
		actual["error"] = err.Error()
		return expected, actual
	}
	var lichun *calcore.SolarTerm
	for index := range terms {
		if terms[index].Name == "立春" {
			lichun = &terms[index]
			break
		}
	}
	if lichun == nil {
		actual["error"] = "2024 年节气表中未找到立春"
		return expected, actual
	}
	shanghai, err := time.LoadLocation("Asia/Shanghai")
	if err != nil {
		actual["error"] = err.Error()
		return expected, actual
	}
	honolulu, err := time.LoadLocation("Pacific/Honolulu")
	if err != nil {
		actual["error"] = err.Error()
		return expected, actual
	}
	actual["lichunInstantUtc"] = lichun.InstantUTC.Format(time.RFC3339)
	actual["referenceZone"] = lichun.ReferenceZone
	actual["shanghaiLocalDate"] = lichun.InstantUTC.In(shanghai).Format("2006-01-02")
	actual["honoluluLocalDate"] = lichun.InstantUTC.In(honolulu).Format("2006-01-02")
	shanghaiResult, err := calcore.Convert(calcore.Input{
		CalendarType: calcore.CalendarGregorian, Year: 2024, Month: 2, Day: 4,
		TimeAccuracy: calcore.AccuracyUnknown, Timezone: "Asia/Shanghai",
	})
	if err != nil {
		actual["error"] = err.Error()
		return expected, actual
	}
	if shanghaiResult.SolarTermOnDate != nil {
		actual["shanghaiTermOnDate"] = shanghaiResult.SolarTermOnDate.Name
	} else {
		actual["shanghaiTermOnDate"] = ""
	}
	honoluluResult, err := calcore.Convert(calcore.Input{
		CalendarType: calcore.CalendarGregorian, Year: 2024, Month: 2, Day: 3,
		TimeAccuracy: calcore.AccuracyUnknown, Timezone: "Pacific/Honolulu",
	})
	if err != nil {
		actual["error"] = err.Error()
		return expected, actual
	}
	if honoluluResult.SolarTermOnDate != nil {
		actual["honoluluTermOnDate"] = honoluluResult.SolarTermOnDate.Name
	} else {
		actual["honoluluTermOnDate"] = ""
	}
	return expected, actual
}

func calendarRejectedCase(input calcore.Input, errorContains string) (map[string]any, map[string]any) {
	expected := map[string]any{"rejected": true, "errorContains": errorContains}
	actual := map[string]any{"rejected": false, "errorContains": "", "error": ""}
	if _, err := calcore.Convert(input); err != nil {
		actual["rejected"] = true
		actual["error"] = err.Error()
		if strings.Contains(err.Error(), errorContains) {
			actual["errorContains"] = errorContains
		}
	}
	return expected, actual
}

func calendarCaseC04() (map[string]any, map[string]any) {
	return calendarRejectedCase(calcore.Input{
		CalendarType: calcore.CalendarGregorian, Year: 2024, Month: 3, Day: 10,
		TimeAccuracy: calcore.AccuracyExact, Time: "02:30", Timezone: "America/New_York",
	}, "不存在")
}

func calendarCaseC05() (map[string]any, map[string]any) {
	return calendarRejectedCase(calcore.Input{
		CalendarType: calcore.CalendarGregorian, Year: 2024, Month: 11, Day: 3,
		TimeAccuracy: calcore.AccuracyExact, Time: "01:30", Timezone: "America/New_York",
	}, "两个可能时刻")
}

func calendarCaseC06() (map[string]any, map[string]any) {
	expected := map[string]any{
		"instantGenerated":         false,
		"hourPillarGenerated":      false,
		"hasWarning":               true,
		"warningMentionsNoon":      true,
		"unknownWithClockRejected": true,
	}
	actual := map[string]any{
		"instantGenerated": false, "hourPillarGenerated": false, "hasWarning": false,
		"warningMentionsNoon": false, "unknownWithClockRejected": false,
	}
	result, err := calcore.Convert(calcore.Input{
		CalendarType: calcore.CalendarGregorian, Year: 2024, Month: 2, Day: 4,
		TimeAccuracy: calcore.AccuracyUnknown, Timezone: "Asia/Shanghai",
	})
	if err != nil {
		actual["error"] = err.Error()
	} else {
		actual["instantGenerated"] = result.Instant != nil
		actual["hourPillarGenerated"] = result.GanZhi.Time != ""
		actual["hasWarning"] = len(result.Warnings) > 0
		for _, warning := range result.Warnings {
			if strings.Contains(warning, "12:00") {
				actual["warningMentionsNoon"] = true
				break
			}
		}
	}
	_, clockErr := calcore.Normalize(calcore.Input{
		CalendarType: calcore.CalendarGregorian, Year: 2024, Month: 2, Day: 4,
		TimeAccuracy: calcore.AccuracyUnknown, Time: "12:00", Timezone: "Asia/Shanghai",
	})
	actual["unknownWithClockRejected"] = clockErr != nil
	return expected, actual
}

func calendarCaseC07() (map[string]any, map[string]any) {
	expected := map[string]any{
		"lunarYear": 1986, "lunarMonth": 4, "lunarDay": 21, "lunarLeapMonth": false,
		"yearPillar": "丙寅", "dayPillar": "癸酉",
	}
	actual := map[string]any{}
	result, err := calcore.Convert(calcore.Input{
		CalendarType: calcore.CalendarGregorian, Year: 1986, Month: 5, Day: 29,
		TimeAccuracy: calcore.AccuracyExact, Time: "00:00", Timezone: "Asia/Shanghai",
	})
	if err != nil {
		actual["error"] = err.Error()
		return expected, actual
	}
	actual["lunarYear"] = result.LunarDate.Year
	actual["lunarMonth"] = result.LunarDate.Month
	actual["lunarDay"] = result.LunarDate.Day
	actual["lunarLeapMonth"] = result.LunarDate.IsLeapMonth
	actual["yearPillar"] = result.GanZhi.Year
	actual["dayPillar"] = result.GanZhi.Day
	return expected, actual
}

func calendarCaseC08() (map[string]any, map[string]any) {
	expected := map[string]any{
		"utc": "2024-07-01T16:00:00Z", "offsetSeconds": -14400, "dst": true,
	}
	actual := map[string]any{}
	result, err := calcore.Convert(calcore.Input{
		CalendarType: calcore.CalendarGregorian, Year: 2024, Month: 7, Day: 1,
		TimeAccuracy: calcore.AccuracyExact, Time: "12:00", Timezone: "America/New_York",
	})
	if err != nil {
		actual["error"] = err.Error()
		return expected, actual
	}
	if result.Instant == nil {
		actual["error"] = "未生成 instant"
		return expected, actual
	}
	actual["utc"] = result.Instant.UTC
	actual["offsetSeconds"] = result.Instant.OffsetSeconds
	actual["dst"] = result.Instant.DST
	return expected, actual
}

func calendarCaseC09() (map[string]any, map[string]any) {
	expected := map[string]any{
		"winterSolsticeUtc":     "2024-12-21T09:20:35Z",
		"shanghaiTerm":          "冬至",
		"shanghaiLocalDateTime": "2024-12-21T17:20:35+08:00",
		"honoluluTerm":          "冬至",
		"honoluluLocalDateTime": "2024-12-20T23:20:35-10:00",
	}
	actual := map[string]any{}
	terms, err := calcore.SolarTerms(2024)
	if err != nil {
		actual["error"] = err.Error()
		return expected, actual
	}
	for _, term := range terms {
		if term.Name == "冬至" {
			actual["winterSolsticeUtc"] = term.InstantUTC.Format(time.RFC3339)
		}
	}
	shanghai, err := calcore.Convert(calcore.Input{
		CalendarType: calcore.CalendarGregorian, Year: 2024, Month: 12, Day: 21,
		TimeAccuracy: calcore.AccuracyUnknown, Timezone: "Asia/Shanghai",
	})
	if err != nil {
		actual["shanghaiError"] = err.Error()
	} else if shanghai.SolarTermOnDate != nil {
		actual["shanghaiTerm"] = shanghai.SolarTermOnDate.Name
		actual["shanghaiLocalDateTime"] = shanghai.SolarTermOnDate.LocalDateTime
	}
	honolulu, err := calcore.Convert(calcore.Input{
		CalendarType: calcore.CalendarGregorian, Year: 2024, Month: 12, Day: 20,
		TimeAccuracy: calcore.AccuracyUnknown, Timezone: "Pacific/Honolulu",
	})
	if err != nil {
		actual["honoluluError"] = err.Error()
	} else if honolulu.SolarTermOnDate != nil {
		actual["honoluluTerm"] = honolulu.SolarTermOnDate.Name
		actual["honoluluLocalDateTime"] = honolulu.SolarTermOnDate.LocalDateTime
	}
	return expected, actual
}

// sampleCase builds a golden case for one samplecalc vector. The expected
// SHA-256 digest is the hash of the canonical JSON input
// {"value":<value>,"note":""} observed from samplecalc.Compute.
func sampleCase(value, want int, wantDigest string) func() (map[string]any, map[string]any) {
	return func() (map[string]any, map[string]any) {
		expected := map[string]any{
			"result":                      want,
			"formula":                     samplecalc.Formula,
			"algorithmVersion":            samplecalc.AlgorithmVersion,
			"ruleVersion":                 samplecalc.RuleVersion,
			"inputDigest":                 wantDigest,
			"digestHexLength":             64,
			"deterministic":               true,
			"algorithmVersionMatchesCode": true,
		}
		actual := map[string]any{}
		first, err := samplecalc.Compute(samplecalc.Input{Value: value})
		if err != nil {
			actual["error"] = err.Error()
			return expected, actual
		}
		second, err := samplecalc.Compute(samplecalc.Input{Value: value})
		if err != nil {
			actual["error"] = err.Error()
			return expected, actual
		}
		actual["result"] = first.Result
		actual["formula"] = first.Formula
		actual["algorithmVersion"] = first.AlgorithmVersion
		actual["ruleVersion"] = first.RuleVersion
		actual["inputDigest"] = first.InputDigest
		actual["digestHexLength"] = len(first.InputDigest)
		actual["deterministic"] = first == second
		actual["algorithmVersionMatchesCode"] = first.AlgorithmVersion == samplecalc.AlgorithmVersion
		return expected, actual
	}
}
