package rules

import (
	"strings"
	"time"

	calcore "mingli.local/platform/pkg/core/calendar"
	"mingli.local/platform/pkg/core/samplecalc"
)

// Rule modules admitted by the R1 rule center. Module values are code-owned:
// the admin surface may tune JSON parameters and versions, never algorithm
// logic or arbitrary scripts.
const (
	ModuleCalendar = "calendar"
	ModuleSample   = "sample"
)

// Rule keys of the code-owned baseline rules. A rule version under the same key
// replaces the published baseline only after validation and review.
const (
	RuleKeyCalendar = calcore.RuleKey
	RuleKeySample   = "sample.formula"
)

// BaselineRule describes a code-owned rule baseline registered at API startup.
// Baseline rows are published system records and are never editable through the
// admin API; new governed versions are created as drafts under the same key.
type BaselineRule struct {
	RuleKey          string
	Name             string
	Module           string
	Version          string
	AlgorithmVersion string
	Scope            string
	Description      string
	Params           map[string]any
	DataRefs         []string
	AffectedFields   []string
	ChangeNote       string
}

// BaselineRules returns the two R1 rule baselines that mirror the compiled
// calendar/sample engines. R1 engines still compute from code constants; these
// rows make the current published baseline and its impact analysis visible in
// the rules center without pretending a new parameter set is consumed.
func BaselineRules() []BaselineRule {
	return []BaselineRule{
		{
			RuleKey: RuleKeyCalendar, Name: "历法基础基线", Module: ModuleCalendar,
			Version: calcore.RuleVersion, AlgorithmVersion: calcore.AlgorithmVersion,
			Scope:       "R1 历法基础",
			Description: "代码常量 calendar.baseline 的系统基线：公历/农历、闰月、时区/夏令时、节气与干支快照。新版本须经验证与审批。",
			Params: map[string]any{
				"ganZhiBasis": calcore.GanZhiBasis, "solarTermZone": "UTC+08:00",
				"timezoneSource": calcore.TimezoneSource,
			},
			DataRefs:       []string{},
			AffectedFields: append([]string{}, calendarAffectedProfileFields...),
			ChangeNote:     "代码常量初始化的系统基线；不可编辑，新版本通过规则治理发布",
		},
		{
			RuleKey: RuleKeySample, Name: "工程验证样例基线", Module: ModuleSample,
			Version: samplecalc.RuleVersion, AlgorithmVersion: samplecalc.AlgorithmVersion,
			Scope:       "R1 工程验证样例",
			Description: "代码常量 sample.formula 的系统基线：仅证明输入快照、版本与可复算链路，不是命理业务。新版本须经验证与审批。",
			Params: map[string]any{
				"formula": samplecalc.Formula, "coefficient": 3, "offset": 7,
			},
			DataRefs:       []string{},
			AffectedFields: []string{"result", "formula"},
			ChangeNote:     "代码常量初始化的系统基线；不可编辑，新版本通过规则治理发布",
		},
	}
}

// Rule version states. There is deliberately no "approved" state: approval and
// publication happen in one review transition.
const (
	StatusDraft     = "draft"
	StatusInReview  = "in_review"
	StatusPublished = "published"
	StatusRejected  = "rejected"
	StatusRetired   = "retired"
)

// Algorithm is a read-only, code-owned algorithm baseline. Every field except
// the timestamps comes from Go constants; the database copy exists so the admin
// surface can list the published baselines and audit when they were registered.
type Algorithm struct {
	Code        string    `json:"code" db:"code"`
	Module      string    `json:"module" db:"module"`
	Version     string    `json:"version" db:"version"`
	Name        string    `json:"name" db:"name"`
	Description string    `json:"description" db:"description"`
	SourceRef   string    `json:"sourceRef" db:"source_ref"`
	Dependency  string    `json:"dependency" db:"dependency"`
	RuleKey     string    `json:"ruleKey" db:"rule_key"`
	Status      string    `json:"status" db:"status"`
	CreatedBy   string    `json:"createdBy" db:"created_by"`
	CreatedAt   time.Time `json:"createdAt" db:"created_at"`
	UpdatedAt   time.Time `json:"-" db:"updated_at"`
	// ParametersConsumed reports whether the compiled engine actually reads the
	// published params for this module. R1 calendar/sample engines still compute
	// from code baselines, so publishing a new rule version only changes governed
	// metadata until the R2 engines implement parameter consumption and validation.
	ParametersConsumed bool `json:"parametersConsumed" db:"-"`
}

// Catalog returns the compiled algorithm baselines. This is the single source
// of truth for allowed modules, current algorithm versions and default rule
// keys; the algorithm_versions table is only a read-only projection of it.
func Catalog() []Algorithm {
	return []Algorithm{
		{
			Code:               "calendar",
			Module:             ModuleCalendar,
			Version:            calcore.AlgorithmVersion,
			Name:               "历法基础",
			Description:        "公历/农历互转、闰月、IANA 时区与夏令时、节气、干支与来源版本；Go 内确定性计算，不依赖 AI。",
			SourceRef:          "pkg/core/calendar",
			Dependency:         calcore.LibraryVersion,
			RuleKey:            RuleKeyCalendar,
			Status:             StatusPublished,
			CreatedBy:          "system",
			ParametersConsumed: false,
		},
		{
			Code:               "sample",
			Module:             ModuleSample,
			Version:            samplecalc.AlgorithmVersion,
			Name:               "工程验证样例",
			Description:        "R0/R1 工程验证用确定性计算，仅证明输入快照、版本与可复算链路，不是命理业务。",
			SourceRef:          "pkg/core/samplecalc",
			Dependency:         samplecalc.Formula,
			RuleKey:            RuleKeySample,
			Status:             StatusPublished,
			CreatedBy:          "system",
			ParametersConsumed: false,
		},
	}
}

// AlgorithmByModule returns the current code-owned baseline for a module.
func AlgorithmByModule(module string) (Algorithm, bool) {
	for _, algorithm := range Catalog() {
		if algorithm.Module == module {
			return algorithm, true
		}
	}
	return Algorithm{}, false
}

func validModule(module string) bool {
	_, ok := AlgorithmByModule(module)
	return ok
}

func validStatus(status string) bool {
	switch status {
	case StatusDraft, StatusInReview, StatusPublished, StatusRejected, StatusRetired:
		return true
	default:
		return false
	}
}

// NormalizeModule canonicalizes a module filter value.
func NormalizeModule(module string) string {
	return strings.ToLower(strings.TrimSpace(module))
}
