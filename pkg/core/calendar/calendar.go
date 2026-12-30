// Package calendar provides the deterministic, AI-independent R1 calendar
// foundation: civil/lunar conversion, timezone-aware instants and source-
// labelled sexagenary calendar fields. BaZi rule choices (day rollover, zi-hour
// handling, true solar time, strength/usage rules) belong to the R2 engines.
package calendar

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
	_ "time/tzdata"

	"github.com/6tail/lunar-go/calendar"
)

const (
	AlgorithmVersion = "0.1.0"
	RuleVersion      = "1.0.0"
	// RuleKey identifies the code-owned baseline rule recorded with persisted
	// calendar snapshots. Governed rule versions under this key live in the
	// rules center; R1 engines still compute from these code constants.
	RuleKey        = "calendar.baseline"
	LibraryVersion = "github.com/6tail/lunar-go@v1.4.9"
	// DataVersion names the built-in data/tzdata baseline used with the
	// external calendar library. Provenance carries the detailed library and
	// timezone data labels used for reproducibility.
	DataVersion    = "builtin:" + LibraryVersion
	TimezoneSource = "Go time/tzdata"
	GanZhiBasis    = "lunar-calendar-v1"
)

const (
	CalendarGregorian = "gregorian"
	CalendarLunar     = "lunar"
)

const (
	AccuracyExact       = "exact"
	AccuracyApproximate = "approximate"
	AccuracyShichen     = "shichen"
	AccuracyRange       = "range"
	AccuracyUnknown     = "unknown"
)

var (
	clockPattern = regexp.MustCompile(`^([01]\d|2[0-3]):([0-5]\d)(?::([0-5]\d))?$`)
	shichenOrder = []string{"子", "丑", "寅", "卯", "辰", "巳", "午", "未", "申", "酉", "戌", "亥"}
)

type ValidationError struct {
	Message string
}

func (e *ValidationError) Error() string { return e.Message }

var (
	ErrNonexistentLocalTime = errors.New("local civil time does not exist in the selected timezone")
	ErrAmbiguousLocalTime   = errors.New("local civil time is ambiguous because of a timezone transition")
)

type Input struct {
	CalendarType string `json:"calendarType"`
	Year         int    `json:"year"`
	Month        int    `json:"month"`
	Day          int    `json:"day"`
	IsLeapMonth  bool   `json:"isLeapMonth"`
	TimeAccuracy string `json:"timeAccuracy"`
	Time         string `json:"time"`
	RangeStart   string `json:"rangeStart"`
	RangeEnd     string `json:"rangeEnd"`
	Shichen      string `json:"shichen"`
	Timezone     string `json:"timezone"`
}

type Date struct {
	Year  int `json:"year"`
	Month int `json:"month"`
	Day   int `json:"day"`
}

type LunarDate struct {
	Year        int  `json:"year"`
	Month       int  `json:"month"`
	Day         int  `json:"day"`
	IsLeapMonth bool `json:"isLeapMonth"`
}

type GanZhi struct {
	Year  string `json:"year"`
	Month string `json:"month"`
	Day   string `json:"day"`
	Time  string `json:"time,omitempty"`
	Basis string `json:"basis"`
}

type Instant struct {
	LocalDateTime string  `json:"localDateTime"`
	UTC           string  `json:"utc"`
	Timezone      string  `json:"timezone"`
	OffsetSeconds int     `json:"offsetSeconds"`
	Abbreviation  string  `json:"abbreviation"`
	DST           bool    `json:"dst"`
	JulianDay     float64 `json:"julianDay"`
}

type SolarTermOnDate struct {
	Name          string    `json:"name"`
	InstantUTC    time.Time `json:"instantUtc"`
	LocalDateTime string    `json:"localDateTime"`
	ReferenceTime string    `json:"referenceTime"`
	ReferenceZone string    `json:"referenceZone"`
}

