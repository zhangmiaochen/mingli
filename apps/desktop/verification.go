package main

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"mingli.local/platform/pkg/core/calendar"
	"mingli.local/platform/pkg/core/samplecalc"
)

const (
	VerificationCategoryCalendar = "calendar"
	VerificationCategorySample   = "sample"

	DefaultVerificationRunLimit = 10
	MaxVerificationRunLimit     = 50
)

// VerificationItem is one golden case result. Expected values come from the
// root module's calendar tests and docs/r1-golden-samples.md; nothing is
// invented at runtime.
type VerificationItem struct {
	ID       string `json:"id"`
	Category string `json:"category"`
	Name     string `json:"name"`
	Passed   bool   `json:"passed"`
	Expected string `json:"expected"`
	Actual   string `json:"actual"`
}

// VerificationRun is a persisted offline verification record.
type VerificationRun struct {
	ID                     string             `json:"id"`
	RunAt                  string             `json:"runAt"`
	Passed                 bool               `json:"passed"`
	Total                  int                `json:"total"`
	PassedCount            int                `json:"passedCount"`
	FailedCount            int                `json:"failedCount"`
	AppVersion             string             `json:"appVersion"`
	SchemaVersion          string             `json:"schemaVersion"`
	AlgorithmVersion       string             `json:"algorithmVersion"`
	RuleVersion            string             `json:"ruleVersion"`
	SampleAlgorithmVersion string             `json:"sampleAlgorithmVersion"`
	SampleRuleVersion      string             `json:"sampleRuleVersion"`
	Items                  []VerificationItem `json:"items"`
}

type goldenCase struct {
	id       string
	category string
	name     string
	expected string
	run      func() (actual string, passed bool)
}

func formatLunar(date calendar.LunarDate) string {
	leap := ""
	if date.IsLeapMonth {
		leap = "闰"
	}
	return fmt.Sprintf("%d 年%s%d 月 %d 日", date.Year, leap, date.Month, date.Day)
}

func describeActualError(err error) string {
	if err == nil {
		return "未返回错误"
	}
	return "已拒绝：" + err.Error()
}

// instantState keeps the verification summary unambiguous: "未生成 instant"
// means the core intentionally produced no instant (uncertain time).
func instantState(instant *calendar.Instant) string {
	if instant == nil {
		return "未生成 instant"
	}
	return "已生成 instant"
}

