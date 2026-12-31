package bazi

import (
	"github.com/6tail/lunar-go/LunarUtil"
)

var twelveStages = []string{"长生", "沐浴", "冠带", "临官", "帝旺", "衰", "病", "死", "墓", "绝", "胎", "养"}

var changShengOffset = map[string]int{
	"甲": 1, "丙": 10, "戊": 10, "庚": 7, "壬": 4,
	"乙": 6, "丁": 9, "己": 9, "辛": 0, "癸": 3,
}

var elementKey = map[string]string{
	"木": "wood", "火": "fire", "土": "earth", "金": "metal", "水": "water",
}

func buildChart(yearGanZhi, monthGanZhi, dayGanZhi, timeGanZhi string) Chart {
	ganZhi := [4]string{yearGanZhi, monthGanZhi, dayGanZhi, timeGanZhi}
	var stems4, branches4 [4]string
	for index, value := range ganZhi {
		stems4[index], branches4[index] = splitGanZhi(value)
	}
	dayGan := stems4[2]

	yearPillar := buildPillar("year", "年柱", ganZhi[0], dayGan, stems4)
	monthPillar := buildPillar("month", "月柱", ganZhi[1], dayGan, stems4)
	dayPillar := buildPillar("day", "日柱", ganZhi[2], dayGan, stems4)
	timePillar := buildPillar("time", "时柱", ganZhi[3], dayGan, stems4)

	monthHidden := LunarUtil.ZHI_HIDE_GAN[branches4[1]]
	mainMonthHidden := ""
	if len(monthHidden) > 0 {
		mainMonthHidden = monthHidden[0]
	}
	monthMainShiShen := ""
	if mainMonthHidden != "" {
		monthMainShiShen = LunarUtil.SHI_SHEN[dayGan+mainMonthHidden]
	}

	chart := Chart{
		Year:  yearPillar,
		Month: monthPillar,
		Day:   dayPillar,
		Time:  timePillar,
		DayMaster: DayMaster{
			Gan:     dayGan,
			WuXing:  LunarUtil.WU_XING_GAN[dayGan],
			YinYang: yinYang(dayGan),
		},
		MonthCommand: MonthCommand{
			Zhi:            branches4[1],
			WuXing:         LunarUtil.WU_XING_ZHI[branches4[1]],
			MainHiddenStem: mainMonthHidden,
			MainShiShen:    monthMainShiShen,
		},
		FiveElements: countFiveElements(stems4, branches4, [4]Pillar{yearPillar, monthPillar, dayPillar, timePillar}),
		Relations:    buildRelations(stems4, branches4),
	}
	return chart
}

func buildPillar(position, label, ganZhi, dayGan string, visibleStems [4]string) Pillar {
	gan, zhi := splitGanZhi(ganZhi)
	hidden := make([]HiddenStem, 0, len(LunarUtil.ZHI_HIDE_GAN[zhi]))
	for index, hiddenGan := range LunarUtil.ZHI_HIDE_GAN[zhi] {
		hidden = append(hidden, HiddenStem{
			Gan:     hiddenGan,
			WuXing:  LunarUtil.WU_XING_GAN[hiddenGan],
			ShiShen: LunarUtil.SHI_SHEN[dayGan+hiddenGan],
			IsMain:  index == 0,
			TouGan:  containsString(visibleStems[:], hiddenGan),
		})
	}
	ganShiShen := "日主"
	if position != "day" {
		ganShiShen = LunarUtil.SHI_SHEN[dayGan+gan]
	}
	return Pillar{
		Position:    position,
		Label:       label,
		Gan:         gan,
		Zhi:         zhi,
		GanZhi:      ganZhi,
		GanWuXing:   LunarUtil.WU_XING_GAN[gan],
		ZhiWuXing:   LunarUtil.WU_XING_ZHI[zhi],
		GanShiShen:  ganShiShen,
		HiddenStems: hidden,
		NaYin:       LunarUtil.NAYIN[ganZhi],
		ChangSheng:  changSheng(dayGan, zhi),
		Xun:         LunarUtil.GetXun(ganZhi),
		XunKong:     LunarUtil.GetXunKong(ganZhi),
	}
}

func yinYang(gan string) string {
	for index, value := range stems {
		if value == gan {
			if index%2 == 0 {
				return "阳"
			}
			return "阴"
		}
	}
	return ""
}

func changSheng(dayGan, zhi string) string {
	offset, ok := changShengOffset[dayGan]
	if !ok {
		return ""
	}
	stemIndex := indexOf(stems, dayGan)
	branchIndex := indexOf(branches, zhi)
	if branchIndex < 0 {
		return ""
	}
	index := offset + branchIndex
	if stemIndex%2 == 1 {
		index = offset - branchIndex
	}
	return twelveStages[mod(index, 12)]
}

func countFiveElements(stems4, branches4 [4]string, pillars [4]Pillar) FiveElements {
	var stemsCount, branchesCount, hiddenCount, total ElementCounts
	for _, gan := range stems4 {
		addElement(&stemsCount, LunarUtil.WU_XING_GAN[gan])
	}
	for _, zhi := range branches4 {
		addElement(&branchesCount, LunarUtil.WU_XING_ZHI[zhi])
	}
	for _, pillar := range pillars {
		for _, hidden := range pillar.HiddenStems {
			addElement(&hiddenCount, hidden.WuXing)
		}
	}
	total = addCounts(stemsCount, branchesCount, hiddenCount)
	return FiveElements{HeavenlyStems: stemsCount, EarthlyBranches: branchesCount, HiddenStems: hiddenCount, Total: total}
}

func addElement(counts *ElementCounts, element string) {
	switch elementKey[element] {
	case "wood":
		counts.Wood++
	case "fire":
		counts.Fire++
	case "earth":
		counts.Earth++
	case "metal":
		counts.Metal++
	case "water":
		counts.Water++
	}
}

func addCounts(values ...ElementCounts) ElementCounts {
	var total ElementCounts
	for _, value := range values {
		total.Wood += value.Wood
		total.Fire += value.Fire
		total.Earth += value.Earth
		total.Metal += value.Metal
		total.Water += value.Water
	}
	return total
}

func containsString(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}

func indexOf(values []string, target string) int {
	for index, value := range values {
		if value == target {
			return index
		}
	}
	return -1
}
