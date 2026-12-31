package bazi

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	lunar "github.com/6tail/lunar-go/calendar"
)

func mustCalculate(t *testing.T, input Input) Result {
	t.Helper()
	result, err := Calculate(input)
	if err != nil {
		t.Fatalf("Calculate(%+v): %v", input, err)
	}
	return result
}

func longitude(value float64) *float64 { return &value }

func relationKinds(result Result) map[string]int {
	kinds := make(map[string]int)
	for _, relation := range result.Chart.Relations {
		kinds[relation.Kind]++
	}
	return kinds
}

func hasRelation(result Result, kind, descriptionPart string) bool {
	for _, relation := range result.Chart.Relations {
		if relation.Kind == kind && strings.Contains(relation.Description, descriptionPart) {
			return true
		}
	}
	return false
}

func TestPreviewProfileDefaultsAreExplicit(t *testing.T) {
	profile := PreviewProfile()
	if profile.ID != ProfileID || profile.Status != "preview" || profile.RuleVersion != RuleVersion {
		t.Fatalf("unexpected profile: %+v", profile)
	}
	if profile.DefaultZiHourMode != "A" || profile.DefaultTimeBasis != "civil" {
		t.Fatalf("unexpected defaults: mode=%q basis=%q", profile.DefaultZiHourMode, profile.DefaultTimeBasis)
	}
	if !strings.Contains(profile.Notice, "未经领域审核") || !strings.Contains(profile.Notice, "不判断旺衰") {
		t.Fatalf("profile notice must state preview limits: %q", profile.Notice)
	}
}

func TestLateZiModesAABC(t *testing.T) {
	cases := []struct {
		mode       string
		day        string
		timePillar string
		dayMaster  string
	}{
		{"A", "辛丑", "戊子", "辛"},
		{"B", "庚子", "丙子", "庚"},
		{"C", "庚子", "戊子", "庚"},
	}
	for _, tc := range cases {
		t.Run("mode "+tc.mode, func(t *testing.T) {
			result := mustCalculate(t, Input{
				Date: "1988-02-15", Time: "23:30", Timezone: "Asia/Shanghai", ZiHourMode: tc.mode,
			})
			if got := result.Chart.Year.GanZhi; got != "戊辰" {
				t.Fatalf("year = %q", got)
			}
			if got := result.Chart.Month.GanZhi; got != "甲寅" {
				t.Fatalf("month = %q", got)
			}
			if got := result.Chart.Day.GanZhi; got != tc.day {
				t.Fatalf("day = %q, want %q", got, tc.day)
			}
			if got := result.Chart.Time.GanZhi; got != tc.timePillar {
				t.Fatalf("time = %q, want %q", got, tc.timePillar)
			}
			if got := result.Chart.DayMaster.Gan; got != tc.dayMaster {
				t.Fatalf("day master = %q, want %q", got, tc.dayMaster)
			}
			if result.Input.ZiHourMode != tc.mode || result.Time.ZiHourMode != tc.mode {
				t.Fatalf("mode not echoed: input=%q time=%q", result.Input.ZiHourMode, result.Time.ZiHourMode)
			}
		})
	}
}

