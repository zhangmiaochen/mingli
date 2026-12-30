package samplecalc

import (
	"errors"
	"testing"
)

func TestComputeIsDeterministic(t *testing.T) {
	input := Input{Value: 17, Note: "  foundation  "}
	first, err := Compute(input)
	if err != nil {
		t.Fatalf("compute: %v", err)
	}
	second, err := Compute(Input{Value: 17, Note: "foundation"})
	if err != nil {
		t.Fatalf("compute second: %v", err)
	}
	if first.Result != 58 || first.Formula != Formula {
		t.Fatalf("unexpected result: %+v", first)
	}
	if first.AlgorithmVersion != AlgorithmVersion || first.RuleVersion != RuleVersion {
		t.Fatalf("unexpected versions: %+v", first)
	}
	if first.InputDigest != second.InputDigest || len(first.InputDigest) != 64 {
		t.Fatalf("digest is not deterministic: %q vs %q", first.InputDigest, second.InputDigest)
	}
}

func TestComputeValidatesBoundsAndNote(t *testing.T) {
	_, err := Compute(Input{Value: MaxAbsValue + 1})
	if !errors.Is(err, ErrValueOutOfRange) {
		t.Fatalf("expected range error, got %v", err)
	}
	_, err = Compute(Input{Value: 0, Note: string(make([]rune, MaxNoteRunes+1))})
	if !errors.Is(err, ErrNoteTooLong) {
		t.Fatalf("expected note length error, got %v", err)
	}
}

func TestComputeBoundaryValues(t *testing.T) {
	cases := []struct {
		value int
		want  int
	}{
		{-MaxAbsValue, -2999993},
		{0, 7},
		{MaxAbsValue, 3000007},
	}
	for _, tc := range cases {
		got, err := Compute(Input{Value: tc.value})
		if err != nil {
			t.Fatalf("compute %d: %v", tc.value, err)
		}
		if got.Result != tc.want {
			t.Fatalf("value %d: got %d want %d", tc.value, got.Result, tc.want)
		}
	}
}
