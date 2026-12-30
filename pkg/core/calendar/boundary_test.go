package calendar

import (
	"strings"
	"testing"
	"time"
)

func TestSolarTermNamesAreCanonicalAcrossYears(t *testing.T) {
	canonical := []string{
		"小寒", "大寒", "立春", "雨水", "惊蛰", "春分", "清明", "谷雨",
		"立夏", "小满", "芒种", "夏至", "小暑", "大暑", "立秋", "处暑",
		"白露", "秋分", "寒露", "霜降", "立冬", "小雪", "大雪", "冬至",
	}
	for _, year := range []int{1900, 1950, 2000, 2024, 2025, 2100} {
		terms, err := SolarTerms(year)
		if err != nil {
			t.Fatalf("SolarTerms(%d): %v", year, err)
		}
		if len(terms) != len(canonical) {
			t.Fatalf("SolarTerms(%d) returned %d terms, want 24", year, len(terms))
		}
		for index, term := range terms {
			if term.Name != canonical[index] {
				t.Fatalf("SolarTerms(%d)[%d] = %q, want %q", year, index, term.Name, canonical[index])
			}
			if strings.Contains(term.Name, "_") || term.ReferenceZone != "UTC+08:00" {
				t.Fatalf("SolarTerms(%d)[%d] exposes a non-canonical name or zone: %+v", year, index, term)
			}
			reference, parseErr := time.Parse(time.RFC3339, term.ReferenceTime)
			if parseErr != nil || !reference.Equal(term.InstantUTC) {
				t.Fatalf("SolarTerms(%d)[%d] instant/reference mismatch: %+v (parseErr=%v)", year, index, term, parseErr)
			}
			if _, offset := term.InstantUTC.In(beijingStandard).Zone(); offset != 8*60*60 {
				t.Fatalf("SolarTerms(%d)[%d] reference offset = %d, want 28800", year, index, offset)
			}
			if index > 0 && !terms[index-1].InstantUTC.Before(term.InstantUTC) {
				t.Fatalf("SolarTerms(%d) not chronological at %d: %+v", year, index, terms[index-1:index+1])
			}
		}
	}
}

func TestHistoricalChinaDSTBoundariesAreNotSilentlyResolved(t *testing.T) {
	cases := []struct {
		name       string
		date       Date
		clock      string
		errContain string
	}{
		{"1986 spring forward gap", Date{1986, 5, 4}, "02:30", "不存在"},
		{"1986 autumn fall back overlap", Date{1986, 9, 14}, "01:30", "两个可能时刻"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := Convert(Input{
				CalendarType: CalendarGregorian, Year: tc.date.Year, Month: tc.date.Month, Day: tc.date.Day,
				TimeAccuracy: AccuracyExact, Time: tc.clock, Timezone: "Asia/Shanghai",
			})
			if err == nil || !strings.Contains(err.Error(), tc.errContain) {
				t.Fatalf("Convert() error = %v, want it to contain %q", err, tc.errContain)
			}
		})
	}

	accepted := []struct {
		name   string
		date   Date
		clock  string
		utc    string
		offset int
		dst    bool
	}{
		{"before spring transition", Date{1986, 5, 4}, "01:30", "1986-05-03T17:30:00Z", 28800, false},
		{"after spring transition", Date{1986, 5, 4}, "03:30", "1986-05-03T18:30:00Z", 32400, true},
		{"before autumn transition", Date{1986, 9, 14}, "00:30", "1986-09-13T15:30:00Z", 32400, true},
		{"after autumn transition", Date{1986, 9, 14}, "02:30", "1986-09-13T18:30:00Z", 28800, false},
	}
	for _, tc := range accepted {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Convert(Input{
				CalendarType: CalendarGregorian, Year: tc.date.Year, Month: tc.date.Month, Day: tc.date.Day,
				TimeAccuracy: AccuracyExact, Time: tc.clock, Timezone: "Asia/Shanghai",
			})
			if err != nil {
				t.Fatalf("Convert(): %v", err)
			}
			if got.Instant == nil || got.Instant.UTC != tc.utc || got.Instant.OffsetSeconds != tc.offset || got.Instant.DST != tc.dst {
				t.Fatalf("unexpected instant: %+v", got.Instant)
			}
		})
	}
}

func TestNonUSDSZonesAreNotSilentlyResolved(t *testing.T) {
	cases := []struct {
		name       string
		date       Date
		clock      string
		timezone   string
		errContain string
	}{
		{"Sydney autumn overlap", Date{2024, 4, 7}, "02:30", "Australia/Sydney", "两个可能时刻"},
		{"Sydney spring gap", Date{2024, 10, 6}, "02:30", "Australia/Sydney", "不存在"},
		{"Berlin spring gap", Date{2024, 3, 31}, "02:30", "Europe/Berlin", "不存在"},
		{"Berlin autumn overlap", Date{2024, 10, 27}, "02:30", "Europe/Berlin", "两个可能时刻"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := Convert(Input{
				CalendarType: CalendarGregorian, Year: tc.date.Year, Month: tc.date.Month, Day: tc.date.Day,
				TimeAccuracy: AccuracyExact, Time: tc.clock, Timezone: tc.timezone,
			})
			if err == nil || !strings.Contains(err.Error(), tc.errContain) {
				t.Fatalf("Convert() error = %v, want it to contain %q", err, tc.errContain)
			}
		})
	}
}

func TestWinterSolsticeUsesCanonicalNameOnLocalDates(t *testing.T) {
	shanghai, err := Convert(Input{
		CalendarType: CalendarGregorian, Year: 2024, Month: 12, Day: 21,
		TimeAccuracy: AccuracyUnknown, Timezone: "Asia/Shanghai",
	})
	if err != nil {
		t.Fatalf("convert Shanghai solstice: %v", err)
	}
	if shanghai.SolarTermOnDate == nil || shanghai.SolarTermOnDate.Name != "冬至" ||
		shanghai.SolarTermOnDate.LocalDateTime != "2024-12-21T17:20:35+08:00" {
		t.Fatalf("unexpected Shanghai solstice: %+v", shanghai.SolarTermOnDate)
	}
	// The same instant is still 2024-12-20 in Honolulu and must keep the
	// canonical term name while using the local civil date.
	honolulu, err := Convert(Input{
		CalendarType: CalendarGregorian, Year: 2024, Month: 12, Day: 20,
		TimeAccuracy: AccuracyUnknown, Timezone: "Pacific/Honolulu",
	})
	if err != nil {
		t.Fatalf("convert Honolulu solstice: %v", err)
	}
	if honolulu.SolarTermOnDate == nil || honolulu.SolarTermOnDate.Name != "冬至" ||
		honolulu.SolarTermOnDate.LocalDateTime != "2024-12-20T23:20:35-10:00" {
		t.Fatalf("unexpected Honolulu solstice: %+v", honolulu.SolarTermOnDate)
	}
}