// goldenCases is the complete built-in offline verification suite. It uses
// only the shared Go core (pkg/core/calendar, pkg/core/samplecalc) and never
// opens a socket.
func goldenCases() []goldenCase {
	return []goldenCase{
		{
			id: "calendar-c01-solar-lunar-instant", category: VerificationCategoryCalendar,
			name:     "C-01 精确民用时间与农历新年",
			expected: "UTC 2024-02-10T00:30:00Z；农历 2024 年正月初一（非闰）；年柱甲辰、月柱丙寅、日柱甲辰、时柱非空；偏移 +28800 秒、非 DST；无警告",
			run: func() (string, bool) {
				result, err := calendar.Convert(calendar.Input{
					CalendarType: calendar.CalendarGregorian, Year: 2024, Month: 2, Day: 10,
					TimeAccuracy: calendar.AccuracyExact, Time: "08:30", Timezone: "Asia/Shanghai",
				})
				if err != nil {
					return describeActualError(err), false
				}
				ok := result.LunarDate.Year == 2024 && result.LunarDate.Month == 1 && result.LunarDate.Day == 1 && !result.LunarDate.IsLeapMonth &&
					result.Input.Time == "08:30:00" &&
					result.Instant != nil && result.Instant.UTC == "2024-02-10T00:30:00Z" &&
					result.Instant.OffsetSeconds == 28800 && !result.Instant.DST &&
					result.GanZhi.Year == "甲辰" && result.GanZhi.Month == "丙寅" && result.GanZhi.Day == "甲辰" && result.GanZhi.Time != "" &&
					result.Provenance.CalendarLibrary == calendar.LibraryVersion && result.Provenance.SolarTermZone == "UTC+08:00" &&
					len(result.Warnings) == 0
				utc := "（未生成 instant）"
				if result.Instant != nil {
					utc = result.Instant.UTC
				}
				actual := fmt.Sprintf("UTC %s；农历 %s（%s）；年柱%s/月柱%s/日柱%s/时柱%s；警告 %d 条",
					utc, formatLunar(result.LunarDate), map[bool]string{true: "闰月", false: "非闰"}[result.LunarDate.IsLeapMonth],
					result.GanZhi.Year, result.GanZhi.Month, result.GanZhi.Day, result.GanZhi.Time, len(result.Warnings))
				return actual, ok
			},
		},
		{
			id: "calendar-c02-leap-month-roundtrip", category: VerificationCategoryCalendar,
			name:     "C-02 闰月往返",
			expected: "农历 2023 年闰二月一日 09:15:30 → 公历 2023-03-22；反向公历 2023-03-22 09:15 → 农历仍为 2023 年闰二月一日",
			run: func() (string, bool) {
				forward, err := calendar.Convert(calendar.Input{
					CalendarType: calendar.CalendarLunar, Year: 2023, Month: 2, Day: 1, IsLeapMonth: true,
					TimeAccuracy: calendar.AccuracyExact, Time: "09:15:30", Timezone: "Asia/Shanghai",
				})
				if err != nil {
					return describeActualError(err), false
				}
				back, err := calendar.Convert(calendar.Input{
					CalendarType: calendar.CalendarGregorian, Year: 2023, Month: 3, Day: 22,
					TimeAccuracy: calendar.AccuracyExact, Time: "09:15", Timezone: "Asia/Shanghai",
				})
				if err != nil {
					return describeActualError(err), false
				}
				ok := forward.SolarDate == calendar.Date{Year: 2023, Month: 3, Day: 22} &&
					forward.LunarDate.IsLeapMonth && forward.LunarDate.Month == 2 && forward.LunarDate.Day == 1 &&
					back.LunarDate.IsLeapMonth && back.LunarDate.Month == 2 && back.LunarDate.Day == 1 &&
					back.Input.Time == "09:15:00"
				actual := fmt.Sprintf("公历 %04d-%02d-%02d；农历 %s；反向公历 2023-03-22 09:15 → 农历 %s",
					forward.SolarDate.Year, forward.SolarDate.Month, forward.SolarDate.Day,
					formatLunar(forward.LunarDate), formatLunar(back.LunarDate))
				return actual, ok
			},
		},
		{
			id: "calendar-c03-lichun-instant", category: VerificationCategoryCalendar,
			name:     "C-03 2024 年立春 UTC 瞬间",
			expected: "24 个节气；立春 UTC 为 2024-02-04T08:27:07Z（沿用根模块测试的 ±2 分钟容差）",
			run: func() (string, bool) {
				terms, err := calendar.SolarTerms(2024)
				if err != nil {
					return describeActualError(err), false
				}
				var lichun *calendar.SolarTerm
				for i := range terms {
					if terms[i].Name == "立春" {
						lichun = &terms[i]
						break
					}
				}
				if lichun == nil {
					return fmt.Sprintf("节气 %d 个，未找到立春", len(terms)), false
				}
				want := time.Date(2024, 2, 4, 8, 27, 7, 0, time.UTC)
				diff := lichun.InstantUTC.Sub(want)
				if diff < 0 {
					diff = -diff
				}
				ok := len(terms) == 24 && diff <= 2*time.Minute
				return fmt.Sprintf("节气 %d 个；立春 UTC %s；与 2024-02-04T08:27:07Z 相差 %s",
					len(terms), lichun.InstantUTC.UTC().Format(time.RFC3339), diff.Truncate(time.Second)), ok
			},
		},
		{
			id: "calendar-c03-lichun-local-date", category: VerificationCategoryCalendar,
			name:     "C-03 节气按用户时区当地日期命中",
			expected: "2024-02-04 Asia/Shanghai 命中立春；2024-02-03 Pacific/Honolulu 命中立春且当地日期为 2024-02-03",
			run: func() (string, bool) {
				shanghai, err := calendar.Convert(calendar.Input{
					CalendarType: calendar.CalendarGregorian, Year: 2024, Month: 2, Day: 4,
					TimeAccuracy: calendar.AccuracyUnknown, Timezone: "Asia/Shanghai",
				})
				if err != nil {
					return describeActualError(err), false
				}
				honolulu, err := calendar.Convert(calendar.Input{
					CalendarType: calendar.CalendarGregorian, Year: 2024, Month: 2, Day: 3,
					TimeAccuracy: calendar.AccuracyUnknown, Timezone: "Pacific/Honolulu",
				})
				if err != nil {
					return describeActualError(err), false
				}
				ok := shanghai.SolarTermOnDate != nil && shanghai.SolarTermOnDate.Name == "立春" &&
					honolulu.SolarTermOnDate != nil && honolulu.SolarTermOnDate.Name == "立春" &&
					strings.HasPrefix(honolulu.SolarTermOnDate.LocalDateTime, "2024-02-03")
				shanghaiTerm, honoluluTerm := "未命中", "未命中"
				if shanghai.SolarTermOnDate != nil {
					shanghaiTerm = shanghai.SolarTermOnDate.Name + "（" + shanghai.SolarTermOnDate.LocalDateTime + "）"
				}
				if honolulu.SolarTermOnDate != nil {
					honoluluTerm = honolulu.SolarTermOnDate.Name + "（" + honolulu.SolarTermOnDate.LocalDateTime + "）"
				}
				return fmt.Sprintf("上海 2024-02-04：%s；檀香山 2024-02-03：%s", shanghaiTerm, honoluluTerm), ok
			},
		},
		{
			id: "calendar-c04-dst-gap", category: VerificationCategoryCalendar,
			name:     "C-04 夏令时缺口拒绝",
			expected: "2024-03-10 02:30 America/New_York 精确时间被拒绝，错误说明当地时间不存在",
			run: func() (string, bool) {
				_, err := calendar.Convert(calendar.Input{
					CalendarType: calendar.CalendarGregorian, Year: 2024, Month: 3, Day: 10,
					TimeAccuracy: calendar.AccuracyExact, Time: "02:30", Timezone: "America/New_York",
				})
				actual := describeActualError(err)
				return actual, err != nil && strings.Contains(err.Error(), "不存在")
			},
		},
		{
			id: "calendar-c04-dst-overlap", category: VerificationCategoryCalendar,
			name:     "C-04 夏令时回拨重叠拒绝",
			expected: "2024-11-03 01:30 America/New_York 精确时间被拒绝，错误说明存在两个可能时刻",
			run: func() (string, bool) {
				_, err := calendar.Convert(calendar.Input{
					CalendarType: calendar.CalendarGregorian, Year: 2024, Month: 11, Day: 3,
					TimeAccuracy: calendar.AccuracyExact, Time: "01:30", Timezone: "America/New_York",
				})
				actual := describeActualError(err)
				return actual, err != nil && strings.Contains(err.Error(), "两个可能时刻")
			},
		},
		{
			id: "calendar-c04-dst-summer-offset", category: VerificationCategoryCalendar,
			name:     "C-04 夏令时夏季偏移",
			expected: "2024-07-01 12:00 America/New_York → UTC 2024-07-01T16:00:00Z，偏移 -14400 秒，DST 为真",
			run: func() (string, bool) {
				result, err := calendar.Convert(calendar.Input{
					CalendarType: calendar.CalendarGregorian, Year: 2024, Month: 7, Day: 1,
					TimeAccuracy: calendar.AccuracyExact, Time: "12:00", Timezone: "America/New_York",
				})
				if err != nil {
					return describeActualError(err), false
				}
				if result.Instant == nil {
					return "未生成 instant", false
				}
				ok := result.Instant.UTC == "2024-07-01T16:00:00Z" && result.Instant.OffsetSeconds == -4*3600 && result.Instant.DST
				return fmt.Sprintf("UTC %s；偏移 %d 秒；DST=%t", result.Instant.UTC, result.Instant.OffsetSeconds, result.Instant.DST), ok
			},
		},
		{
			id: "calendar-c05-unknown-time", category: VerificationCategoryCalendar,
			name:     "C-05 未知时间不生成 instant/时柱",
			expected: "2024-02-04 unknown Asia/Shanghai：不生成 instant 与时柱，警告提到不得使用 12:00；unknown 同时给 12:00 被拒绝",
			run: func() (string, bool) {
				result, err := calendar.Convert(calendar.Input{
					CalendarType: calendar.CalendarGregorian, Year: 2024, Month: 2, Day: 4,
					TimeAccuracy: calendar.AccuracyUnknown, Timezone: "Asia/Shanghai",
				})
				if err != nil {
					return describeActualError(err), false
				}
				_, rejectErr := calendar.Normalize(calendar.Input{
					CalendarType: calendar.CalendarGregorian, Year: 2024, Month: 2, Day: 4,
					TimeAccuracy: calendar.AccuracyUnknown, Time: "12:00", Timezone: "Asia/Shanghai",
				})
				warn := ""
				if len(result.Warnings) > 0 {
					warn = result.Warnings[0]
				}
				ok := result.Instant == nil && result.GanZhi.Time == "" && strings.Contains(warn, "12:00") && rejectErr != nil
				return fmt.Sprintf("%s；时柱=%q；警告=%q；unknown+12:00 %s", instantState(result.Instant), result.GanZhi.Time, warn, describeActualError(rejectErr)), ok
			},
		},
		{
			id: "calendar-c05-approximate-range-shichen", category: VerificationCategoryCalendar,
			name:     "C-05 约数/范围/仅时辰保持不确定",
			expected: "approximate、range、shichen 均不生成 instant 与时柱；range 保留 08:00:00–10:00:00；shichen 保留“申”",
			run: func() (string, bool) {
				approx, err := calendar.Convert(calendar.Input{
					CalendarType: calendar.CalendarGregorian, Year: 2024, Month: 2, Day: 4,
					TimeAccuracy: calendar.AccuracyApproximate, Time: "12:00", Timezone: "Asia/Shanghai",
				})
				if err != nil {
					return describeActualError(err), false
				}
				timeRange, err := calendar.Convert(calendar.Input{
					CalendarType: calendar.CalendarGregorian, Year: 2024, Month: 2, Day: 4,
					TimeAccuracy: calendar.AccuracyRange, RangeStart: "08:00", RangeEnd: "10:00", Timezone: "Asia/Shanghai",
				})
				if err != nil {
					return describeActualError(err), false
				}
				shichen, err := calendar.Convert(calendar.Input{
					CalendarType: calendar.CalendarGregorian, Year: 2024, Month: 2, Day: 4,
					TimeAccuracy: calendar.AccuracyShichen, Shichen: "申", Timezone: "Asia/Shanghai",
				})
				if err != nil {
					return describeActualError(err), false
				}
				ok := approx.Instant == nil && approx.GanZhi.Time == "" && len(approx.Warnings) > 0 &&
					timeRange.Instant == nil && timeRange.GanZhi.Time == "" &&
					timeRange.Input.RangeStart == "08:00:00" && timeRange.Input.RangeEnd == "10:00:00" &&
					shichen.Instant == nil && shichen.GanZhi.Time == "" && shichen.Input.Shichen == "申" && len(shichen.Warnings) > 0
				return fmt.Sprintf("approximate %s；range %s–%s %s；shichen=%s %s",
					instantState(approx.Instant), timeRange.Input.RangeStart, timeRange.Input.RangeEnd,
					instantState(timeRange.Instant), shichen.Input.Shichen, instantState(shichen.Instant)), ok
			},
		},
		{
			id: "calendar-c06-historical-date", category: VerificationCategoryCalendar,
			name:     "C-06 历史日期",
			expected: "1986-05-29 00:00 Asia/Shanghai → 农历 1986 年四月廿一（非闰）；年柱丙寅、日柱癸酉",
			run: func() (string, bool) {
				result, err := calendar.Convert(calendar.Input{
					CalendarType: calendar.CalendarGregorian, Year: 1986, Month: 5, Day: 29,
					TimeAccuracy: calendar.AccuracyExact, Time: "00:00", Timezone: "Asia/Shanghai",
				})
				if err != nil {
					return describeActualError(err), false
				}
				ok := result.LunarDate.Year == 1986 && result.LunarDate.Month == 4 && result.LunarDate.Day == 21 && !result.LunarDate.IsLeapMonth &&
					result.GanZhi.Year == "丙寅" && result.GanZhi.Day == "癸酉"
				return fmt.Sprintf("农历 %s（非闰=%t）；年柱%s、日柱%s", formatLunar(result.LunarDate), !result.LunarDate.IsLeapMonth, result.GanZhi.Year, result.GanZhi.Day), ok
			},
		},
		{
			id: "calendar-invalid-leap-month", category: VerificationCategoryCalendar,
			name:     "C-07 无效闰月被拒绝",
			expected: "农历 2023 年闰三月一日 unknown 被拒绝，错误说明闰月无效",
			run: func() (string, bool) {
				_, err := calendar.Convert(calendar.Input{
					CalendarType: calendar.CalendarLunar, Year: 2023, Month: 3, Day: 1, IsLeapMonth: true,
					TimeAccuracy: calendar.AccuracyUnknown, Timezone: "Asia/Shanghai",
				})
				actual := describeActualError(err)
				return actual, err != nil && strings.Contains(err.Error(), "闰月")
			},
		},
		{
			id: "sample-formula-vectors", category: VerificationCategorySample,
			name:     "S-01 工程验证样例（非命理业务）",
			expected: "result = value * 3 + 7：0→7、42→133、-3→-2；公式/版本/64 位 SHA-256 输入摘要正确且重复计算一致",
			run: func() (string, bool) {
				vectors := []struct {
					value int
					note  string
					want  int
				}{
					{value: 0, note: "", want: 7},
					{value: 42, note: "任意合法备注", want: 133},
					{value: -3, note: "任意合法备注", want: -2},
				}
				ok := true
				parts := make([]string, 0, len(vectors))
				for _, vector := range vectors {
					input := samplecalc.Input{Value: vector.value, Note: vector.note}
					output, err := samplecalc.Compute(input)
					if err != nil {
						return describeActualError(err), false
					}
					again, err := samplecalc.Compute(input)
					if err != nil {
						return describeActualError(err), false
					}
					digest, decodeErr := hex.DecodeString(output.InputDigest)
					validDigest := decodeErr == nil && len(digest) == 32
					ok = ok && output.Result == vector.want && output.Formula == samplecalc.Formula &&
						output.AlgorithmVersion == samplecalc.AlgorithmVersion && output.RuleVersion == samplecalc.RuleVersion &&
						validDigest && output.InputDigest == again.InputDigest
					parts = append(parts, fmt.Sprintf("%d→%d", vector.value, output.Result))
				}
				return fmt.Sprintf("%s；公式=%s；算法=%s；规则=%s；摘要 64 位且重复一致=%t",
					strings.Join(parts, "、"), samplecalc.Formula, samplecalc.AlgorithmVersion, samplecalc.RuleVersion, ok), ok
			},
		},
	}
}