func TestYearMonthBoundariesUseAbsoluteTermInstants(t *testing.T) {
	before := mustCalculate(t, Input{Date: "2024-02-04", Time: "16:27:06", Timezone: "Asia/Shanghai"})
	if before.Chart.Year.GanZhi != "癸卯" || before.Chart.Month.GanZhi != "乙丑" {
		t.Fatalf("before Lichun = %s %s", before.Chart.Year.GanZhi, before.Chart.Month.GanZhi)
	}
	if before.Time.YearBoundaryTerm.Name != "立春" || before.Time.YearBoundaryTerm.InstantUTC != "2023-02-04T02:42:33Z" {
		t.Fatalf("before year boundary term = %+v", before.Time.YearBoundaryTerm)
	}
	if before.Time.MonthBoundaryTerm.Name != "小寒" || before.Time.MonthBoundaryTerm.InstantUTC != "2024-01-05T20:49:22Z" {
		t.Fatalf("before month boundary term = %+v", before.Time.MonthBoundaryTerm)
	}

	at := mustCalculate(t, Input{Date: "2024-02-04", Time: "16:27:07", Timezone: "Asia/Shanghai"})
	if at.Chart.Year.GanZhi != "甲辰" || at.Chart.Month.GanZhi != "丙寅" {
		t.Fatalf("at Lichun = %s %s", at.Chart.Year.GanZhi, at.Chart.Month.GanZhi)
	}
	if at.Time.YearBoundaryTerm.InstantUTC != "2024-02-04T08:27:07Z" || at.Time.MonthBoundaryTerm.Name != "立春" {
		t.Fatalf("at year/month boundary term = %+v / %+v", at.Time.YearBoundaryTerm, at.Time.MonthBoundaryTerm)
	}

	jieBefore := mustCalculate(t, Input{Date: "2024-03-05", Time: "10:22:44", Timezone: "Asia/Shanghai"})
	if jieBefore.Chart.Year.GanZhi != "甲辰" || jieBefore.Chart.Month.GanZhi != "丙寅" {
		t.Fatalf("before Jingzhe = %s %s", jieBefore.Chart.Year.GanZhi, jieBefore.Chart.Month.GanZhi)
	}
	jieAt := mustCalculate(t, Input{Date: "2024-03-05", Time: "10:22:45", Timezone: "Asia/Shanghai"})
	if jieAt.Chart.Year.GanZhi != "甲辰" || jieAt.Chart.Month.GanZhi != "丁卯" {
		t.Fatalf("at Jingzhe = %s %s", jieAt.Chart.Year.GanZhi, jieAt.Chart.Month.GanZhi)
	}
}

func TestTimezoneAwareYearMonthBoundary(t *testing.T) {
	before := mustCalculate(t, Input{Date: "2024-02-03", Time: "22:00", Timezone: "Pacific/Honolulu"})
	if before.Chart.Year.GanZhi != "癸卯" || before.Chart.Month.GanZhi != "乙丑" {
		t.Fatalf("Honolulu before Lichun = %s %s", before.Chart.Year.GanZhi, before.Chart.Month.GanZhi)
	}
	if before.Time.UTCInstant != "2024-02-04T08:00:00Z" || before.Time.OffsetSeconds != -36000 {
		t.Fatalf("Honolulu instant = %+v", before.Time)
	}

	after := mustCalculate(t, Input{Date: "2024-02-03", Time: "22:30", Timezone: "Pacific/Honolulu"})
	if after.Chart.Year.GanZhi != "甲辰" || after.Chart.Month.GanZhi != "丙寅" {
		t.Fatalf("Honolulu after Lichun = %s %s", after.Chart.Year.GanZhi, after.Chart.Month.GanZhi)
	}
}

