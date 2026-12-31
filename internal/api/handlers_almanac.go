package api

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"mingli.local/platform/internal/infrastructure/httpx"
	"mingli.local/platform/internal/modules/almanac"
	core "mingli.local/platform/pkg/core/calendar"
)

const (
	almanacDateLayout     = "2006-01-02"
	almanacMinYear        = 1900
	almanacMaxYear        = 2100
	almanacStatusPreview  = "reference-preview"
	almanacCalendarNotice = "历法部分由 R1 历法底座按 Asia/Shanghai 12:00 计算；月干支沿用 R1 日期级口径，不代表交节时刻，不作为八字月柱或择日依据。"
	almanacCalendarZone   = "Asia/Shanghai"
	almanacCalendarClock  = "12:00"
)

type almanacDayResponse struct {
	Date              string         `json:"date"`
	Available         bool           `json:"available"`
	Status            string         `json:"status"`
	SchemaVersion     string         `json:"schemaVersion"`
	Source            almanac.Source `json:"source"`
	Range             almanac.Range  `json:"range"`
	Notice            string         `json:"notice"`
	CalendarNotice    string         `json:"calendarNotice"`
	UnavailableReason string         `json:"unavailableReason,omitempty"`
	Calendar          core.Result    `json:"calendar"`
	Almanac           *almanac.Day   `json:"almanac"`
}

// almanacDay combines the R1 calendar with the unreviewed LunarData reference
// preview. The calendar always covers 1900-2100; the almanac payload is only
// present inside the seed range. No database or user profile is touched.
func (h *handler) almanacDay(w http.ResponseWriter, r *http.Request) {
	if h.almanac == nil {
		httpx.WriteError(w, r, http.StatusServiceUnavailable, "almanac_unavailable", "每日黄历模块暂不可用", nil)
		return
	}
	parsed, err := parseAlmanacDate(strings.TrimSpace(r.URL.Query().Get("date")))
	if err != nil {
		httpx.WriteError(w, r, http.StatusUnprocessableEntity, "validation_failed", err.Error(), nil)
		return
	}
	date := parsed.Format(almanacDateLayout)
	calendarResult, err := core.Convert(core.Input{
		CalendarType: core.CalendarGregorian,
		Year:         parsed.Year(),
		Month:        int(parsed.Month()),
		Day:          parsed.Day(),
		TimeAccuracy: core.AccuracyExact,
		Time:         almanacCalendarClock,
		Timezone:     almanacCalendarZone,
	})
	if err != nil {
		h.writeServiceError(w, r, err)
		return
	}

	meta := h.almanac.Meta()
	response := almanacDayResponse{
		Date:           date,
		Available:      false,
		Status:         almanacStatusPreview,
		SchemaVersion:  meta.SchemaVersion,
		Source:         meta.Source,
		Range:          meta.Range,
		Notice:         meta.Notice,
		CalendarNotice: almanacCalendarNotice,
		Calendar:       calendarResult,
	}
	if day, ok := h.almanac.Day(date); ok {
		response.Available = true
		response.Almanac = &day
	} else {
		response.UnavailableReason = fmt.Sprintf(
			"该日期不在当前黄历参考数据范围（%s 至 %s）内，仅显示 R1 历法基础；宜忌、神煞、吉时等参考字段不可用。",
			meta.Range.From, meta.Range.To,
		)
	}
	w.Header().Set("Cache-Control", "private, no-store")
	httpx.WriteJSON(w, http.StatusOK, response)
}

func parseAlmanacDate(raw string) (time.Time, error) {
	if raw == "" {
		return time.Time{}, fmt.Errorf("请提供日期参数 date（YYYY-MM-DD）")
	}
	parsed, err := time.Parse(almanacDateLayout, raw)
	if err != nil || parsed.Format(almanacDateLayout) != raw {
		return time.Time{}, fmt.Errorf("日期格式应为 YYYY-MM-DD，且必须是有效日期")
	}
	if parsed.Year() < almanacMinYear || parsed.Year() > almanacMaxYear {
		return time.Time{}, fmt.Errorf("日期需在 %d-01-01 至 %d-12-31 之间", almanacMinYear, almanacMaxYear)
	}
	return parsed, nil
}
