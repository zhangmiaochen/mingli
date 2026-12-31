package calendar

import "testing"

func benchmarkConvert(b *testing.B, in Input) {
	b.Helper()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := Convert(in); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkConvertExactGregorian(b *testing.B) {
	benchmarkConvert(b, Input{
		CalendarType: CalendarGregorian, Year: 2024, Month: 2, Day: 10,
		TimeAccuracy: AccuracyExact, Time: "08:30", Timezone: "Asia/Shanghai",
	})
}

func BenchmarkConvertUnknownTime(b *testing.B) {
	benchmarkConvert(b, Input{
		CalendarType: CalendarGregorian, Year: 2024, Month: 2, Day: 4,
		TimeAccuracy: AccuracyUnknown, Timezone: "Asia/Shanghai",
	})
}

func BenchmarkConvertLeapLunar(b *testing.B) {
	benchmarkConvert(b, Input{
		CalendarType: CalendarLunar, Year: 2023, Month: 2, Day: 1, IsLeapMonth: true,
		TimeAccuracy: AccuracyExact, Time: "09:15:30", Timezone: "Asia/Shanghai",
	})
}

func BenchmarkSolarTermsYear(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		terms, err := SolarTerms(2024)
		if err != nil {
			b.Fatal(err)
		}
		if len(terms) != 24 {
			b.Fatalf("expected 24 solar terms, got %d", len(terms))
		}
	}
}
