// Package bazi serves the read-only BaZi chart preview. It wraps the pure
// pkg/core/bazi engine and never reads or writes profiles, calculation records
// or reference data. The preview profile is explicitly named and unreviewed.
package bazi

import (
	core "mingli.local/platform/pkg/core/bazi"
)

type Service struct {
	profile core.Profile
}

func NewService() *Service {
	return &Service{profile: core.PreviewProfile()}
}

func (s *Service) Calculate(input core.Input) (core.Result, error) {
	result, err := core.Calculate(input)
	if err != nil {
		return core.Result{}, err
	}
	if result.Profile.ID == "" {
		result.Profile = s.profile
	}
	return result, nil
}