func TestTrueSolarTimeDoesNotMoveYearMonthBoundary(t *testing.T) {
	// At 135E in Asia/Shanghai the corrected clock reads after the civil
	// Lichun clock time, but the birth instant is still before Lichun.
	civil := mustCalculate(t, Input{
		Date: "2024-02-04", Time: "16:20", Timezone: "Asia/Shanghai", Longitude: longitude(135),
	})
	if civil.Chart.Year.GanZhi != "癸卯" || civil.Chart.Month.GanZhi != "乙丑" {
		t.Fatalf("civil = %s %s", civil.Chart.Year.GanZhi, civil.Chart.Month.GanZhi)
	}

	solar := mustCalculate(t, Input{
		Date: "2024-02-04", Time: "16:20", Timezone: "Asia/Shanghai", Longitude: longitude(135), TimeBasis: "true_solar",
	})
	if solar.Time.BoundaryClock != "2024-02-04 17:06:24" || solar.Time.CorrectionSeconds != 2784 || solar.Time.EquationOfTimeSeconds != -816 {
		t.Fatalf("true solar clock = %+v", solar.Time)
	}
	if solar.Chart.Year.GanZhi != "癸卯" || solar.Chart.Month.GanZhi != "乙丑" {
		t.Fatalf("true solar moved year/month boundary: %s %s", solar.Chart.Year.GanZhi, solar.Chart.Month.GanZhi)
	}

	// Far-west longitude makes the day/hour boundary clock earlier, changing
	// the day and hour pillars while year/month still follow absolute terms.
	urumqiCivil := mustCalculate(t, Input{
		Date: "2024-02-03", Time: "23:30", Timezone: "Asia/Shanghai", Longitude: longitude(87.62),
	})
	urumqiSolar := mustCalculate(t, Input{
		Date: "2024-02-03", Time: "23:30", Timezone: "Asia/Shanghai", Longitude: longitude(87.62), TimeBasis: "true_solar",
	})
	if urumqiCivil.Chart.Day.GanZhi != "戊戌" || urumqiCivil.Chart.Time.GanZhi != "壬子" {
		t.Fatalf("civil Urumqi = %s %s", urumqiCivil.Chart.Day.GanZhi, urumqiCivil.Chart.Time.GanZhi)
	}
	if urumqiSolar.Time.BoundaryClock != "2024-02-03 21:06:59" || urumqiSolar.Time.CorrectionSeconds != -8581 || urumqiSolar.Time.EquationOfTimeSeconds != -810 {
		t.Fatalf("Urumqi solar clock = %+v", urumqiSolar.Time)
	}
	if urumqiSolar.Chart.Day.GanZhi != "丁酉" || urumqiSolar.Chart.Time.GanZhi != "辛亥" {
		t.Fatalf("true solar Urumqi = %s %s", urumqiSolar.Chart.Day.GanZhi, urumqiSolar.Chart.Time.GanZhi)
	}
	if urumqiSolar.Chart.Year.GanZhi != "癸卯" || urumqiSolar.Chart.Month.GanZhi != "乙丑" {
		t.Fatalf("Urumqi true solar moved year/month: %s %s", urumqiSolar.Chart.Year.GanZhi, urumqiSolar.Chart.Month.GanZhi)
	}
}

