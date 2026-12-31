package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"time"

	"mingli.local/platform/pkg/core/calendar"
)

type lunar struct {
	Year        int    `json:"year"`
	Month       int    `json:"month"`
	Day         int    `json:"day"`
	IsLeapMonth bool   `json:"isLeapMonth"`
	YearGanzhi  string `json:"yearGanzhi"`
}
type ganzhi struct {
	Full string `json:"full"`
}
type solarTerm struct {
	Name      string `json:"name"`
	StartDate string `json:"startDate"`
	EndDate   string `json:"endDate"`
	NextName  string `json:"nextName"`
	NextDate  string `json:"nextDate"`
}
type dayData struct {
	Day         int       `json:"day"`
	Gregorian   string    `json:"gregorian"`
	Lunar       lunar     `json:"lunar"`
	DayGanzhi   ganzhi    `json:"dayGanzhi"`
	MonthGanzhi ganzhi    `json:"monthGanzhi"`
	SolarTerm   solarTerm `json:"solarTerm"`
}
type monthData struct {
	Year      int       `json:"year"`
	Month     int       `json:"month"`
	TotalDays int       `json:"totalDays"`
	Days      []dayData `json:"days"`
}

func main() {
	yearFlag := flag.Int("year", 2026, "calendar year of the LunarData snapshot to validate")
	flag.Parse()
	year := *yearFlag
	root := filepath.Join(".work", "lunardata", fmt.Sprintf("%d", year))
	var all []dayData
	for m := 1; m <= 12; m++ {
		raw, err := os.ReadFile(filepath.Join(root, fmt.Sprintf("%02d.json", m)))
		if err != nil {
			fmt.Println("read error:", err)
			os.Exit(1)
		}
		var md monthData
		if err := json.Unmarshal(raw, &md); err != nil {
			fmt.Println("json error:", m, err)
			os.Exit(1)
		}
		if md.TotalDays != len(md.Days) {
			fmt.Printf("month %d totalDays=%d days=%d\n", m, md.TotalDays, len(md.Days))
		}
		all = append(all, md.Days...)
	}
	fmt.Printf("days=%d\n", len(all))
	var lunarMismatch, yearGZ, monthGZ, dayGZ int
	var examples []string
	for _, d := range all {
		y, m, dd := parseDate(d.Gregorian)
		got, err := calendar.Convert(calendar.Input{
			CalendarType: calendar.CalendarGregorian, Year: y, Month: m, Day: dd,
			TimeAccuracy: calendar.AccuracyExact, Time: "12:00", Timezone: "Asia/Shanghai",
		})
		if err != nil {
			fmt.Println("convert error:", d.Gregorian, err)
			os.Exit(1)
		}
		if got.LunarDate.Year != d.Lunar.Year || got.LunarDate.Month != d.Lunar.Month || got.LunarDate.Day != d.Lunar.Day || got.LunarDate.IsLeapMonth != d.Lunar.IsLeapMonth {
			lunarMismatch++
			if len(examples) < 8 {
				examples = append(examples, fmt.Sprintf("lunar %s local=%+v provider=%+v", d.Gregorian, got.LunarDate, d.Lunar))
			}
		}
		if got.GanZhi.Year != d.Lunar.YearGanzhi {
			yearGZ++
			if len(examples) < 16 {
				examples = append(examples, fmt.Sprintf("yearGZ %s local=%s provider=%s", d.Gregorian, got.GanZhi.Year, d.Lunar.YearGanzhi))
			}
		}
		if got.GanZhi.Day != d.DayGanzhi.Full {
			dayGZ++
			if len(examples) < 24 {
				examples = append(examples, fmt.Sprintf("dayGZ %s local=%s provider=%s", d.Gregorian, got.GanZhi.Day, d.DayGanzhi.Full))
			}
		}
		if got.GanZhi.Month != d.MonthGanzhi.Full {
			monthGZ++
			if len(examples) < 40 {
				examples = append(examples, fmt.Sprintf("monthGZ %s 12:00 local=%s provider=%s", d.Gregorian, got.GanZhi.Month, d.MonthGanzhi.Full))
			}
		}
	}
	fmt.Printf("mismatches: lunar=%d yearGanzhi=%d monthGanzhi=%d dayGanzhi=%d\n", lunarMismatch, yearGZ, monthGZ, dayGZ)
	for _, e := range examples {
		fmt.Println(e)
	}

	// Compare the 24 solar terms for 2026 by local date.
	terms, err := calendar.SolarTerms(year)
	if err != nil {
		fmt.Println("solar terms error:", err)
		os.Exit(1)
	}
	alias := map[string]string{"驚蟄": "惊蛰", "小滿": "小满", "芒種": "芒种", "處暑": "处暑"}
	providerTerms := map[string]string{}
	for _, d := range all {
		t := d.SolarTerm
		if t.StartDate == d.Gregorian {
			name := t.Name
			if a, ok := alias[name]; ok {
				name = a
			}
			providerTerms[name] = d.Gregorian
		}
	}
	var termMismatch []string
	for _, t := range terms {
		localDate := t.ReferenceTime[:10]
		provider := providerTerms[t.Name]
		if provider != localDate {
			termMismatch = append(termMismatch, fmt.Sprintf("%s local=%s provider=%s", t.Name, localDate, provider))
		}
	}
	fmt.Printf("year=%d solar terms local=%d provider=%d mismatches=%d\n", year, len(terms), len(providerTerms), len(termMismatch))
	for _, e := range termMismatch {
		fmt.Println("term", e)
	}
	// Print provider term map sorted for audit.
	var names []string
	for n := range providerTerms {
		names = append(names, n)
	}
	sort.Strings(names)
	fmt.Println("--- provider term dates ---")
	for _, n := range names {
		fmt.Printf("%s %s\n", n, providerTerms[n])
	}

	// Audit the provider's active-term metadata for consistency with its own
	// calendar dates: the active term must start on/before and end after the day.
	var badMeta []string
	for _, d := range all {
		t := d.SolarTerm
		if t.StartDate > d.Gregorian || t.EndDate <= d.Gregorian {
			badMeta = append(badMeta, fmt.Sprintf("%s term=%s start=%s end=%s next=%s %s",
				d.Gregorian, t.Name, t.StartDate, t.EndDate, t.NextName, t.NextDate))
		}
	}
	fmt.Printf("provider_term_metadata_inconsistent=%d\n", len(badMeta))
	for _, e := range badMeta {
		fmt.Println("meta", e)
	}
}

func parseDate(s string) (int, int, int) {
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		panic(err)
	}
	return t.Year(), int(t.Month()), t.Day()
}
