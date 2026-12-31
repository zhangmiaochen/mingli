// Package almanac serves the read-only daily almanac preview. Its embedded seed
// is generated from the MIT-licensed donma/LunarData 2025-2026 dataset and is
// unreviewed reference data, not an approved almanac rule set. The package has
// no persistence and never treats the seed as a G1/G2 decision.
package almanac

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"time"
)

//go:embed data/almanac.json
var seed []byte

const SchemaVersion = "mingli-almanac-seed-v1"

const dateLayout = "2006-01-02"

type Source struct {
	Name       string `json:"name"`
	URL        string `json:"url"`
	License    string `json:"license"`
	Commit     string `json:"commit"`
	Conversion string `json:"conversion"`
}

type Range struct {
	From string `json:"from"`
	To   string `json:"to"`
	Days int    `json:"days"`
}

type Lunar struct {
	Year        int    `json:"year"`
	YearGanzhi  string `json:"yearGanzhi"`
	Zodiac      string `json:"zodiac"`
	Month       int    `json:"month"`
	Day         int    `json:"day"`
	IsLeapMonth bool   `json:"isLeapMonth"`
	MonthName   string `json:"monthName"`
	DayName     string `json:"dayName"`
}

type GanZhi struct {
	Full  string `json:"full"`
	Nayin string `json:"nayin"`
}

type MonthGanzhi struct {
	Full string `json:"full"`
}

type SolarTerm struct {
	Name     string `json:"name"`
	NextName string `json:"nextName"`
	NextDate string `json:"nextDate"`
}

type TwelveOfficer struct {
	Name         string `json:"name"`
	God          string `json:"god"`
	IsYellowRoad bool   `json:"isYellowRoad"`
}

type MoonPhase struct {
	Name string `json:"name"`
	Desc string `json:"desc"`
}

// Day is one calendar date from the LunarData reference seed. The raw hour
// stem/branch map and direction map are kept in their provider shape so the
// preview does not invent a rule system on top of unreviewed data.
type Day struct {
	Date               string            `json:"date"`
	WeekDay            string            `json:"weekDay"`
	Lunar              Lunar             `json:"lunar"`
	DayGanzhi          GanZhi            `json:"dayGanzhi"`
	MonthGanzhi        MonthGanzhi       `json:"monthGanzhi"`
	SolarTerm          SolarTerm         `json:"solarTerm"`
	Season             string            `json:"season"`
	ZodiacClash        string            `json:"zodiacClash"`
	ClashDirection     string            `json:"clashDirection"`
	ClashDetail        string            `json:"clashDetail"`
	ClashYearGanzhi    string            `json:"clashYearGanzhi"`
	TwelveOfficer      TwelveOfficer     `json:"twelveOfficer"`
	TwentyEightMansion string            `json:"twentyEightMansion"`
	NineStar           string            `json:"nineStar"`
	PengTaboo          string            `json:"pengTaboo"`
	Auspicious         []string          `json:"auspicious"`
	Inauspicious       []string          `json:"inauspicious"`
	GoodGods           []string          `json:"goodGods"`
	BadGods            []string          `json:"badGods"`
	AuspiciousHours    []string          `json:"auspiciousHours"`
	InauspiciousHours  []string          `json:"inauspiciousHours"`
	HourGanzhi         map[string]string `json:"hourGanzhi"`
	LuckyDirection     map[string]string `json:"luckyDirection"`
	FetalGod           string            `json:"fetalGod"`
	TodayLevel         int               `json:"todayLevel"`
	TodayLevelName     string            `json:"todayLevelName"`
	IsYellowRoad       bool              `json:"isYellowRoad"`
	LuckyColors        []string          `json:"luckyColors"`
	UnluckyColors      []string          `json:"unluckyColors"`
	LuckyNumbers       []string          `json:"luckyNumbers"`
	UnluckyNumbers     []string          `json:"unluckyNumbers"`
	WesternZodiac      string            `json:"westernZodiac"`
	MoonPhase          MoonPhase         `json:"moonPhase"`
}

