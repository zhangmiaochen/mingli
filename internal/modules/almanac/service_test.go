package almanac

import (
	"strings"
	"testing"
	"time"
)

func TestSeedMetadataAndFullCoverage(t *testing.T) {
	service, err := NewService()
	if err != nil {
		t.Fatalf("NewService: %v", err)
	}
	meta := service.Meta()
	if meta.SchemaVersion != SchemaVersion {
		t.Fatalf("schema = %q", meta.SchemaVersion)
	}
	if meta.Source.Name != "donma/LunarData" || meta.Source.License != "MIT" ||
		len(meta.Source.Commit) != 40 || meta.Source.Conversion != "OpenCC t2s" {
		t.Fatalf("unexpected source: %+v", meta.Source)
	}
	if meta.Range.From != "2025-01-01" || meta.Range.To != "2026-12-31" || meta.Range.Days != 730 {
		t.Fatalf("unexpected range: %+v", meta.Range)
	}
	if !strings.Contains(meta.Notice, "2025–2026") || !strings.Contains(meta.Notice, "未经领域审核") {
		t.Fatalf("notice missing scope/review limits: %q", meta.Notice)
	}

	from, _ := time.Parse(dateLayout, meta.Range.From)
	to, _ := time.Parse(dateLayout, meta.Range.To)
	count := 0
	for day := from; !day.After(to); day = day.AddDate(0, 0, 1) {
		if _, ok := service.Day(day.Format(dateLayout)); !ok {
			t.Fatalf("missing seed date %s", day.Format(dateLayout))
		}
		count++
	}
	if count != 730 {
		t.Fatalf("iterated days = %d, want 730", count)
	}
	if _, ok := service.Day("2024-12-31"); ok {
		t.Fatal("unexpected seed day before range")
	}
	if _, ok := service.Day("2027-01-01"); ok {
		t.Fatal("unexpected seed day after range")
	}
}

func TestLeapMonthAndSimplifiedText(t *testing.T) {
	service, err := NewService()
	if err != nil {
		t.Fatalf("NewService: %v", err)
	}
	meta := service.Meta()
	from, _ := time.Parse(dateLayout, meta.Range.From)
	to, _ := time.Parse(dateLayout, meta.Range.To)
	leapDays := 0
	firstLeap, lastLeap := "", ""
	for day := from; !day.After(to); day = day.AddDate(0, 0, 1) {
		value, ok := service.Day(day.Format(dateLayout))
		if !ok {
			t.Fatalf("missing seed date %s", day.Format(dateLayout))
		}
		if value.Lunar.IsLeapMonth {
			if value.Lunar.Month != 6 {
				t.Fatalf("leap day %s has month %d, want 6", value.Date, value.Lunar.Month)
			}
			leapDays++
			if firstLeap == "" {
				firstLeap = value.Date
			}
			lastLeap = value.Date
		}
	}
	if leapDays != 29 || firstLeap != "2025-07-25" || lastLeap != "2025-08-22" {
		t.Fatalf("leap coverage = %d (%s..%s), want 29 days 2025-07-25..2025-08-22", leapDays, firstLeap, lastLeap)
	}

	leap, _ := service.Day("2025-07-25")
	if leap.Lunar.MonthName != "闰六月小" || leap.Lunar.DayName != "初一" || leap.DayGanzhi.Full != "乙未" {
		t.Fatalf("unexpected leap-day payload: %+v", leap)
	}
	if !strings.Contains(leap.SolarTerm.Name, "大暑") {
		t.Fatalf("leap day term = %q", leap.SolarTerm.Name)
	}
}

