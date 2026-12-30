package calendar

import (
	"fmt"
	"sort"
	"time"

	"github.com/6tail/lunar-go/calendar"
)

// SolarTerm is an astronomical solar-term instant. lunar-go exposes Chinese
// calendar terms in Beijing standard time (UTC+08:00); that reference frame is
// preserved explicitly rather than conflated with the user's civil timezone.
type SolarTerm struct {
	Name          string    `json:"name"`
	InstantUTC    time.Time `json:"instantUtc"`
	ReferenceTime string    `json:"referenceTime"`
	ReferenceZone string    `json:"referenceZone"`
}

var beijingStandard = time.FixedZone("UTC+08:00", 8*60*60)

// SolarTerms returns the 24 named terms whose Beijing-standard date falls in
// the Gregorian year. The returned order is chronological by UTC instant.
func SolarTerms(year int) (terms []SolarTerm, err error) {
	if year < 1 || year > 9999 {
		return nil, validation("年份超出支持范围")
	}
	defer func() {
		if recovered := recover(); recovered != nil {
			terms = nil
			err = validation("无法计算该年份的节气数据")
		}
	}()
	lunarYear := calendar.NewLunarYear(year)
	julianDays := lunarYear.GetJieQiJulianDays()
	if len(julianDays) != len(calendar.JIE_QI_IN_USE) {
		return nil, fmt.Errorf("unexpected solar term table size %d", len(julianDays))
	}
	seen := map[string]bool{}
	for index, rawName := range calendar.JIE_QI_IN_USE {
		if rawName != stringsUpperASCII(rawName) {
			continue
		}
		solar := calendar.NewSolarFromJulianDay(julianDays[index])
		reference := time.Date(solar.GetYear(), time.Month(solar.GetMonth()), solar.GetDay(),
			solar.GetHour(), solar.GetMinute(), solar.GetSecond(), 0, beijingStandard)
		if reference.Year() != year || seen[rawName] {
			continue
		}
		seen[rawName] = true
		terms = append(terms, SolarTerm{
			Name: rawName, InstantUTC: reference.UTC(),
			ReferenceTime: reference.Format(time.RFC3339), ReferenceZone: "UTC+08:00",
		})
	}
	sort.Slice(terms, func(i, j int) bool { return terms[i].InstantUTC.Before(terms[j].InstantUTC) })
	return terms, nil
}

func solarTermOnLocalDate(loc *time.Location, date Date) (SolarTermOnDate, bool) {
	terms, err := SolarTerms(date.Year)
	if err != nil {
		return SolarTermOnDate{}, false
	}
	for _, term := range terms {
		local := term.InstantUTC.In(loc)
		if local.Year() == date.Year && int(local.Month()) == date.Month && local.Day() == date.Day {
			return SolarTermOnDate{
				Name: term.Name, InstantUTC: term.InstantUTC,
				LocalDateTime: local.Format(time.RFC3339), ReferenceTime: term.ReferenceTime,
				ReferenceZone: term.ReferenceZone,
			}, true
		}
	}
	return SolarTermOnDate{}, false
}

func stringsUpperASCII(value string) string {
	out := []rune(value)
	for index, r := range out {
		if r >= 'a' && r <= 'z' {
			out[index] = r - ('a' - 'A')
		}
	}
	return string(out)
}