func TestChartDetailsForKnownLateZiChart(t *testing.T) {
	result := mustCalculate(t, Input{
		Date: "1988-02-15", Time: "23:30", Timezone: "Asia/Shanghai", ZiHourMode: "C",
	})
	chart := result.Chart
	if chart.DayMaster.Gan != "庚" || chart.DayMaster.WuXing != "金" || chart.DayMaster.YinYang != "阳" {
		t.Fatalf("day master = %+v", chart.DayMaster)
	}
	if chart.MonthCommand.Zhi != "寅" || chart.MonthCommand.WuXing != "木" || chart.MonthCommand.MainHiddenStem != "甲" || chart.MonthCommand.MainShiShen != "偏财" {
		t.Fatalf("month command = %+v", chart.MonthCommand)
	}

	expectedHidden := map[string][]string{
		"year":  {"戊", "乙", "癸"},
		"month": {"甲", "丙", "戊"},
		"day":   {"癸"},
		"time":  {"癸"},
	}
	expectedShiShen := map[string][]string{
		"year":  {"偏印", "正财", "伤官"},
		"month": {"偏财", "七杀", "偏印"},
		"day":   {"伤官"},
		"time":  {"伤官"},
	}
	expectedNaYin := map[string]string{"year": "大林木", "month": "大溪水", "day": "壁上土", "time": "霹雳火"}
	expectedChangSheng := map[string]string{"year": "养", "month": "绝", "day": "死", "time": "死"}
	expectedXun := map[string]string{"year": "甲子", "month": "甲寅", "day": "甲午", "time": "甲申"}
	expectedXunKong := map[string]string{"year": "戌亥", "month": "子丑", "day": "辰巳", "time": "午未"}
	expectedGanShiShen := map[string]string{"year": "偏印", "month": "偏财", "day": "日主", "time": "偏印"}

	for _, position := range []string{"year", "month", "day", "time"} {
		pillar := pillarByPosition(chart, position)
		if pillar.NaYin != expectedNaYin[position] ||
			pillar.ChangSheng != expectedChangSheng[position] ||
			pillar.Xun != expectedXun[position] ||
			pillar.XunKong != expectedXunKong[position] ||
			pillar.GanShiShen != expectedGanShiShen[position] {
			t.Fatalf("%s pillar = %+v", position, pillar)
		}
		if len(pillar.HiddenStems) != len(expectedHidden[position]) {
			t.Fatalf("%s hidden stem count = %d", position, len(pillar.HiddenStems))
		}
		for index, hidden := range pillar.HiddenStems {
			if hidden.Gan != expectedHidden[position][index] || hidden.ShiShen != expectedShiShen[position][index] {
				t.Fatalf("%s hidden[%d] = %+v", position, index, hidden)
			}
		}
	}

	if !chart.Year.HiddenStems[0].TouGan || !chart.Month.HiddenStems[0].TouGan {
		t.Fatal("expected year/month main hidden stems to be visible in heavenly stems")
	}
	if chart.Day.HiddenStems[0].TouGan || chart.Time.HiddenStems[0].TouGan {
		t.Fatal("expected day/time hidden 癸 not to be visible in heavenly stems")
	}

	if chart.FiveElements.HeavenlyStems != (ElementCounts{Wood: 1, Earth: 2, Metal: 1}) {
		t.Fatalf("stem elements = %+v", chart.FiveElements.HeavenlyStems)
	}
	if chart.FiveElements.EarthlyBranches != (ElementCounts{Wood: 1, Earth: 1, Water: 2}) {
		t.Fatalf("branch elements = %+v", chart.FiveElements.EarthlyBranches)
	}
	if chart.FiveElements.HiddenStems != (ElementCounts{Wood: 2, Fire: 1, Earth: 2, Water: 3}) {
		t.Fatalf("hidden elements = %+v", chart.FiveElements.HiddenStems)
	}
	if chart.FiveElements.Total != (ElementCounts{Wood: 4, Fire: 1, Earth: 5, Metal: 1, Water: 5}) {
		t.Fatalf("total elements = %+v", chart.FiveElements.Total)
	}

	if len(chart.Relations) != 0 {
		t.Fatalf("mode C 1988 relations should be empty: %+v", chart.Relations)
	}
}

