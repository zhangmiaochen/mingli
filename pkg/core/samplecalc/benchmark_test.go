package samplecalc

import "testing"

func BenchmarkCompute(b *testing.B) {
	input := Input{Value: 42, Note: "r0 benchmark"}
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if _, err := Compute(input); err != nil {
			b.Fatal(err)
		}
	}
}