type Provenance struct {
	AlgorithmVersion string `json:"algorithmVersion"`
	RuleVersion      string `json:"ruleVersion"`
	CalendarLibrary  string `json:"calendarLibrary"`
	TimezoneData     string `json:"timezoneData"`
	SolarTermZone    string `json:"solarTermZone"`
}

type Result struct {
	Input           Input            `json:"input"`
	SolarDate       Date             `json:"solarDate"`
	LunarDate       LunarDate        `json:"lunarDate"`
	GanZhi          GanZhi           `json:"ganZhi"`
	Instant         *Instant         `json:"instant,omitempty"`
	SolarTermOnDate *SolarTermOnDate `json:"solarTermOnDate,omitempty"`
	Warnings        []string         `json:"warnings"`
	Provenance      Provenance       `json:"provenance"`
}

// Normalize validates and canonicalizes a civil birth-calendar input. It never
// fills a missing time with a default clock value.
func Normalize(in Input) (Input, error) {
	in.CalendarType = strings.ToLower(strings.TrimSpace(in.CalendarType))
	in.TimeAccuracy = strings.ToLower(strings.TrimSpace(in.TimeAccuracy))
	in.Timezone = strings.TrimSpace(in.Timezone)
	in.Shichen = strings.TrimSpace(in.Shichen)
	in.Time = strings.TrimSpace(in.Time)
	in.RangeStart = strings.TrimSpace(in.RangeStart)
	in.RangeEnd = strings.TrimSpace(in.RangeEnd)
	if in.CalendarType != CalendarGregorian && in.CalendarType != CalendarLunar {
		return Input{}, validation("历法类型必须为 gregorian 或 lunar")
	}
	if in.Year < 1 || in.Year > 9999 || in.Month < 1 || in.Month > 12 || in.Day < 1 || in.Day > 31 {
		return Input{}, validation("出生日期无效")
	}
	if in.CalendarType == CalendarGregorian {
		if in.IsLeapMonth {
			return Input{}, validation("公历日期不能标记闰月")
		}
		check := time.Date(in.Year, time.Month(in.Month), in.Day, 0, 0, 0, 0, time.UTC)
		if check.Year() != in.Year || int(check.Month()) != in.Month || check.Day() != in.Day {
			return Input{}, validation("公历日期不存在")
		}
	}
	if in.Timezone == "" || strings.EqualFold(in.Timezone, "Local") {
		return Input{}, validation("必须提供有效的 IANA 时区标识")
	}
	if _, err := time.LoadLocation(in.Timezone); err != nil {
		return Input{}, validation("无法识别时区 %q", in.Timezone)
	}
	switch in.TimeAccuracy {
	case AccuracyExact, AccuracyApproximate:
		if in.RangeStart != "" || in.RangeEnd != "" || in.Shichen != "" {
			return Input{}, validation("精确或约数时间不能同时填写时间范围或时辰")
		}
		normalized, err := normalizeClock(in.Time)
		if err != nil {
			return Input{}, validation("时间格式必须为 HH:MM 或 HH:MM:SS")
		}
		in.Time = normalized
	case AccuracyRange:
		if in.Time != "" || in.Shichen != "" {
			return Input{}, validation("时间范围不能同时填写单一时间或时辰")
		}
		start, err := normalizeClock(in.RangeStart)
		if err != nil {
			return Input{}, validation("时间范围开始格式必须为 HH:MM 或 HH:MM:SS")
		}
		end, err := normalizeClock(in.RangeEnd)
		if err != nil {
			return Input{}, validation("时间范围结束格式必须为 HH:MM 或 HH:MM:SS")
		}
		if start >= end {
			return Input{}, validation("时间范围结束必须晚于开始")
		}
		in.RangeStart, in.RangeEnd = start, end
	case AccuracyShichen:
		if in.Time != "" || in.RangeStart != "" || in.RangeEnd != "" {
			return Input{}, validation("仅知时辰时不能同时填写具体时间或时间范围")
		}
		if !validShichen(in.Shichen) {
			return Input{}, validation("时辰必须为子、丑、寅、卯、辰、巳、午、未、申、酉、戌、亥之一")
		}
	case AccuracyUnknown:
		if in.Time != "" || in.RangeStart != "" || in.RangeEnd != "" || in.Shichen != "" {
			return Input{}, validation("出生时间未知时不能填写时间、范围或时辰")
		}
	default:
		return Input{}, validation("时间准确度必须为 exact、approximate、shichen、range 或 unknown")
	}
	return in, nil
}

