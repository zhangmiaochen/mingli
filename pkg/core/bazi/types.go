// Package bazi implements the preview BaZi chart engine. It is a pure
// calculation package: it performs no I/O, persistence, AI calls or network
// access. The preview profile is explicitly named and swappable; it is not an
// approved R2 rule set and does not make 旺衰/格局/用神 judgements.
package bazi

import "fmt"

const (
	SchemaVersion    = "mingli-bazi-chart-v1"
	AlgorithmVersion = "0.2.0-preview"
	RuleVersion      = "preview-1"
	ProfileID        = "bazi-preview-v1"
	ProfileName      = "八字基础排盘预览规则包"
)

type ZiHourMode string

const (
	ZiModeA ZiHourMode = "A"
	ZiModeB ZiHourMode = "B"
	ZiModeC ZiHourMode = "C"
)

type TimeBasis string

const (
	TimeBasisCivil     TimeBasis = "civil"
	TimeBasisMeanSolar TimeBasis = "mean_solar"
	TimeBasisTrueSolar TimeBasis = "true_solar"
)

// ValidationError marks caller-fixable input problems. HTTP and UI layers map
// it to 422/validation; internal contradictions remain ordinary errors.
type ValidationError struct {
	Message string
}

func (e *ValidationError) Error() string { return e.Message }

func validation(format string, args ...any) error {
	return &ValidationError{Message: fmt.Sprintf(format, args...)}
}

type Input struct {
	Date       string   `json:"date"`
	Time       string   `json:"time"`
	Timezone   string   `json:"timezone"`
	Longitude  *float64 `json:"longitude,omitempty"`
	ZiHourMode string   `json:"ziHourMode,omitempty"`
	TimeBasis  string   `json:"timeBasis,omitempty"`
}

type Profile struct {
	ID                string `json:"id"`
	Name              string `json:"name"`
	Status            string `json:"status"`
	RuleVersion       string `json:"ruleVersion"`
	AlgorithmVersion  string `json:"algorithmVersion"`
	Notice            string `json:"notice"`
	YearBoundary      string `json:"yearBoundary"`
	MonthBoundary     string `json:"monthBoundary"`
	HourBoundary      string `json:"hourBoundary"`
	DayBoundary       string `json:"dayBoundary"`
	DefaultZiHourMode string `json:"defaultZiHourMode"`
	DefaultTimeBasis  string `json:"defaultTimeBasis"`
	SolarTermSource   string `json:"solarTermSource"`
	TrueSolarMethod   string `json:"trueSolarMethod"`
}

type TermInfo struct {
	Name          string `json:"name"`
	InstantUTC    string `json:"instantUtc"`
	LocalDateTime string `json:"localDateTime"`
}

type TimeInfo struct {
	CivilDateTime         string   `json:"civilDateTime"`
	UTCInstant            string   `json:"utcInstant"`
	Timezone              string   `json:"timezone"`
	OffsetSeconds         int      `json:"offsetSeconds"`
	DST                   bool     `json:"dst"`
	BoundaryClock         string   `json:"boundaryClock"`
	TimeBasis             string   `json:"timeBasis"`
	BoundaryClockBasis    string   `json:"boundaryClockBasis"`
	ZiHourMode            string   `json:"ziHourMode"`
	CorrectionSeconds     int      `json:"correctionSeconds"`
	EquationOfTimeSeconds int      `json:"equationOfTimeSeconds"`
	YearBoundaryTerm      TermInfo `json:"yearBoundaryTerm"`
	MonthBoundaryTerm     TermInfo `json:"monthBoundaryTerm"`
	SolarTermZone         string   `json:"solarTermZone"`
}

type HiddenStem struct {
	Gan     string `json:"gan"`
	WuXing  string `json:"wuXing"`
	ShiShen string `json:"shiShen"`
	IsMain  bool   `json:"isMain"`
	TouGan  bool   `json:"touGan"`
}

type Pillar struct {
	Position    string       `json:"position"`
	Label       string       `json:"label"`
	Gan         string       `json:"gan"`
	Zhi         string       `json:"zhi"`
	GanZhi      string       `json:"ganZhi"`
	GanWuXing   string       `json:"ganWuXing"`
	ZhiWuXing   string       `json:"zhiWuXing"`
	GanShiShen  string       `json:"ganShiShen"`
	HiddenStems []HiddenStem `json:"hiddenStems"`
	NaYin       string       `json:"naYin"`
	ChangSheng  string       `json:"changSheng"`
	Xun         string       `json:"xun"`
	XunKong     string       `json:"xunKong"`
}

type DayMaster struct {
	Gan     string `json:"gan"`
	WuXing  string `json:"wuXing"`
	YinYang string `json:"yinYang"`
}

type MonthCommand struct {
	Zhi            string `json:"zhi"`
	WuXing         string `json:"wuXing"`
	MainHiddenStem string `json:"mainHiddenStem"`
	MainShiShen    string `json:"mainShiShen"`
}

type ElementCounts struct {
	Wood  int `json:"wood"`
	Fire  int `json:"fire"`
	Earth int `json:"earth"`
	Metal int `json:"metal"`
	Water int `json:"water"`
}

type FiveElements struct {
	HeavenlyStems   ElementCounts `json:"heavenlyStems"`
	EarthlyBranches ElementCounts `json:"earthlyBranches"`
	HiddenStems     ElementCounts `json:"hiddenStems"`
	Total           ElementCounts `json:"total"`
}

type Relation struct {
	Kind           string   `json:"kind"`
	KindLabel      string   `json:"kindLabel"`
	Positions      []string `json:"positions"`
	PositionLabels []string `json:"positionLabels"`
	Characters     []string `json:"characters"`
	Description    string   `json:"description"`
}

type Chart struct {
	Year         Pillar       `json:"year"`
	Month        Pillar       `json:"month"`
	Day          Pillar       `json:"day"`
	Time         Pillar       `json:"time"`
	DayMaster    DayMaster    `json:"dayMaster"`
	MonthCommand MonthCommand `json:"monthCommand"`
	FiveElements FiveElements `json:"fiveElements"`
	Relations    []Relation   `json:"relations"`
}

type Result struct {
	SchemaVersion string   `json:"schemaVersion"`
	Profile       Profile  `json:"profile"`
	Input         Input    `json:"input"`
	Time          TimeInfo `json:"time"`
	Chart         Chart    `json:"chart"`
	Notices       []string `json:"notices"`
}