func TestRelationsCoverCoreTypes(t *testing.T) {
	// Mode A moves the late-zi day to 辛丑, while the time pillar stays 戊子.
	result := mustCalculate(t, Input{Date: "1988-02-15", Time: "23:30", Timezone: "Asia/Shanghai", ZiHourMode: "A"})
	if !hasRelation(result, "branch_combine", "日丑与时子") || !hasRelation(result, "branch_break", "年辰与日丑") {
		t.Fatalf("1988 relations = %+v", result.Chart.Relations)
	}

	// 1990-05-15 14:30: 年午、月巳、日辰、时未 → 午未六合、巳午未三会火局.
	other := mustCalculate(t, Input{Date: "1990-05-15", Time: "14:30", Timezone: "Asia/Shanghai"})
	if !hasRelation(other, "branch_combine", "年午与时未") || !hasRelation(other, "branch_directional", "三会火局") {
		t.Fatalf("1990 relations = %+v", other.Chart.Relations)
	}
	if relationKinds(other)["branch_directional"] != 1 {
		t.Fatalf("unexpected directional relation count: %+v", other.Chart.Relations)
	}

	// 2020-01-06 11:22: 年亥、月丑、日申、时午 → 丑午六害、申亥六害.
	third := mustCalculate(t, Input{Date: "2020-01-06", Time: "11:22", Timezone: "Asia/Shanghai"})
	if !hasRelation(third, "branch_harm", "月丑与时午") || !hasRelation(third, "branch_harm", "年亥与日申") {
		t.Fatalf("2020 relations = %+v", third.Chart.Relations)
	}

	// 2024-02-04 16:27:06 (before Lichun): 癸卯 乙丑 戊戌 庚申 → 天干合、卯戌合.
	fourth := mustCalculate(t, Input{Date: "2024-02-04", Time: "16:27:06", Timezone: "Asia/Shanghai"})
	if !hasRelation(fourth, "stem_combine", "月乙与时庚") || !hasRelation(fourth, "stem_combine", "年癸与日戊") ||
		!hasRelation(fourth, "branch_combine", "年卯与日戌") {
		t.Fatalf("2024 relations = %+v", fourth.Chart.Relations)
	}
	// At Lichun: 甲辰 丙寅 戊戌 庚申 → 寅申冲、辰戌冲.
	atLichun := mustCalculate(t, Input{Date: "2024-02-04", Time: "16:27:07", Timezone: "Asia/Shanghai"})
	if !hasRelation(atLichun, "branch_clash", "月寅与时申") || !hasRelation(atLichun, "branch_clash", "年辰与日戌") {
		t.Fatalf("2024 Lichun relations = %+v", atLichun.Chart.Relations)
	}
}

func TestRelationTablesForPunishmentTripleCombineAndSelfPunishment(t *testing.T) {
	relations := buildRelations(
		[4]string{"甲", "丙", "戊", "庚"},
		[4]string{"寅", "巳", "申", "亥"},
	)
	description := make([]string, 0, len(relations))
	for _, relation := range relations {
		description = append(description, relation.Description)
	}
	joined := strings.Join(description, " | ")
	for _, want := range []string{"地支三刑（寅巳申）", "年寅与时亥形成地支六合", "月巳与日申形成地支六合", "年寅与月巳形成地支相害", "日申与时亥形成地支相害"} {
		if !strings.Contains(joined, want) {
			t.Fatalf("relations missing %q: %s", want, joined)
		}
	}

	triple := buildRelations(
		[4]string{"甲", "丙", "戊", "庚"},
		[4]string{"申", "子", "辰", "辰"},
	)
	tripleText := make([]string, 0, len(triple))
	for _, relation := range triple {
		tripleText = append(tripleText, relation.Description)
	}
	tripleJoined := strings.Join(tripleText, " | ")
	if !strings.Contains(tripleJoined, "三合水局") {
		t.Fatalf("missing triple combine: %s", tripleJoined)
	}
	if !strings.Contains(tripleJoined, "辰自刑") {
		t.Fatalf("missing self punishment: %s", tripleJoined)
	}
}