func Convert(in Input) (Result, error) {
	normalized, err := Normalize(in)
	if err != nil {
		return Result{}, err
	}
	loc, _ := time.LoadLocation(normalized.Timezone)
	hour, minute, second := 0, 0, 0
	if normalized.TimeAccuracy == AccuracyExact || normalized.TimeAccuracy == AccuracyApproximate {
		hour, minute, second, _ = clockParts(normalized.Time)
	}
	solar, lunar, err := convertPair(normalized, hour, minute, second)
	if err != nil {
		return Result{}, err
	}
	month := lunar.GetMonth()
	isLeap := month < 0
	if month < 0 {
		month = -month
	}
	ganZhi := GanZhi{
		Year: lunar.GetYearInGanZhi(), Month: lunar.GetMonthInGanZhi(),
		Day: lunar.GetDayInGanZhi(), Basis: GanZhiBasis,
	}
	result := Result{
		Input:     normalized,
		SolarDate: Date{Year: solar.GetYear(), Month: solar.GetMonth(), Day: solar.GetDay()},
		LunarDate: LunarDate{Year: lunar.GetYear(), Month: month, Day: lunar.GetDay(), IsLeapMonth: isLeap},
		GanZhi:    ganZhi,
		Warnings:  []string{},
		Provenance: Provenance{
			AlgorithmVersion: AlgorithmVersion, RuleVersion: RuleVersion,
			CalendarLibrary: LibraryVersion, TimezoneData: TimezoneSource, SolarTermZone: "UTC+08:00",
		},
	}

	if normalized.TimeAccuracy == AccuracyExact {
		instant, err := resolveExactInstant(loc, normalized, normalized.Time)
		if err != nil {
			if errors.Is(err, ErrNonexistentLocalTime) {
				return Result{}, validation("所选时区的当地时间不存在（夏令时跳变），请核对出生时间和时区")
			}
			if errors.Is(err, ErrAmbiguousLocalTime) {
				return Result{}, validation("所选时区的当地时间存在两个可能时刻（夏令时回拨），请补充确认具体时刻")
			}
			return Result{}, err
		}
		abbreviation, offsetSeconds := instant.In(loc).Zone()
		dst := instant.In(loc).IsDST()
		result.Instant = &Instant{
			LocalDateTime: instant.In(loc).Format(time.RFC3339), UTC: instant.UTC().Format(time.RFC3339),
			Timezone: normalized.Timezone, OffsetSeconds: offsetSeconds, Abbreviation: abbreviation,
			DST: dst, JulianDay: solar.GetJulianDay(),
		}
		result.GanZhi.Time = lunar.GetTimeInGanZhi()
	}

	if term, ok := solarTermOnLocalDate(loc, result.SolarDate); ok {
		result.SolarTermOnDate = &term
	}
	if normalized.TimeAccuracy != AccuracyExact {
		result.Warnings = append(result.Warnings, accuracyWarning(normalized.TimeAccuracy))
	}
	return result, nil
}

func convertPair(in Input, hour, minute, second int) (solar *calendar.Solar, lunar *calendar.Lunar, err error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			solar, lunar = nil, nil
			err = validation("农历日期无效，或该月不是对应年份的闰月")
		}
	}()
	if in.CalendarType == CalendarLunar {
		month := in.Month
		if in.IsLeapMonth {
			month = -month
		}
		lunar = calendar.NewLunar(in.Year, month, in.Day, hour, minute, second)
		return lunar.GetSolar(), lunar, nil
	}
	solar = calendar.NewSolar(in.Year, in.Month, in.Day, hour, minute, second)
	return solar, calendar.NewLunarFromSolar(solar), nil
}