// Meta is the public preview envelope: provenance, coverage and the
// unreviewed-reference notice. It deliberately excludes the day payload.
type Meta struct {
	SchemaVersion string `json:"schemaVersion"`
	Source        Source `json:"source"`
	Range         Range  `json:"range"`
	Notice        string `json:"notice"`
}

type seedDocument struct {
	SchemaVersion string `json:"schemaVersion"`
	Source        Source `json:"source"`
	Range         Range  `json:"range"`
	Notice        string `json:"notice"`
	Days          []Day  `json:"days"`
}

type Service struct {
	meta Meta
	days map[string]Day
}

// NewService decodes the embedded seed and rejects inconsistent coverage,
// duplicate dates, missing core fields or non-MIT provenance. A corrupt seed is
// a startup error rather than a silently empty or partial feature.
func NewService() (*Service, error) {
	var document seedDocument
	if err := json.Unmarshal(seed, &document); err != nil {
		return nil, fmt.Errorf("decode almanac seed: %w", err)
	}
	if document.SchemaVersion != SchemaVersion {
		return nil, fmt.Errorf("almanac seed schema = %q, want %q", document.SchemaVersion, SchemaVersion)
	}
	if document.Source.Name == "" || document.Source.Commit == "" || document.Source.License != "MIT" {
		return nil, fmt.Errorf("almanac seed provenance is incomplete or not MIT")
	}
	if document.Notice == "" {
		return nil, fmt.Errorf("almanac seed notice is empty")
	}
	from, err := time.Parse(dateLayout, document.Range.From)
	if err != nil {
		return nil, fmt.Errorf("almanac range from: %w", err)
	}
	to, err := time.Parse(dateLayout, document.Range.To)
	if err != nil {
		return nil, fmt.Errorf("almanac range to: %w", err)
	}
	if to.Before(from) {
		return nil, fmt.Errorf("almanac range is reversed")
	}
	expectedDays := int(to.Sub(from)/(24*time.Hour)) + 1
	if document.Range.Days != expectedDays {
		return nil, fmt.Errorf("almanac range days = %d, want %d", document.Range.Days, expectedDays)
	}
	if len(document.Days) != expectedDays {
		return nil, fmt.Errorf("almanac seed has %d days, range declares %d", len(document.Days), expectedDays)
	}

	days := make(map[string]Day, len(document.Days))
	for index, day := range document.Days {
		if day.Date == "" {
			return nil, fmt.Errorf("almanac seed day %d has no date", index)
		}
		parsed, err := time.Parse(dateLayout, day.Date)
		if err != nil {
			return nil, fmt.Errorf("almanac seed day %d date %q: %w", index, day.Date, err)
		}
		expectedDate := from.AddDate(0, 0, index).Format(dateLayout)
		if parsed.Format(dateLayout) != day.Date || day.Date != expectedDate {
			return nil, fmt.Errorf("almanac seed day %d date = %q, want %q", index, day.Date, expectedDate)
		}
		if _, exists := days[day.Date]; exists {
			return nil, fmt.Errorf("almanac seed has duplicate date %s", day.Date)
		}
		if day.Lunar.YearGanzhi == "" || day.Lunar.MonthName == "" || day.Lunar.DayName == "" ||
			day.DayGanzhi.Full == "" || day.MonthGanzhi.Full == "" || day.SolarTerm.Name == "" ||
			day.TwelveOfficer.Name == "" || day.WeekDay == "" {
			return nil, fmt.Errorf("almanac seed day %s is missing core fields", day.Date)
		}
		days[day.Date] = day
	}

	return &Service{
		meta: Meta{
			SchemaVersion: document.SchemaVersion,
			Source:        document.Source,
			Range:         document.Range,
			Notice:        document.Notice,
		},
		days: days,
	}, nil
}

// Meta returns the preview's provenance and coverage metadata.
func (s *Service) Meta() Meta {
	return s.meta
}

// Day returns the reference payload for one Gregorian date. Dates outside the
// seed range are not an error: callers still receive R1 calendar data and use
// the boolean to decide whether almanac reference fields exist.
func (s *Service) Day(date string) (Day, bool) {
	day, ok := s.days[date]
	return day, ok
}