func TestRepresentativeAlmanacFieldsAreSimplified(t *testing.T) {
	service, err := NewService()
	if err != nil {
		t.Fatalf("NewService: %v", err)
	}
	day, ok := service.Day("2026-05-01")
	if !ok {
		t.Fatal("2026-05-01 missing")
	}
	if day.WeekDay != "星期五" || day.Season != "季春" || day.WesternZodiac != "金牛座" {
		t.Fatalf("unexpected civil fields: %+v", day)
	}
	if day.Lunar.YearGanzhi != "丙午" || day.Lunar.MonthName != "三月大" || day.Lunar.DayName != "十五" ||
		day.Lunar.IsLeapMonth || day.Lunar.Zodiac != "马" {
		t.Fatalf("unexpected lunar fields: %+v", day.Lunar)
	}
	if day.DayGanzhi.Full != "乙亥" || day.DayGanzhi.Nayin != "山头火" || day.MonthGanzhi.Full != "壬辰" {
		t.Fatalf("unexpected ganzhi: day=%+v month=%+v", day.DayGanzhi, day.MonthGanzhi)
	}
	if day.SolarTerm.Name != "谷雨" || day.SolarTerm.NextName != "立夏" || day.SolarTerm.NextDate != "2026-05-05" {
		t.Fatalf("unexpected solar term: %+v", day.SolarTerm)
	}
	if day.ZodiacClash != "蛇" || day.ClashDirection != "西方" || day.ClashDetail != "猪日冲蛇" ||
		day.ClashYearGanzhi != "己巳" {
		t.Fatalf("unexpected clash: %q %q %q %q", day.ZodiacClash, day.ClashDirection, day.ClashDetail, day.ClashYearGanzhi)
	}
	if day.TwelveOfficer.Name != "危" || day.TwelveOfficer.God != "玉堂" || day.TwelveOfficer.IsYellowRoad {
		t.Fatalf("unexpected officer: %+v", day.TwelveOfficer)
	}
	if day.TodayLevel != -1 || day.TodayLevelName != "无" || day.IsYellowRoad {
		t.Fatalf("unexpected day level: level=%d name=%q yellow=%v", day.TodayLevel, day.TodayLevelName, day.IsYellowRoad)
	}
	if day.TwentyEightMansion != "柳土獐" || day.FetalGod != "碓磨床外西南" {
		t.Fatalf("unexpected mansion/fetal god: %q %q", day.TwentyEightMansion, day.FetalGod)
	}
	if !contains(day.Auspicious, "安床") || !contains(day.Auspicious, "沐浴") {
		t.Fatalf("auspicious = %v", day.Auspicious)
	}
	if !contains(day.Inauspicious, "嫁娶") || !contains(day.Inauspicious, "开市") {
		t.Fatalf("inauspicious = %v", day.Inauspicious)
	}
	if !contains(day.GoodGods, "天贵") || !contains(day.BadGods, "天贼") {
		t.Fatalf("gods = %v / %v", day.GoodGods, day.BadGods)
	}
	if !contains(day.AuspiciousHours, "丑") || !contains(day.InauspiciousHours, "子") {
		t.Fatalf("hours = %v / %v", day.AuspiciousHours, day.InauspiciousHours)
	}
	if day.HourGanzhi["丑"] != "丁丑" || day.LuckyDirection["喜神"] != "西北" {
		t.Fatalf("hour/direction maps = %v / %v", day.HourGanzhi, day.LuckyDirection)
	}
	if day.PengTaboo != "乙不栽植 千株不长,亥不嫁娶 不利新郎" {
		t.Fatalf("pengTaboo = %q", day.PengTaboo)
	}
	if !contains(day.LuckyColors, "绿色") || !contains(day.UnluckyColors, "白色") ||
		!contains(day.LuckyNumbers, "3") || !contains(day.UnluckyNumbers, "4") {
		t.Fatalf("colors/numbers = %v %v %v %v", day.LuckyColors, day.UnluckyColors, day.LuckyNumbers, day.UnluckyNumbers)
	}
	if day.MoonPhase.Name != "望月" || !strings.Contains(day.MoonPhase.Desc, "满月") {
		t.Fatalf("moon phase = %+v", day.MoonPhase)
	}
}

func TestYearBoundaryNextTermMetadataIsNormalized(t *testing.T) {
	service, err := NewService()
	if err != nil {
		t.Fatalf("NewService: %v", err)
	}
	cases := []struct {
		date     string
		term     string
		nextName string
		nextDate string
	}{
		{"2025-01-01", "冬至", "小寒", "2025-01-05"},
		{"2025-01-04", "冬至", "小寒", "2025-01-05"},
		{"2026-01-01", "冬至", "小寒", "2026-01-05"},
		{"2026-01-04", "冬至", "小寒", "2026-01-05"},
		{"2026-01-05", "小寒", "大寒", "2026-01-20"},
		// 2027 is outside the seed; the provider's next-term value is kept.
		{"2026-12-31", "冬至", "小寒", "2027-01-05"},
	}
	for _, tc := range cases {
		day, ok := service.Day(tc.date)
		if !ok {
			t.Fatalf("%s missing", tc.date)
		}
		if day.SolarTerm.Name != tc.term || day.SolarTerm.NextName != tc.nextName || day.SolarTerm.NextDate != tc.nextDate {
			t.Fatalf("%s term = %+v, want %s / %s %s", tc.date, day.SolarTerm, tc.term, tc.nextName, tc.nextDate)
		}
	}
}

func contains(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}
