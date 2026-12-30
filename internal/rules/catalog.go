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
	RuleKeyCalendar = "calendar.baseline"
	RuleKeySample   = "sample.formula"
)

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
}

// Catalog returns the compiled algorithm baselines. This is the single source
// of truth for allowed modules, current algorithm versions and default rule
// keys; the algorithm_versions table is only a read-only projection of it.
func Catalog() []Algorithm {
	return []Algorithm{
		{
			Code:        "calendar",
			Module:      ModuleCalendar,
			Version:     calcore.AlgorithmVersion,
			Name:        "历法基础",
			Description: "公历/农历互转、闰月、IANA 时区与夏令时、节气、干支与来源版本；Go 内确定性计算，不依赖 AI。",
			SourceRef:   "pkg/core/calendar",
			Dependency:  calcore.LibraryVersion,
			RuleKey:     RuleKeyCalendar,
			Status:      StatusPublished,
			CreatedBy:   "system",
		},
		{
			Code:        "sample",
			Module:      ModuleSample,
			Version:     samplecalc.AlgorithmVersion,
			Name:        "工程验证样例",
			Description: "R0/R1 工程验证用确定性计算，仅证明输入快照、版本与可复算链路，不是命理业务。",
			SourceRef:   "pkg/core/samplecalc",
			Dependency:  samplecalc.Formula,
			RuleKey:     RuleKeySample,
			Status:      StatusPublished,
			CreatedBy:   "system",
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
