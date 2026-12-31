package bazi

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"
	_ "time/tzdata"

	"github.com/6tail/lunar-go/LunarUtil"
	lunar "github.com/6tail/lunar-go/calendar"

	core "mingli.local/platform/pkg/core/calendar"
)

const (
	minYear      = 1900
	maxYear      = 2100
	dateLayout   = "2006-01-02"
	clockPattern = `^([01]\d|2[0-3]):([0-5]\d)(?::([0-5]\d))?$`
)

var (
	clockRegexp = regexp.MustCompile(clockPattern)
	stems       = []string{"甲", "乙", "丙", "丁", "戊", "己", "庚", "辛", "壬", "癸"}
	branches    = []string{"子", "丑", "寅", "卯", "辰", "巳", "午", "未", "申", "酉", "戌", "亥"}

	// 十二“节”与月支（0=子）。立春起寅月，不用中气换月。
	jieToMonthBranch = map[string]int{
		"立春": 2, "惊蛰": 3, "清明": 4, "立夏": 5, "芒种": 6, "小暑": 7,
		"立秋": 8, "白露": 9, "寒露": 10, "立冬": 11, "大雪": 0, "小寒": 1,
	}

	// 五虎遁：甲己起丙寅，乙庚起戊寅，丙辛起庚寅，丁壬起壬寅，戊癸起甲寅。
	fiveTigerStart = []int{2, 4, 6, 8, 0}
)

type parsedInput struct {
	normalized Input
	date       time.Time
	hour       int
	minute     int
	second     int
	zi         ZiHourMode
	basis      TimeBasis
}

type termRecord struct {
	name    string
	instant time.Time
	year    int
}

// Calculate computes one preview chart. All rules and versions are returned in
// the result; no persistence or environment-dependent defaults are used.
func Calculate(input Input) (Result, error) {
	parsed, err := normalizeInput(input)
	if err != nil {
		return Result{}, err
	}

	converted, err := core.Convert(core.Input{
		CalendarType: core.CalendarGregorian,
		Year:         parsed.date.Year(),
		Month:        int(parsed.date.Month()),
		Day:          parsed.date.Day(),
		TimeAccuracy: core.AccuracyExact,
		Time:         parsed.normalized.Time,
		Timezone:     parsed.normalized.Timezone,
	})
	if err != nil {
		return Result{}, err
	}
	if converted.Instant == nil {
		return Result{}, fmt.Errorf("calendar conversion returned no exact instant")
	}
	utc, err := time.Parse(time.RFC3339, converted.Instant.UTC)
	if err != nil {
		return Result{}, fmt.Errorf("parse converted UTC instant: %w", err)
	}
	loc, err := time.LoadLocation(parsed.normalized.Timezone)
	if err != nil {
		return Result{}, fmt.Errorf("load timezone: %w", err)
	}

	civilWall := time.Date(parsed.date.Year(), parsed.date.Month(), parsed.date.Day(), parsed.hour, parsed.minute, parsed.second, 0, time.UTC)
	correctionSeconds, equationSeconds, boundaryWall, err := boundaryClock(parsed, civilWall, utc, converted.Instant.OffsetSeconds)
	if err != nil {
		return Result{}, err
	}

	yearBoundary, monthBoundary, solarYear, monthBranchIndex, err := resolveYearMonth(utc)
	if err != nil {
		return Result{}, err
	}
	yearGanIndex := mod(solarYear-4, 10)
	yearZhiIndex := mod(solarYear-4, 12)
	monthStemIndex := (fiveTigerStart[yearGanIndex%5] + mod(monthBranchIndex-2, 12)) % 10
	yearGanZhi := stems[yearGanIndex] + branches[yearZhiIndex]
	monthGanZhi := stems[monthStemIndex] + branches[monthBranchIndex]

	dayGanZhi, timeGanZhi, err := resolveDayTime(boundaryWall, parsed.zi)
	if err != nil {
		return Result{}, err
	}

	chart := buildChart(yearGanZhi, monthGanZhi, dayGanZhi, timeGanZhi)
	profile := PreviewProfile()

	notices := []string{
		"仅提供四柱、藏干、十神、纳音、十二长生、空亡、透干与干支关系等排盘事实；不判断旺衰、格局、喜用、调候和特殊格局。",
		"年/月柱按 R1 节气的绝对时刻比较；平太阳时/真太阳时只改变日柱/时柱使用的边界钟，不移动出生时刻相对交节的绝对位置。",
	}

	return Result{
		SchemaVersion: SchemaVersion,
		Profile:       profile,
		Input:         parsed.normalized,
		Time: TimeInfo{
			CivilDateTime:         converted.Instant.LocalDateTime,
			UTCInstant:            converted.Instant.UTC,
			Timezone:              parsed.normalized.Timezone,
			OffsetSeconds:         converted.Instant.OffsetSeconds,
			DST:                   converted.Instant.DST,
			BoundaryClock:         boundaryWall.Format("2006-01-02 15:04:05"),
			TimeBasis:             string(parsed.basis),
			BoundaryClockBasis:    string(parsed.basis),
			ZiHourMode:            string(parsed.zi),
			CorrectionSeconds:     correctionSeconds,
			EquationOfTimeSeconds: equationSeconds,
			YearBoundaryTerm:      termInfo(yearBoundary, loc),
			MonthBoundaryTerm:     termInfo(monthBoundary, loc),
			SolarTermZone:         converted.Provenance.SolarTermZone,
		},
		Chart:   chart,
		Notices: notices,
	}, nil
}

