// Package rules owns versioned rule metadata and, in later stages, configurable
// rule registries. Core arithmetic remains in pkg/core and never depends on AI.
package rules

import "mingli.local/platform/pkg/core/samplecalc"

type SampleRule struct {
	AlgorithmVersion string
	RuleVersion      string
	Formula          string
}

// Sample returns the only rule version admitted by the R0 technical sample.
func Sample() SampleRule {
	return SampleRule{
		AlgorithmVersion: samplecalc.AlgorithmVersion,
		RuleVersion:      samplecalc.RuleVersion,
		Formula:          samplecalc.Formula,
	}
}
