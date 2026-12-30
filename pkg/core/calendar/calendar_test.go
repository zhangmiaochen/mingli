package calendar

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func TestSolarToLunarAndInstant(t *testing.T) {
	in := Input{
		CalendarType: CalendarGregorian, Year: 2024, Month: 2, Day: 10,
		TimeAccuracy: AccuracyExact, Time: "08:30", Timezone: "Asia/Shanghai",
	}
	got, err := Convert(in)
	if err != nil {
		t.Fatalf("convert: %v", err)
	}
	if got.LunarDate.Year != 2024 || got.LunarDate.Month != 1 || got.LunarDate.Day != 1 || got.LunarDate.IsLeapMonth {
		t.Fatalf("unexpected lunar date: %+v", got.LunarDate)
	}
	if got.Input.Time != "08:30:00" {
		t.Fatalf("time should normalize to seconds: %q", got.Input.Time)
	}
	if got.Instant == nil || got.Instant.UTC != "2024-02-10T00:30:00Z" || got.Instant.OffsetSeconds != 28800 || got.Instant.DST {
		t.Fatalf("unexpected instant: %+v", got.Instant)
	}
	if got.GanZhi.Year != "甲辰" || got.GanZhi.Month != "丙寅" || got.GanZhi.Day != "甲辰" || got.GanZhi.Time == "" {
		t.Fatalf("unexpected gan-zhi: %+v", got.GanZhi)
	}
	if got.Provenance.CalendarLibrary != LibraryVersion || got.Provenance.SolarTermZone != "UTC+08:00" {
		t.Fatalf("provenance missing: %+v", got.Provenance)
	}
}

func TestLeapMonthRoundTrip(t *testing.T) {
	in := Input{
		CalendarType: CalendarLunar, Year: 2023, Month: 2, Day: 1, IsLeapMonth: true,
		TimeAccuracy: AccuracyExact, Time: "09:15:30", Timezone: "Asia/Shanghai",
	}
	got, err := Convert(in)
	if err != nil {
		t.Fatalf("convert leap month: %v", err)
	}
	if got.SolarDate != (Date{2023, 3, 22}) {
		t.Fatalf("unexpected solar date: %+v", got.SolarDate)
	}
	if !got.LunarDate.IsLeapMonth || got.LunarDate.Month != 2 || got.LunarDate.Day != 1 {
		t.Fatalf("unexpected lunar date: %+v", got.LunarDate)
	}
	back, err := Convert(Input{
		CalendarType: CalendarGregorian, Year: 2023, Month: 3, Day: 22,
		TimeAccuracy: AccuracyExact, Time: "09:15", Timezone: "Asia/Shanghai",
	})
	if err != nil {
		t.Fatalf("convert back: %v", err)
	}
	if !back.LunarDate.IsLeapMonth || back.LunarDate.Month != 2 || back.LunarDate.Day != 1 {
		t.Fatalf("round-trip failed: %+v", back.LunarDate)
	}
}

func TestInvalidLeapMonthIsRejected(t *testing.T) {
	_, err := Convert(Input{
		CalendarType: CalendarLunar, Year: 2023, Month: 3, Day: 1, IsLeapMonth: true,
		TimeAccuracy: AccuracyUnknown, Timezone: "Asia/Shanghai",
	})
	var validationErr *ValidationError
	if !errors.As(err, &validationErr) || !strings.Contains(validationErr.Message, "闰月") {
		t.Fatalf("expected invalid leap month error, got %v", err)
	}
}

func TestDSTGapAndOverlapAreNotSilentlyResolved(t *testing.T) {
	_, err := Convert(Input{
		CalendarType: CalendarGregorian, Year: 2024, Month: 3, Day: 10,
		TimeAccuracy: AccuracyExact, Time: "02:30", Timezone: "America/New_York",
	})
	var validationErr *ValidationError
	if !errors.As(err, &validationErr) || !strings.Contains(validationErr.Message, "不存在") {
		t.Fatalf("expected DST gap error, got %v", err)
	}
	_, err = Convert(Input{
		CalendarType: CalendarGregorian, Year: 2024, Month: 11, Day: 3,
		TimeAccuracy: AccuracyExact, Time: "01:30", Timezone: "America/New_York",
	})
	if !errors.As(err, &validationErr) || !strings.Contains(validationErr.Message, "两个可能时刻") {
		t.Fatalf("expected DST overlap error, got %v", err)
	}
}

func TestDSTSummerOffsetAndUTC(t *testing.T) {
	got, err := Convert(Input{
		CalendarType: CalendarGregorian, Year: 2024, Month: 7, Day: 1,
		TimeAccuracy: AccuracyExact, Time: "12:00", Timezone: "America/New_York",
	})
	if err != nil {
		t.Fatalf("convert summer DST: %v", err)
	}
	if got.Instant == nil || got.Instant.UTC != "2024-07-01T16:00:00Z" || got.Instant.OffsetSeconds != -4*3600 || !got.Instant.DST {
		t.Fatalf("unexpected summer instant: %+v", got.Instant)
	}
}

func TestUnknownTimeNeverUsesDefaultNoon(t *testing.T) {
	got, err := Convert(Input{
		CalendarType: CalendarGregorian, Year: 2024, Month: 2, Day: 4,
		TimeAccuracy: AccuracyUnknown, Timezone: "Asia/Shanghai",
	})
	if err != nil {
		t.Fatalf("convert unknown time: %v", err)
	}
	if got.Instant != nil || got.GanZhi.Time != "" {
		t.Fatalf("unknown time must not yield instant or hour pillar: %+v", got)
	}
	if len(got.Warnings) == 0 || !strings.Contains(got.Warnings[0], "12:00") {
		t.Fatalf("unknown time warning missing: %+v", got.Warnings)
	}
	if _, err := Normalize(Input{
		CalendarType: CalendarGregorian, Year: 2024, Month: 2, Day: 4,
		TimeAccuracy: AccuracyUnknown, Time: "12:00", Timezone: "Asia/Shanghai",
	}); err == nil {
		t.Fatal("unknown time must reject a defaulted clock value")
	}
}