func TestMatchesLunarGoForChinaCivilCharts(t *testing.T) {
	cases := []struct {
		year, month, day, hour, minute, second int
	}{
		{1988, 2, 15, 23, 30, 0},
		{1990, 5, 15, 14, 30, 0},
		{2020, 1, 6, 11, 22, 0},
		{2024, 2, 4, 16, 27, 7},
		{2025, 1, 1, 0, 0, 0},
	}
	for _, tc := range cases {
		solar := lunar.NewSolar(tc.year, tc.month, tc.day, tc.hour, tc.minute, tc.second)
		eightChar := solar.GetLunar().GetEightChar()
		eightChar.SetSect(1)
		modeA := mustCalculate(t, Input{Date: dateText(tc.year, tc.month, tc.day), Time: timeText(tc.hour, tc.minute, tc.second), Timezone: "Asia/Shanghai", ZiHourMode: "A"})
		if got := modeA.Chart.Year.GanZhi + modeA.Chart.Month.GanZhi + modeA.Chart.Day.GanZhi + modeA.Chart.Time.GanZhi; got != eightChar.GetYear()+eightChar.GetMonth()+eightChar.GetDay()+eightChar.GetTime() {
			t.Fatalf("mode A %s: got %s, want %s%s%s%s", dateText(tc.year, tc.month, tc.day), got, eightChar.GetYear(), eightChar.GetMonth(), eightChar.GetDay(), eightChar.GetTime())
		}
		eightChar.SetSect(2)
		modeC := mustCalculate(t, Input{Date: dateText(tc.year, tc.month, tc.day), Time: timeText(tc.hour, tc.minute, tc.second), Timezone: "Asia/Shanghai", ZiHourMode: "C"})
		if got := modeC.Chart.Year.GanZhi + modeC.Chart.Month.GanZhi + modeC.Chart.Day.GanZhi + modeC.Chart.Time.GanZhi; got != eightChar.GetYear()+eightChar.GetMonth()+eightChar.GetDay()+eightChar.GetTime() {
			t.Fatalf("mode C %s: got %s, want %s%s%s%s", dateText(tc.year, tc.month, tc.day), got, eightChar.GetYear(), eightChar.GetMonth(), eightChar.GetDay(), eightChar.GetTime())
		}
	}
}

func TestValidationErrorsAreTyped(t *testing.T) {
	cases := []struct {
		name  string
		input Input
	}{
		{"invalid date", Input{Date: "2024-02-30", Time: "12:00", Timezone: "Asia/Shanghai"}},
		{"out of range year", Input{Date: "1899-12-31", Time: "12:00", Timezone: "Asia/Shanghai"}},
		{"invalid time", Input{Date: "2024-02-04", Time: "24:00", Timezone: "Asia/Shanghai"}},
		{"missing timezone", Input{Date: "2024-02-04", Time: "12:00"}},
		{"invalid mode", Input{Date: "2024-02-04", Time: "12:00", Timezone: "Asia/Shanghai", ZiHourMode: "D"}},
		{"invalid basis", Input{Date: "2024-02-04", Time: "12:00", Timezone: "Asia/Shanghai", TimeBasis: "mars"}},
		{"missing longitude for mean solar", Input{Date: "2024-02-04", Time: "12:00", Timezone: "Asia/Shanghai", TimeBasis: "mean_solar"}},
		{"missing longitude for true solar", Input{Date: "2024-02-04", Time: "12:00", Timezone: "Asia/Shanghai", TimeBasis: "true_solar"}},
		{"longitude out of range", Input{Date: "2024-02-04", Time: "12:00", Timezone: "Asia/Shanghai", TimeBasis: "true_solar", Longitude: longitude(181)}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := Calculate(tc.input)
			if err == nil {
				t.Fatal("expected error")
			}
			var validationErr *ValidationError
			if !errors.As(err, &validationErr) {
				t.Fatalf("error is not ValidationError: %T %v", err, err)
			}
		})
	}
}

func TestDSTGapAndOverlapAreRejected(t *testing.T) {
	for _, tc := range []struct {
		name  string
		input Input
	}{
		{"gap", Input{Date: "2024-03-10", Time: "02:30", Timezone: "America/New_York"}},
		{"overlap", Input{Date: "2024-11-03", Time: "01:30", Timezone: "America/New_York"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := Calculate(tc.input); err == nil {
				t.Fatal("expected DST input rejection")
			}
		})
	}
}

func pillarByPosition(chart Chart, position string) Pillar {
	switch position {
	case "year":
		return chart.Year
	case "month":
		return chart.Month
	case "day":
		return chart.Day
	default:
		return chart.Time
	}
}

func dateText(year, month, day int) string {
	return fmt.Sprintf("%04d-%02d-%02d", year, month, day)
}

func timeText(hour, minute, second int) string {
	return fmt.Sprintf("%02d:%02d:%02d", hour, minute, second)
}