func normalizeInput(input Input) (parsedInput, error) {
	dateText := strings.TrimSpace(input.Date)
	parsedDate, err := time.Parse(dateLayout, dateText)
	if err != nil || parsedDate.Format(dateLayout) != dateText {
		return parsedInput{}, validation("出生日期格式应为 YYYY-MM-DD，且必须是有效日期")
	}
	if parsedDate.Year() < minYear || parsedDate.Year() > maxYear {
		return parsedInput{}, validation("出生日期需在 %d-01-01 至 %d-12-31 之间", minYear, maxYear)
	}

	clockText := strings.TrimSpace(input.Time)
	matches := clockRegexp.FindStringSubmatch(clockText)
	if matches == nil {
		return parsedInput{}, validation("出生时间格式应为 HH:MM 或 HH:MM:SS")
	}
	hour, _ := strconv.Atoi(matches[1])
	minute, _ := strconv.Atoi(matches[2])
	second := 0
	if matches[3] != "" {
		second, _ = strconv.Atoi(matches[3])
	}
	normalizedTime := fmt.Sprintf("%02d:%02d:%02d", hour, minute, second)

	timezone := strings.TrimSpace(input.Timezone)
	if timezone == "" {
		return parsedInput{}, validation("请填写有效的 IANA 时区，例如 Asia/Shanghai")
	}

	zi := ZiHourMode(strings.ToUpper(strings.TrimSpace(input.ZiHourMode)))
	if zi == "" {
		zi = ZiModeA
	}
	if zi != ZiModeA && zi != ZiModeB && zi != ZiModeC {
		return parsedInput{}, validation("子时换日规则只能为 A、B 或 C")
	}

	basis := TimeBasis(strings.ToLower(strings.TrimSpace(input.TimeBasis)))
	if basis == "" {
		basis = TimeBasisCivil
	}
	if basis != TimeBasisCivil && basis != TimeBasisMeanSolar && basis != TimeBasisTrueSolar {
		return parsedInput{}, validation("时间口径只能为民用时间、平太阳时或真太阳时")
	}

	var longitude *float64
	if input.Longitude != nil {
		value := *input.Longitude
		if math.IsNaN(value) || math.IsInf(value, 0) || value < -180 || value > 180 {
			return parsedInput{}, validation("经度需为 -180 至 180 之间的数值")
		}
		longitude = &value
	}
	if basis != TimeBasisCivil && longitude == nil {
		return parsedInput{}, validation("选择平太阳时或真太阳时后，必须填写出生地经度")
	}

	return parsedInput{
		normalized: Input{
			Date:       dateText,
			Time:       normalizedTime,
			Timezone:   timezone,
			Longitude:  longitude,
			ZiHourMode: string(zi),
			TimeBasis:  string(basis),
		},
		date:   parsedDate,
		hour:   hour,
		minute: minute,
		second: second,
		zi:     zi,
		basis:  basis,
	}, nil
}

// boundaryClock builds the wall-clock reading used for day/hour boundaries.
// Year/month always use the absolute instant; only day/hour use this clock.
func boundaryClock(parsed parsedInput, civilWall, utc time.Time, offsetSeconds int) (int, int, time.Time, error) {
	if parsed.basis == TimeBasisCivil {
		return 0, 0, civilWall, nil
	}
	if parsed.normalized.Longitude == nil {
		return 0, 0, time.Time{}, validation("选择太阳时口径后必须提供经度")
	}
	equationSeconds := 0.0
	if parsed.basis == TimeBasisTrueSolar {
		equationSeconds = equationOfTimeSeconds(utc)
	}
	correction := *parsed.normalized.Longitude/15.0*3600.0 - float64(offsetSeconds) + equationSeconds
	correctionSeconds := int(math.Round(correction))
	equationRounded := int(math.Round(equationSeconds))
	return correctionSeconds, equationRounded, civilWall.Add(time.Duration(correctionSeconds) * time.Second), nil
}