// RunOfflineVerification executes the built-in golden suite and persists the
// run. It never touches the network and accepts no external scripts.
func (s *Store) RunOfflineVerification(ctx context.Context) (VerificationRun, error) {
	cases := goldenCases()
	items := make([]VerificationItem, 0, len(cases))
	passedCount := 0
	for _, c := range cases {
		actual, passed := c.run()
		if passed {
			passedCount++
		}
		items = append(items, VerificationItem{
			ID: c.id, Category: c.category, Name: c.name, Passed: passed, Expected: c.expected, Actual: actual,
		})
	}
	total := len(items)
	failedCount := total - passedCount
	runID, err := newRecordID()
	if err != nil {
		return VerificationRun{}, err
	}
	itemsJSON, err := json.Marshal(items)
	if err != nil {
		return VerificationRun{}, fmt.Errorf("序列化离线验证结果失败: %w", err)
	}
	run := VerificationRun{
		ID:                     runID,
		RunAt:                  s.timestamp(),
		Passed:                 failedCount == 0,
		Total:                  total,
		PassedCount:            passedCount,
		FailedCount:            failedCount,
		AppVersion:             AppVersion,
		SchemaVersion:          SchemaVersion,
		AlgorithmVersion:       calendar.AlgorithmVersion,
		RuleVersion:            calendar.RuleVersion,
		SampleAlgorithmVersion: samplecalc.AlgorithmVersion,
		SampleRuleVersion:      samplecalc.RuleVersion,
		Items:                  items,
	}
	if _, err := s.db.ExecContext(ctx,
		`INSERT INTO local_verification_runs(
			id, run_at, passed, total, passed_count, failed_count,
			app_version, schema_version, algorithm_version, rule_version, items_json
		) VALUES(?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		run.ID, run.RunAt, boolToInt(run.Passed), run.Total, run.PassedCount, run.FailedCount,
		run.AppVersion, run.SchemaVersion, run.AlgorithmVersion, run.RuleVersion, string(itemsJSON),
	); err != nil {
		return VerificationRun{}, fmt.Errorf("保存离线验证记录失败: %w", err)
	}
	return run, nil
}

func boolToInt(value bool) int {
	if value {
		return 1
	}
	return 0
}

// ListVerificationRuns returns persisted runs newest first.
func (s *Store) ListVerificationRuns(ctx context.Context, limit int) ([]VerificationRun, error) {
	if limit <= 0 {
		limit = DefaultVerificationRunLimit
	}
	if limit > MaxVerificationRunLimit {
		limit = MaxVerificationRunLimit
	}
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, run_at, passed, total, passed_count, failed_count,
		        app_version, schema_version, algorithm_version, rule_version, items_json
		 FROM local_verification_runs ORDER BY run_at DESC, rowid DESC LIMIT ?`, limit)
	if err != nil {
		return nil, fmt.Errorf("查询离线验证记录失败: %w", err)
	}
	defer rows.Close()
	runs := make([]VerificationRun, 0, limit)
	for rows.Next() {
		var run VerificationRun
		var passed int
		var itemsJSON string
		if err := rows.Scan(
			&run.ID, &run.RunAt, &passed, &run.Total, &run.PassedCount, &run.FailedCount,
			&run.AppVersion, &run.SchemaVersion, &run.AlgorithmVersion, &run.RuleVersion, &itemsJSON,
		); err != nil {
			return nil, fmt.Errorf("读取离线验证记录失败: %w", err)
		}
		run.Passed = passed == 1
		run.SampleAlgorithmVersion = samplecalc.AlgorithmVersion
		run.SampleRuleVersion = samplecalc.RuleVersion
		if err := json.Unmarshal([]byte(itemsJSON), &run.Items); err != nil {
			return nil, fmt.Errorf("解析离线验证记录失败: %w", err)
		}
		if run.Items == nil {
			run.Items = []VerificationItem{}
		}
		runs = append(runs, run)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("遍历离线验证记录失败: %w", err)
	}
	return runs, nil
}
