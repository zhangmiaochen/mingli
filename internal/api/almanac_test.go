package api_test

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

type almanacDayResponse struct {
	Date              string `json:"date"`
	Available         bool   `json:"available"`
	Status            string `json:"status"`
	SchemaVersion     string `json:"schemaVersion"`
	Notice            string `json:"notice"`
	CalendarNotice    string `json:"calendarNotice"`
	UnavailableReason string `json:"unavailableReason"`
	Source            struct {
		Name       string `json:"name"`
		URL        string `json:"url"`
		License    string `json:"license"`
		Commit     string `json:"commit"`
		Conversion string `json:"conversion"`
	} `json:"source"`
	Range struct {
		From string `json:"from"`
		To   string `json:"to"`
		Days int    `json:"days"`
	} `json:"range"`
	Calendar struct {
		SolarDate struct {
			Year  int `json:"year"`
			Month int `json:"month"`
			Day   int `json:"day"`
		} `json:"solarDate"`
		LunarDate struct {
			Year        int  `json:"year"`
			Month       int  `json:"month"`
			Day         int  `json:"day"`
			IsLeapMonth bool `json:"isLeapMonth"`
		} `json:"lunarDate"`
		GanZhi struct {
			Year  string `json:"year"`
			Month string `json:"month"`
			Day   string `json:"day"`
		} `json:"ganZhi"`
		Warnings []string `json:"warnings"`
	} `json:"calendar"`
	Almanac *struct {
		Date    string `json:"date"`
		WeekDay string `json:"weekDay"`
		Lunar   struct {
			Year        int    `json:"year"`
			YearGanzhi  string `json:"yearGanzhi"`
			Zodiac      string `json:"zodiac"`
			Month       int    `json:"month"`
			Day         int    `json:"day"`
			IsLeapMonth bool   `json:"isLeapMonth"`
			MonthName   string `json:"monthName"`
			DayName     string `json:"dayName"`
		} `json:"lunar"`
		DayGanzhi struct {
			Full  string `json:"full"`
			Nayin string `json:"nayin"`
		} `json:"dayGanzhi"`
		MonthGanzhi struct {
			Full string `json:"full"`
		} `json:"monthGanzhi"`
		SolarTerm struct {
			Name     string `json:"name"`
			NextName string `json:"nextName"`
			NextDate string `json:"nextDate"`
		} `json:"solarTerm"`
		ZodiacClash    string `json:"zodiacClash"`
		ClashDirection string `json:"clashDirection"`
		ClashDetail    string `json:"clashDetail"`
		TwelveOfficer  struct {
			Name         string `json:"name"`
			God          string `json:"god"`
			IsYellowRoad bool   `json:"isYellowRoad"`
		} `json:"twelveOfficer"`
		PengTaboo         string            `json:"pengTaboo"`
		Auspicious        []string          `json:"auspicious"`
		Inauspicious      []string          `json:"inauspicious"`
		GoodGods          []string          `json:"goodGods"`
		BadGods           []string          `json:"badGods"`
		AuspiciousHours   []string          `json:"auspiciousHours"`
		InauspiciousHours []string          `json:"inauspiciousHours"`
		HourGanzhi        map[string]string `json:"hourGanzhi"`
		LuckyDirection    map[string]string `json:"luckyDirection"`
		TodayLevel        int               `json:"todayLevel"`
		TodayLevelName    string            `json:"todayLevelName"`
		MoonPhase         struct {
			Name string `json:"name"`
			Desc string `json:"desc"`
		} `json:"moonPhase"`
	} `json:"almanac"`
}

func loginAlmanacUser(t *testing.T, env *testEnv) *http.Client {
	t.Helper()
	admin, csrf := env.adminLogin()
	env.createUser(admin, csrf, "almanac@example.test", "CandidatePassw0rd-2026!", "黄历测试用户", []string{"user"})
	user, _ := env.userLogin("almanac@example.test", "CandidatePassw0rd-2026!", "user")
	return user
}

