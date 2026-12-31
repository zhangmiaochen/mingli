package api_test

import (
	"io"
	"net/http"
	"strings"
	"testing"

	baziCore "mingli.local/platform/pkg/core/bazi"
)

func loginBaziUser(t *testing.T, env *testEnv) *http.Client {
	t.Helper()
	admin, csrf := env.adminLogin()
	env.createUser(admin, csrf, "bazi@example.test", "CandidatePassw0rd-2026!", "八字测试用户", []string{"user"})
	user, _ := env.userLogin("bazi@example.test", "CandidatePassw0rd-2026!", "user")
	return user
}

func baziRequest(date, clock, timezone, mode, basis string, longitude *float64) map[string]any {
	request := map[string]any{
		"date": date, "time": clock, "timezone": timezone, "ziHourMode": mode, "timeBasis": basis,
	}
	if longitude != nil {
		request["longitude"] = *longitude
	}
	return request
}

func TestBaziChartRequiresSession(t *testing.T) {
	env := newTestEnv(t)
	anon := newClient(t)
	status, body := env.do(anon, http.MethodPost, "/api/v1/bazi/chart", baziRequest("1988-02-15", "23:30", "Asia/Shanghai", "A", "civil", nil), "", nil)
	expectError(t, status, body, http.StatusUnauthorized, "unauthenticated")
}

func TestBaziChartValidatesInput(t *testing.T) {
	env := newTestEnv(t)
	user := loginBaziUser(t, env)
	outOfRangeLongitude := 181.0
	cases := []struct {
		name    string
		request map[string]any
	}{
		{"bad date", baziRequest("2024-02-30", "12:00", "Asia/Shanghai", "A", "civil", nil)},
		{"out of range", baziRequest("1899-12-31", "12:00", "Asia/Shanghai", "A", "civil", nil)},
		{"bad time", baziRequest("2024-02-04", "24:10", "Asia/Shanghai", "A", "civil", nil)},
		{"missing timezone", baziRequest("2024-02-04", "12:00", "", "A", "civil", nil)},
		{"bad timezone", baziRequest("2024-02-04", "12:00", "Mars/Olympus", "A", "civil", nil)},
		{"bad mode", baziRequest("2024-02-04", "12:00", "Asia/Shanghai", "D", "civil", nil)},
		{"bad basis", baziRequest("2024-02-04", "12:00", "Asia/Shanghai", "A", "unknown", nil)},
		{"true solar without longitude", baziRequest("2024-02-04", "12:00", "Asia/Shanghai", "A", "true_solar", nil)},
		{"mean solar without longitude", baziRequest("2024-02-04", "12:00", "Asia/Shanghai", "A", "mean_solar", nil)},
		{"longitude out of range", baziRequest("2024-02-04", "12:00", "Asia/Shanghai", "A", "true_solar", &outOfRangeLongitude)},
		{"DST gap", baziRequest("2024-03-10", "02:30", "America/New_York", "A", "civil", nil)},
		{"DST overlap", baziRequest("2024-11-03", "01:30", "America/New_York", "A", "civil", nil)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			status, body := env.do(user, http.MethodPost, "/api/v1/bazi/chart", tc.request, "", nil)
			expectError(t, status, body, http.StatusUnprocessableEntity, "validation_failed")
		})
	}
}

