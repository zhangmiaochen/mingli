// Package samplecalc is the versioned technical calculation used to prove the
// R0 input-snapshot, reproducibility and history chain. It is not a 命理 or
// 占星 business module and must never be presented as one.
package samplecalc

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"strings"
	"unicode/utf8"
)

const (
	AlgorithmVersion = "0.1.0"
	RuleVersion      = "1.0.0"
	Formula          = "result = value * 3 + 7"
	MaxAbsValue      = 1_000_000
	MaxNoteRunes     = 200
)

var (
	ErrValueOutOfRange = errors.New("value is outside the accepted range")
	ErrNoteTooLong     = errors.New("note is too long")
)

type Input struct {
	Value int    `json:"value"`
	Note  string `json:"note"`
}

type Output struct {
	Result           int    `json:"result"`
	Formula          string `json:"formula"`
	AlgorithmVersion string `json:"algorithmVersion"`
	RuleVersion      string `json:"ruleVersion"`
	InputDigest      string `json:"inputDigest"`
}

// Validate normalizes the note and validates the bounded sample input.
func Validate(in Input) (Input, error) {
	in.Note = strings.TrimSpace(in.Note)
	if in.Value < -MaxAbsValue || in.Value > MaxAbsValue {
		return Input{}, ErrValueOutOfRange
	}
	if !utf8.ValidString(in.Note) || utf8.RuneCountInString(in.Note) > MaxNoteRunes {
		return Input{}, ErrNoteTooLong
	}
	return in, nil
}

// Compute is deterministic for a given normalized input and code version.
func Compute(in Input) (Output, error) {
	normalized, err := Validate(in)
	if err != nil {
		return Output{}, err
	}
	canonical, err := json.Marshal(normalized)
	if err != nil {
		return Output{}, err
	}
	digest := sha256.Sum256(canonical)
	return Output{
		Result:           normalized.Value*3 + 7,
		Formula:          Formula,
		AlgorithmVersion: AlgorithmVersion,
		RuleVersion:      RuleVersion,
		InputDigest:      hex.EncodeToString(digest[:]),
	}, nil
}