func TestAlmanacDayRequiresSession(t *testing.T) {
	env := newTestEnv(t)
	anon := newClient(t)
	status, body := env.do(anon, http.MethodGet, "/api/v1/almanac/day?date=2026-05-01", nil, "", nil)
	expectError(t, status, body, http.StatusUnauthorized, "unauthenticated")
}

func TestAlmanacDayValidatesDate(t *testing.T) {
	env := newTestEnv(t)
	user := loginAlmanacUser(t, env)

	cases := []struct {
		name  string
		query string
	}{
		{"missing", ""},
		{"bad separator", "date=2026/05/01"},
		{"not zero padded", "date=2026-5-1"},
		{"impossible date", "date=2026-02-30"},
		{"before calendar range", "date=1899-12-31"},
		{"after calendar range", "date=2101-01-01"},
		{"garbage", "date=not-a-date"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			status, body := env.do(user, http.MethodGet, "/api/v1/almanac/day?"+tc.query, nil, "", nil)
			expectError(t, status, body, http.StatusUnprocessableEntity, "validation_failed")
		})
	}
}

func TestAlmanacDayReturnsCalendarAndReferencePreview(t *testing.T) {
	env := newTestEnv(t)
	user := loginAlmanacUser(t, env)

	status, body := env.do(user, http.MethodGet, "/api/v1/almanac/day?date=2026-05-01", nil, "", nil)
	if status != http.StatusOK {
		t.Fatalf("almanac day: %d %s", status, body)
	}
	payload := decode[almanacDayResponse](t, body)
	if payload.Date != "2026-05-01" || !payload.Available || payload.Status != "reference-preview" {
		t.Fatalf("unexpected envelope: date=%q available=%v status=%q", payload.Date, payload.Available, payload.Status)
	}
	if payload.SchemaVersion != "mingli-almanac-seed-v1" || payload.Source.Name != "donma/LunarData" ||
		payload.Source.License != "MIT" || len(payload.Source.Commit) != 40 || payload.Source.Conversion != "OpenCC t2s" {
		t.Fatalf("unexpected source: %+v / %q", payload.Source, payload.SchemaVersion)
	}
	if payload.Range.From != "2025-01-01" || payload.Range.To != "2026-12-31" || payload.Range.Days != 730 {
		t.Fatalf("unexpected range: %+v", payload.Range)
	}
	if payload.Notice == "" || !strings.Contains(payload.Notice, "未经领域审核") {
		t.Fatalf("notice missing review limit: %q", payload.Notice)
	}
	if payload.CalendarNotice == "" || !strings.Contains(payload.CalendarNotice, "日期级") {
		t.Fatalf("calendar notice missing month-ganzhi boundary: %q", payload.CalendarNotice)
	}
	if payload.UnavailableReason != "" {
		t.Fatalf("available day has unavailableReason: %q", payload.UnavailableReason)
	}

	if payload.Calendar.SolarDate.Year != 2026 || payload.Calendar.SolarDate.Month != 5 || payload.Calendar.SolarDate.Day != 1 {
		t.Fatalf("calendar solar date = %+v", payload.Calendar.SolarDate)
	}
	if payload.Calendar.LunarDate.Year != 2026 || payload.Calendar.LunarDate.Month != 3 ||
		payload.Calendar.LunarDate.Day != 15 || payload.Calendar.LunarDate.IsLeapMonth {
		t.Fatalf("calendar lunar date = %+v", payload.Calendar.LunarDate)
	}
	if payload.Calendar.GanZhi.Year != "丙午" || payload.Calendar.GanZhi.Month != "壬辰" || payload.Calendar.GanZhi.Day != "乙亥" {
		t.Fatalf("calendar ganzhi = %+v", payload.Calendar.GanZhi)
	}
	if len(payload.Calendar.Warnings) != 0 {
		t.Fatalf("unexpected calendar warnings: %v", payload.Calendar.Warnings)
	}

	day := payload.Almanac
	if day == nil {
		t.Fatal("almanac payload is nil for an in-range date")
	}
	if day.Date != "2026-05-01" || day.WeekDay != "星期五" {
		t.Fatalf("unexpected reference date: %+v", day)
	}
	if day.Lunar.Year != 2026 || day.Lunar.YearGanzhi != "丙午" || day.Lunar.Zodiac != "马" ||
		day.Lunar.Month != 3 || day.Lunar.Day != 15 || day.Lunar.IsLeapMonth ||
		day.Lunar.MonthName != "三月大" || day.Lunar.DayName != "十五" {
		t.Fatalf("unexpected reference lunar: %+v", day.Lunar)
	}
	if day.DayGanzhi.Full != "乙亥" || day.DayGanzhi.Nayin != "山头火" || day.MonthGanzhi.Full != "壬辰" {
		t.Fatalf("unexpected reference ganzhi: day=%+v month=%+v", day.DayGanzhi, day.MonthGanzhi)
	}
	if day.SolarTerm.Name != "谷雨" || day.SolarTerm.NextName != "立夏" || day.SolarTerm.NextDate != "2026-05-05" {
		t.Fatalf("unexpected reference solar term: %+v", day.SolarTerm)
	}
	if day.ZodiacClash != "蛇" || day.ClashDirection != "西方" || day.ClashDetail != "猪日冲蛇" {
		t.Fatalf("unexpected reference clash: %q %q %q", day.ZodiacClash, day.ClashDirection, day.ClashDetail)
	}
	if day.TwelveOfficer.Name != "危" || day.TwelveOfficer.God != "玉堂" || day.TwelveOfficer.IsYellowRoad {
		t.Fatalf("unexpected reference officer: %+v", day.TwelveOfficer)
	}
	if !containsString(day.Auspicious, "安床") || !containsString(day.Inauspicious, "嫁娶") {
		t.Fatalf("unexpected yi/ji: %v / %v", day.Auspicious, day.Inauspicious)
	}
	if !containsString(day.GoodGods, "天贵") || !containsString(day.BadGods, "天贼") {
		t.Fatalf("unexpected gods: %v / %v", day.GoodGods, day.BadGods)
	}
	if !containsString(day.AuspiciousHours, "丑") || !containsString(day.InauspiciousHours, "子") {
		t.Fatalf("unexpected hours: %v / %v", day.AuspiciousHours, day.InauspiciousHours)
	}
	if day.HourGanzhi["丑"] != "丁丑" || day.LuckyDirection["喜神"] != "西北" {
		t.Fatalf("unexpected maps: hours=%v directions=%v", day.HourGanzhi, day.LuckyDirection)
	}
	if day.PengTaboo != "乙不栽植 千株不长,亥不嫁娶 不利新郎" || day.TodayLevel != -1 || day.TodayLevelName != "无" {
		t.Fatalf("unexpected taboo/level: taboo=%q level=%d name=%q", day.PengTaboo, day.TodayLevel, day.TodayLevelName)
	}
	if day.MoonPhase.Name != "望月" || !strings.Contains(day.MoonPhase.Desc, "满月") {
		t.Fatalf("unexpected moon phase: %+v", day.MoonPhase)
	}

	// The preview is user-specific session data and must not be cached.
	request, err := http.NewRequest(http.MethodGet, env.server.URL+"/api/v1/almanac/day?date=2026-05-01", nil)
	if err != nil {
		t.Fatalf("build cache check request: %v", err)
	}
	response, err := user.Do(request)
	if err != nil {
		t.Fatalf("cache check request: %v", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("cache check status = %d", response.StatusCode)
	}
	if got := response.Header.Get("Cache-Control"); got != "private, no-store" {
		t.Fatalf("Cache-Control = %q, want private, no-store", got)
	}
	if _, err := io.Copy(io.Discard, response.Body); err != nil {
		t.Fatalf("drain cache check body: %v", err)
	}
}

func TestAlmanacDayOutsideSeedReturnsCalendarOnly(t *testing.T) {
	env := newTestEnv(t)
	user := loginAlmanacUser(t, env)

	cases := []struct {
		date           string
		wantLunarYear  int
		wantLunarMonth int
		wantLunarDay   int
	}{
		{"2024-05-01", 2024, 3, 23},
		{"2024-12-31", 2024, 12, 1},
		{"2027-01-01", 2026, 11, 24},
		{"1900-01-01", 1899, 12, 1},
		{"2100-12-31", 2100, 12, 1},
	}
	for _, tc := range cases {
		t.Run(tc.date, func(t *testing.T) {
			status, body := env.do(user, http.MethodGet, "/api/v1/almanac/day?date="+tc.date, nil, "", nil)
			if status != http.StatusOK {
				t.Fatalf("out-of-range day: %d %s", status, body)
			}
			if !strings.Contains(string(body), `"almanac":null`) {
				t.Fatalf("out-of-range response should contain almanac:null: %s", body)
			}
			payload := decode[almanacDayResponse](t, body)
			if payload.Available || payload.Almanac != nil {
				t.Fatalf("out-of-range date unexpectedly available: available=%v", payload.Available)
			}
			if payload.Date != tc.date || payload.Status != "reference-preview" || payload.Notice == "" || payload.CalendarNotice == "" {
				t.Fatalf("unexpected out-of-range envelope: %+v", payload)
			}
			if !strings.Contains(payload.UnavailableReason, "2025-01-01") || !strings.Contains(payload.UnavailableReason, "2026-12-31") {
				t.Fatalf("unavailableReason missing reference range: %q", payload.UnavailableReason)
			}
			if payload.Calendar.LunarDate.Year != tc.wantLunarYear || payload.Calendar.LunarDate.Month != tc.wantLunarMonth ||
				payload.Calendar.LunarDate.Day != tc.wantLunarDay {
				t.Fatalf(
					"lunar date = %d/%d/%d, want %d/%d/%d",
					payload.Calendar.LunarDate.Year, payload.Calendar.LunarDate.Month, payload.Calendar.LunarDate.Day,
					tc.wantLunarYear, tc.wantLunarMonth, tc.wantLunarDay,
				)
			}
		})
	}
}

func TestAlmanacDayBoundariesAndLeapMonth(t *testing.T) {
	env := newTestEnv(t)
	user := loginAlmanacUser(t, env)

	for _, date := range []string{"2025-01-01", "2025-07-25", "2026-12-31"} {
		status, body := env.do(user, http.MethodGet, "/api/v1/almanac/day?date="+date, nil, "", nil)
		if status != http.StatusOK {
			t.Fatalf("%s: %d %s", date, status, body)
		}
		payload := decode[almanacDayResponse](t, body)
		if !payload.Available || payload.Almanac == nil {
			t.Fatalf("%s should be available", date)
		}
		if date == "2025-07-25" {
			if !payload.Almanac.Lunar.IsLeapMonth || payload.Almanac.Lunar.Month != 6 || payload.Almanac.Lunar.MonthName != "闰六月小" {
				t.Fatalf("leap-month payload = %+v", payload.Almanac.Lunar)
			}
		}
	}
	// The upstream 2025/2026 Jan 1-4 next-term date metadata bug was normalized.
	status, body := env.do(user, http.MethodGet, "/api/v1/almanac/day?date=2026-01-01", nil, "", nil)
	if status != http.StatusOK {
		t.Fatalf("2026-01-01: %d %s", status, body)
	}
	payload := decode[almanacDayResponse](t, body)
	if payload.Almanac == nil || payload.Almanac.SolarTerm.NextName != "小寒" || payload.Almanac.SolarTerm.NextDate != "2026-01-05" {
		t.Fatalf("2026-01-01 next term = %+v", payload.Almanac)
	}
}

func containsString(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}