// equationOfTimeSeconds returns the NOAA approximation of apparent minus mean
// solar time, in seconds, evaluated at the UTC instant. This preview algorithm
// is not a domain-approved solar-time standard.
func equationOfTimeSeconds(utc time.Time) float64 {
	dayOfYear := float64(utc.YearDay())
	hour := float64(utc.Hour()) + float64(utc.Minute())/60 + float64(utc.Second())/3600
	gamma := 2 * math.Pi / 365.0 * (dayOfYear - 1 + (hour-12)/24)
	minutes := 229.18 * (0.000075 + 0.001868*math.Cos(gamma) - 0.032077*math.Sin(gamma) - 0.014615*math.Cos(2*gamma) - 0.040849*math.Sin(2*gamma))
	return minutes * 60
}

func resolveYearMonth(utc time.Time) (termRecord, termRecord, int, int, error) {
	var (
		yearBoundary  termRecord
		monthBoundary termRecord
		monthBranch   int
		foundLichun   bool
		foundJie      bool
	)
	for year := utc.Year() - 2; year <= utc.Year()+2; year++ {
		terms, err := core.SolarTerms(year)
		if err != nil {
			return termRecord{}, termRecord{}, 0, 0, fmt.Errorf("load solar terms for %d: %w", year, err)
		}
		for _, term := range terms {
			record := termRecord{name: term.Name, instant: term.InstantUTC, year: year}
			if term.InstantUTC.After(utc) {
				continue
			}
			if term.Name == "立春" && (!foundLichun || term.InstantUTC.After(yearBoundary.instant)) {
				yearBoundary = record
				foundLichun = true
			}
			if branch, ok := jieToMonthBranch[term.Name]; ok && (!foundJie || term.InstantUTC.After(monthBoundary.instant)) {
				monthBoundary = record
				monthBranch = branch
				foundJie = true
			}
		}
	}
	if !foundLichun || !foundJie {
		return termRecord{}, termRecord{}, 0, 0, fmt.Errorf("solar term data did not contain the required Lichun/month boundary")
	}
	return yearBoundary, monthBoundary, yearBoundary.year, monthBranch, nil
}

func resolveDayTime(boundary time.Time, zi ZiHourMode) (day string, timeGanZhi string, err error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			err = fmt.Errorf("calculate day/hour pillars: %v", recovered)
		}
	}()
	solar := lunar.NewSolar(boundary.Year(), int(boundary.Month()), boundary.Day(), boundary.Hour(), boundary.Minute(), boundary.Second())
	lunarDate := lunar.NewLunarFromSolar(solar)

	var timeGan string
	switch zi {
	case ZiModeA:
		day = lunarDate.GetDayInGanZhiExact()
		timeGan = lunarDate.GetTimeGan()
	case ZiModeC:
		day = lunarDate.GetDayInGanZhiExact2()
		timeGan = lunarDate.GetTimeGan()
	case ZiModeB:
		day = lunarDate.GetDayInGanZhiExact2()
		dayGanIndex := lunarDate.GetDayGanIndexExact2()
		timeZhiIndex := lunarDate.GetTimeZhiIndex()
		timeGanIndex := (dayGanIndex%5*2 + timeZhiIndex) % 10
		timeGan = LunarUtil.GAN[timeGanIndex+1]
	default:
		return "", "", fmt.Errorf("unsupported zi-hour mode %q", zi)
	}
	return day, timeGan + lunarDate.GetTimeZhi(), nil
}

func termInfo(term termRecord, loc *time.Location) TermInfo {
	return TermInfo{
		Name:          term.name,
		InstantUTC:    term.instant.UTC().Format(time.RFC3339),
		LocalDateTime: term.instant.In(loc).Format(time.RFC3339),
	}
}

func mod(value, base int) int {
	result := value % base
	if result < 0 {
		result += base
	}
	return result
}

func splitGanZhi(value string) (string, string) {
	runes := []rune(value)
	if len(runes) < 2 {
		return "", ""
	}
	return string(runes[0]), string(runes[1])
}
