package bazi

// PreviewProfile returns the named preview rule set used by the BaZi preview.
// Defaults are documented product choices based on common market practice
// (Lichun year boundary, 12-jie month boundary, 23:00 late-zi rollover and
// civil time). They are not domain-approved rules and every result exposes the
// profile/rule version so a future approved profile can replace them without
// rewriting history.
func PreviewProfile() Profile {
	return Profile{
		ID:                ProfileID,
		Name:              ProfileName,
		Status:            "preview",
		RuleVersion:       RuleVersion,
		AlgorithmVersion:  AlgorithmVersion,
		Notice:            "预览规则包，未经领域审核：立春换年、十二节换月；默认子初换日（A）+ 民用时间，可切换 A/B/C 与民用/平太阳/真太阳；不判断旺衰、格局、喜用，不构成命运结论或唯一标准。",
		YearBoundary:      "立春交节（精确时刻，以 R1 节气绝对时刻比较）",
		MonthBoundary:     "十二节交节（精确时刻，以 R1 节气绝对时刻比较）",
		HourBoundary:      "标准十二时辰（子时自 23:00 起）；整点边界归入新时段",
		DayBoundary:       "A：23:00 换日；B/C：00:00 换日（具体日柱/时干按 A/B/C）",
		DefaultZiHourMode: string(ZiModeA),
		DefaultTimeBasis:  string(TimeBasisCivil),
		SolarTermSource:   "R1 pkg/core/calendar SolarTerms（lunar-go@v1.4.9，UTC+08:00 参考）",
		TrueSolarMethod:   "平太阳时按经度与 UTC 换算；真太阳时另加 NOAA 近似均时差（预览算法）",
	}
}