func TestApproximateAndRangeStayUncertain(t *testing.T) {
	approx, err := Convert(Input{
		CalendarType: CalendarGregorian, Year: 2024, Month: 2, Day: 4,
		TimeAccuracy: AccuracyApproximate, Time: "12:00", Timezone: "Asia/Shanghai",
	})
	if err != nil {
		t.Fatalf("approximate: %v", err)
	}
	if approx.Instant != nil || approx.GanZhi.Time != "" || len(approx.Warnings) == 0 {
		t.Fatalf("approximate time produced exact fields: %+v", approx)
	}
	timeRange, err := Convert(Input{
		CalendarType: CalendarGregorian, Year: 2024, Month: 2, Day: 4,
		TimeAccuracy: AccuracyRange, RangeStart: "08:00", RangeEnd: "10:00", Timezone: "Asia/Shanghai",
	})
	if err != nil {
		t.Fatalf("range: %v", err)
	}
	if timeRange.Instant != nil || timeRange.Input.RangeStart != "08:00:00" || timeRange.Input.RangeEnd != "10:00:00" {
		t.Fatalf("unexpected range result: %+v", timeRange)
	}
}

func TestSolarTermsAndLocalDate(t *testing.T) {
	terms, err := SolarTerms(2024)
	if err != nil {
		t.Fatalf("solar terms: %v", err)
	}
	if len(terms) != 24 {
		t.Fatalf("expected 24 terms, got %d", len(terms))
	}
	var lichun SolarTerm
	for _, term := range terms {
		if term.Name == "立春" {
			lichun = term
		}
	}
	if lichun.Name == "" {
		t.Fatal("立春 missing")
	}
	want := time.Date(2024, 2, 4, 8, 27, 0, 0, time.UTC)
	if diff := lichun.InstantUTC.Sub(want); diff < -2*time.Minute || diff > 2*time.Minute {
		t.Fatalf("unexpected 立春 instant: %s", lichun.InstantUTC.Format(time.RFC3339))
	}
	got, err := Convert(Input{
		CalendarType: CalendarGregorian, Year: 2024, Month: 2, Day: 4,
		TimeAccuracy: AccuracyUnknown, Timezone: "Asia/Shanghai",
	})
	if err != nil {
		t.Fatalf("convert: %v", err)
	}
	if got.SolarTermOnDate == nil || got.SolarTermOnDate.Name != "立春" {
		t.Fatalf("solar term on date missing: %+v", got.SolarTermOnDate)
	}
	// 立春 is 2024-02-04 08:27 UTC, which is still 2024-02-03 in Honolulu.
	hawaii, err := Convert(Input{
		CalendarType: CalendarGregorian, Year: 2024, Month: 2, Day: 3,
		TimeAccuracy: AccuracyUnknown, Timezone: "Pacific/Honolulu",
	})
	if err != nil {
		t.Fatalf("convert Hawaii date: %v", err)
	}
	if hawaii.SolarTermOnDate == nil || hawaii.SolarTermOnDate.Name != "立春" || !strings.HasPrefix(hawaii.SolarTermOnDate.LocalDateTime, "2024-02-03") {
		t.Fatalf("solar term local-date conversion wrong: %+v", hawaii.SolarTermOnDate)
	}
}

func TestInvalidInputs(t *testing.T) {
	cases := []Input{
		{CalendarType: CalendarGregorian, Year: 2024, Month: 2, Day: 30, TimeAccuracy: AccuracyUnknown, Timezone: "Asia/Shanghai"},
		{CalendarType: CalendarGregorian, Year: 2024, Month: 2, Day: 4, TimeAccuracy: AccuracyExact, Time: "24:00", Timezone: "Asia/Shanghai"},
		{CalendarType: CalendarGregorian, Year: 2024, Month: 2, Day: 4, TimeAccuracy: AccuracyRange, RangeStart: "11:00", RangeEnd: "09:00", Timezone: "Asia/Shanghai"},
		{CalendarType: CalendarGregorian, Year: 2024, Month: 2, Day: 4, TimeAccuracy: AccuracyUnknown, Timezone: "Mars/Olympus"},
		{CalendarType: CalendarGregorian, Year: 2024, Month: 2, Day: 4, TimeAccuracy: AccuracyUnknown, Timezone: "Asia/Shanghai", IsLeapMonth: true},
	}
	for _, input := range cases {
		if _, err := Convert(input); err == nil {
			t.Fatalf("invalid input accepted: %+v", input)
		}
	}
}

func TestHistoricalCalendarDate(t *testing.T) {
	got, err := Convert(Input{
		CalendarType: CalendarGregorian, Year: 1986, Month: 5, Day: 29,
		TimeAccuracy: AccuracyExact, Time: "00:00", Timezone: "Asia/Shanghai",
	})
	if err != nil {
		t.Fatalf("convert historical date: %v", err)
	}
	if got.LunarDate.Year != 1986 || got.LunarDate.Month != 4 || got.LunarDate.Day != 21 || got.LunarDate.IsLeapMonth {
		t.Fatalf("unexpected historical lunar date: %+v", got.LunarDate)
	}
	if got.GanZhi.Year != "丙寅" || got.GanZhi.Day != "癸酉" {
		t.Fatalf("unexpected historical gan-zhi: %+v", got.GanZhi)
	}
}