func resolveExactInstant(loc *time.Location, in Input, localTime string) (time.Time, error) {
	h, m, s, _ := clockParts(localTime)
	primary := time.Date(in.Year, time.Month(in.Month), in.Day, h, m, s, 0, loc)
	desiredH, desiredM, desiredS := h, m, s
	if in.CalendarType == CalendarLunar {
		// The lunar-to-solar civil date is the local calendar date used to resolve
		// the instant. Re-read it from the already converted pair.
		solar, _, err := convertPair(in, h, m, s)
		if err != nil {
			return time.Time{}, err
		}
		primary = time.Date(solar.GetYear(), time.Month(solar.GetMonth()), solar.GetDay(), h, m, s, 0, loc)
		desiredH, desiredM, desiredS = h, m, s
	}
	if !sameClock(primary, desiredH, desiredM, desiredS) {
		return time.Time{}, ErrNonexistentLocalTime
	}
	candidates := map[int64]time.Time{primary.UTC().Unix(): primary.UTC()}
	naive := time.Date(primary.Year(), primary.Month(), primary.Day(), h, m, s, 0, time.UTC).Unix()
	for offsetMinutes := -18 * 60; offsetMinutes <= 18*60; offsetMinutes += 15 {
		candidateUTC := time.Unix(naive-int64(offsetMinutes*60), 0).UTC()
		local := candidateUTC.In(loc)
		if local.Year() == primary.Year() && int(local.Month()) == int(primary.Month()) && local.Day() == primary.Day() &&
			sameClock(local, desiredH, desiredM, desiredS) {
			candidates[candidateUTC.Unix()] = candidateUTC
		}
	}
	if len(candidates) == 0 {
		return time.Time{}, ErrNonexistentLocalTime
	}
	if len(candidates) > 1 {
		return time.Time{}, ErrAmbiguousLocalTime
	}
	for _, candidate := range candidates {
		return candidate, nil
	}
	return time.Time{}, ErrNonexistentLocalTime
}

func sameClock(t time.Time, hour, minute, second int) bool {
	return t.Hour() == hour && t.Minute() == minute && t.Second() == second
}

func normalizeClock(value string) (string, error) {
	matches := clockPattern.FindStringSubmatch(value)
	if matches == nil {
		return "", errors.New("invalid clock")
	}
	hour, minute := matches[1], matches[2]
	second := matches[3]
	if second == "" {
		second = "00"
	}
	return hour + ":" + minute + ":" + second, nil
}

func clockParts(value string) (int, int, int, error) {
	normalized, err := normalizeClock(value)
	if err != nil {
		return 0, 0, 0, err
	}
	parts := strings.Split(normalized, ":")
	hour, _ := strconv.Atoi(parts[0])
	minute, _ := strconv.Atoi(parts[1])
	second, _ := strconv.Atoi(parts[2])
	return hour, minute, second, nil
}

func validShichen(value string) bool {
	for _, candidate := range shichenOrder {
		if value == candidate {
			return true
		}
	}
	return false
}

func accuracyWarning(accuracy string) string {
	switch accuracy {
	case AccuracyApproximate:
		return "出生时间为约数，未生成精确 UTC 时刻、时区偏移、夏令时判定和时辰干支；不把录入时间当作已确认的精确时刻。"
	case AccuracyRange:
		return "仅提供出生时间范围，未生成单一 UTC 时刻、时区偏移、夏令时判定和时辰干支；依赖具体时刻的计算需提示不确定性。"
	case AccuracyShichen:
		return "仅知道出生时辰，未生成具体 UTC 时刻、时区偏移和夏令时判定；不将时辰换算成默认钟点。"
	default:
		return "出生时间未知，未生成 UTC 时刻、时区偏移、夏令时判定和时辰干支；不将 12:00 或其他默认值当作真实时间。"
	}
}

func validation(format string, args ...any) error {
	return &ValidationError{Message: fmt.Sprintf(format, args...)}
}