func TestBaziChartReturnsPreviewPillarsAndRules(t *testing.T) {
	env := newTestEnv(t)
	user := loginBaziUser(t, env)

	status, body := env.do(user, http.MethodPost, "/api/v1/bazi/chart",
		baziRequest("1988-02-15", "23:30", "Asia/Shanghai", "A", "civil", nil), "", nil)
	if status != http.StatusOK {
		t.Fatalf("bazi chart: %d %s", status, body)
	}
	payload := decode[baziCore.Result](t, body)
	if payload.SchemaVersion != baziCore.SchemaVersion || payload.Profile.ID != baziCore.ProfileID || payload.Profile.Status != "preview" {
		t.Fatalf("unexpected envelope: %+v", payload)
	}
	if payload.Input.Date != "1988-02-15" || payload.Input.Time != "23:30:00" || payload.Input.Timezone != "Asia/Shanghai" || payload.Input.ZiHourMode != "A" || payload.Input.TimeBasis != "civil" {
		t.Fatalf("unexpected input echo: %+v", payload.Input)
	}
	if payload.Chart.Year.GanZhi != "戊辰" || payload.Chart.Month.GanZhi != "甲寅" ||
		payload.Chart.Day.GanZhi != "辛丑" || payload.Chart.Time.GanZhi != "戊子" {
		t.Fatalf("unexpected pillars: %s %s %s %s", payload.Chart.Year.GanZhi, payload.Chart.Month.GanZhi, payload.Chart.Day.GanZhi, payload.Chart.Time.GanZhi)
	}
	if payload.Chart.DayMaster.Gan != "辛" || payload.Chart.DayMaster.WuXing != "金" {
		t.Fatalf("unexpected day master: %+v", payload.Chart.DayMaster)
	}
	if payload.Chart.MonthCommand.Zhi != "寅" || payload.Chart.MonthCommand.MainHiddenStem != "甲" || payload.Chart.MonthCommand.MainShiShen != "正财" {
		t.Fatalf("unexpected month command: %+v", payload.Chart.MonthCommand)
	}
	if len(payload.Chart.Relations) != 2 {
		t.Fatalf("unexpected relations: %+v", payload.Chart.Relations)
	}
	if payload.Time.CivilDateTime != "1988-02-15T23:30:00+08:00" || payload.Time.UTCInstant != "1988-02-15T15:30:00Z" ||
		payload.Time.BoundaryClock != "1988-02-15 23:30:00" || payload.Time.YearBoundaryTerm.Name != "立春" {
		t.Fatalf("unexpected time info: %+v", payload.Time)
	}
	if len(payload.Notices) == 0 || !strings.Contains(strings.Join(payload.Notices, " "), "不判断旺衰") {
		t.Fatalf("notices missing analysis limit: %v", payload.Notices)
	}

	// Mode B uses the current-day stem (丙子) with the current-day pillar
	// (庚子), while mode C keeps 庚子 but uses the next-day stem (戊子).
	modeBStatus, modeBBody := env.do(user, http.MethodPost, "/api/v1/bazi/chart",
		baziRequest("1988-02-15", "23:30", "Asia/Shanghai", "B", "civil", nil), "", nil)
	if modeBStatus != http.StatusOK {
		t.Fatalf("mode B: %d %s", modeBStatus, modeBBody)
	}
	modeB := decode[baziCore.Result](t, modeBBody)
	if modeB.Chart.Day.GanZhi != "庚子" || modeB.Chart.Time.GanZhi != "丙子" {
		t.Fatalf("mode B pillars = %s %s", modeB.Chart.Day.GanZhi, modeB.Chart.Time.GanZhi)
	}
	modeCStatus, modeCBody := env.do(user, http.MethodPost, "/api/v1/bazi/chart",
		baziRequest("1988-02-15", "23:30", "Asia/Shanghai", "C", "civil", nil), "", nil)
	if modeCStatus != http.StatusOK {
		t.Fatalf("mode C: %d %s", modeCStatus, modeCBody)
	}
	modeC := decode[baziCore.Result](t, modeCBody)
	if modeC.Chart.Day.GanZhi != "庚子" || modeC.Chart.Time.GanZhi != "戊子" {
		t.Fatalf("mode C pillars = %s %s", modeC.Chart.Day.GanZhi, modeC.Chart.Time.GanZhi)
	}

	// True solar time changes the day/hour boundary clock but not the absolute
	// time used for the year/month term boundaries.
	longitude := 135.0
	status, body = env.do(user, http.MethodPost, "/api/v1/bazi/chart",
		baziRequest("2024-02-04", "16:20", "Asia/Shanghai", "A", "true_solar", &longitude), "", nil)
	if status != http.StatusOK {
		t.Fatalf("true solar: %d %s", status, body)
	}
	solar := decode[baziCore.Result](t, body)
	if solar.Chart.Year.GanZhi != "癸卯" || solar.Chart.Month.GanZhi != "乙丑" {
		t.Fatalf("true solar moved year/month: %s %s", solar.Chart.Year.GanZhi, solar.Chart.Month.GanZhi)
	}
	if solar.Time.CorrectionSeconds != 2784 || solar.Time.EquationOfTimeSeconds != -816 || solar.Time.BoundaryClock != "2024-02-04 17:06:24" {
		t.Fatalf("true solar time info = %+v", solar.Time)
	}

	// The preview is private session data and must not be cached.
	request, err := http.NewRequest(http.MethodPost, env.server.URL+"/api/v1/bazi/chart",
		strings.NewReader(`{"date":"1988-02-15","time":"23:30","timezone":"Asia/Shanghai"}`))
	if err != nil {
		t.Fatalf("build cache request: %v", err)
	}
	request.Header.Set("Content-Type", "application/json")
	response, err := user.Do(request)
	if err != nil {
		t.Fatalf("cache request: %v", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("cache status = %d", response.StatusCode)
	}
	if got := response.Header.Get("Cache-Control"); got != "private, no-store" {
		t.Fatalf("Cache-Control = %q", got)
	}
	if _, err := io.Copy(io.Discard, response.Body); err != nil {
		t.Fatalf("drain cache body: %v", err)
	}
}
