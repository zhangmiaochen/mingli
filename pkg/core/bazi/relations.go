package bazi

import (
	"fmt"
	"sort"
	"strings"
)

type branchPairDefinition struct {
	kind  string
	label string
	pairs [][2]string
}

type branchGroupDefinition struct {
	kind    string
	label   string
	members [3]string
	element string
}

var stemCombinePairs = [][2]string{
	{"甲", "己"}, {"乙", "庚"}, {"丙", "辛"}, {"丁", "壬"}, {"戊", "癸"},
}

var branchPairDefinitions = []branchPairDefinition{
	{kind: "branch_combine", label: "地支六合", pairs: [][2]string{
		{"子", "丑"}, {"寅", "亥"}, {"卯", "戌"}, {"辰", "酉"}, {"巳", "申"}, {"午", "未"},
	}},
	{kind: "branch_clash", label: "地支相冲", pairs: [][2]string{
		{"子", "午"}, {"丑", "未"}, {"寅", "申"}, {"卯", "酉"}, {"辰", "戌"}, {"巳", "亥"},
	}},
	{kind: "branch_harm", label: "地支相害", pairs: [][2]string{
		{"子", "未"}, {"丑", "午"}, {"寅", "巳"}, {"卯", "辰"}, {"申", "亥"}, {"酉", "戌"},
	}},
	{kind: "branch_break", label: "地支相破", pairs: [][2]string{
		{"子", "酉"}, {"丑", "辰"}, {"寅", "亥"}, {"卯", "午"}, {"巳", "申"}, {"未", "戌"},
	}},
	{kind: "branch_punishment", label: "地支相刑", pairs: [][2]string{
		{"子", "卯"},
	}},
}

var branchGroupDefinitions = []branchGroupDefinition{
	{kind: "branch_triple_combine", label: "地支三合", members: [3]string{"申", "子", "辰"}, element: "水"},
	{kind: "branch_triple_combine", label: "地支三合", members: [3]string{"亥", "卯", "未"}, element: "木"},
	{kind: "branch_triple_combine", label: "地支三合", members: [3]string{"寅", "午", "戌"}, element: "火"},
	{kind: "branch_triple_combine", label: "地支三合", members: [3]string{"巳", "酉", "丑"}, element: "金"},
	{kind: "branch_directional", label: "地支三会", members: [3]string{"寅", "卯", "辰"}, element: "木"},
	{kind: "branch_directional", label: "地支三会", members: [3]string{"巳", "午", "未"}, element: "火"},
	{kind: "branch_directional", label: "地支三会", members: [3]string{"申", "酉", "戌"}, element: "金"},
	{kind: "branch_directional", label: "地支三会", members: [3]string{"亥", "子", "丑"}, element: "水"},
	{kind: "branch_punishment", label: "地支三刑", members: [3]string{"寅", "巳", "申"}, element: ""},
	{kind: "branch_punishment", label: "地支三刑", members: [3]string{"丑", "戌", "未"}, element: ""},
}

var selfPunishmentBranches = []string{"辰", "午", "酉", "亥"}

var relationOrder = map[string]int{
	"stem_combine":           0,
	"branch_combine":         1,
	"branch_clash":           2,
	"branch_harm":            3,
	"branch_break":           4,
	"branch_punishment":      5,
	"branch_self_punishment": 6,
	"branch_triple_combine":  7,
	"branch_directional":     8,
}

var positionKeys = []string{"year", "month", "day", "time"}

func buildRelations(stems4, branches4 [4]string) []Relation {
	relations := make([]Relation, 0)
	for i := 0; i < 4; i++ {
		for j := i + 1; j < 4; j++ {
			if matchesPair(stemCombinePairs, stems4[i], stems4[j]) {
				relations = append(relations, Relation{
					Kind:           "stem_combine",
					KindLabel:      "天干五合",
					Positions:      []string{positionKeys[i], positionKeys[j]},
					PositionLabels: []string{chinesePosition(i) + "干", chinesePosition(j) + "干"},
					Characters:     []string{stems4[i], stems4[j]},
					Description:    fmt.Sprintf("%s%s与%s%s形成天干五合", chinesePosition(i), stems4[i], chinesePosition(j), stems4[j]),
				})
			}
			for _, definition := range branchPairDefinitions {
				if matchesPair(definition.pairs, branches4[i], branches4[j]) {
					relations = append(relations, Relation{
						Kind:           definition.kind,
						KindLabel:      definition.label,
						Positions:      []string{positionKeys[i], positionKeys[j]},
						PositionLabels: []string{chinesePosition(i) + "支", chinesePosition(j) + "支"},
						Characters:     []string{branches4[i], branches4[j]},
						Description:    fmt.Sprintf("%s%s与%s%s形成%s", chinesePosition(i), branches4[i], chinesePosition(j), branches4[j], definition.label),
					})
				}
			}
		}
	}

	for _, definition := range branchGroupDefinitions {
		var positions []int
		var chars []string
		found := true
		for _, member := range definition.members {
			index := indexOf(branches4[:], member)
			if index < 0 {
				found = false
				break
			}
			positions = append(positions, index)
			chars = append(chars, member)
		}
		if !found {
			continue
		}
		kindLabel := definition.label
		description := ""
		if definition.element != "" {
			description = fmt.Sprintf("%s%s、%s%s、%s%s形成%s%s局", chinesePosition(positions[0]), chars[0], chinesePosition(positions[1]), chars[1], chinesePosition(positions[2]), chars[2], definition.label, definition.element)
		} else {
			description = fmt.Sprintf("%s%s、%s%s、%s%s形成%s（%s）", chinesePosition(positions[0]), chars[0], chinesePosition(positions[1]), chars[1], chinesePosition(positions[2]), chars[2], kindLabel, strings.Join(chars, ""))
		}
		relations = append(relations, Relation{
			Kind:           definition.kind,
			KindLabel:      kindLabel,
			Positions:      []string{positionKeys[positions[0]], positionKeys[positions[1]], positionKeys[positions[2]]},
			PositionLabels: []string{chinesePosition(positions[0]) + "支", chinesePosition(positions[1]) + "支", chinesePosition(positions[2]) + "支"},
			Characters:     chars,
			Description:    description,
		})
	}

	for _, selfBranch := range selfPunishmentBranches {
		var positions []int
		for index, branch := range branches4 {
			if branch == selfBranch {
				positions = append(positions, index)
			}
		}
		if len(positions) < 2 {
			continue
		}
		var labels []string
		var chars []string
		for _, index := range positions {
			labels = append(labels, chinesePosition(index)+"支")
			chars = append(chars, selfBranch)
		}
		relations = append(relations, Relation{
			Kind:           "branch_self_punishment",
			KindLabel:      "地支自刑",
			Positions:      positionSlice(positions),
			PositionLabels: labels,
			Characters:     chars,
			Description:    fmt.Sprintf("%s形成%s自刑", strings.Join(labeledChars(labels, chars), "、"), selfBranch),
		})
	}

	sort.SliceStable(relations, func(i, j int) bool {
		left := relationOrder[relations[i].Kind]
		right := relationOrder[relations[j].Kind]
		if left != right {
			return left < right
		}
		return strings.Join(relations[i].Positions, ",") < strings.Join(relations[j].Positions, ",")
	})
	return relations
}

func matchesPair(pairs [][2]string, left, right string) bool {
	for _, pair := range pairs {
		if (pair[0] == left && pair[1] == right) || (pair[0] == right && pair[1] == left) {
			return true
		}
	}
	return false
}

func chinesePosition(index int) string {
	switch index {
	case 0:
		return "年"
	case 1:
		return "月"
	case 2:
		return "日"
	case 3:
		return "时"
	default:
		return ""
	}
}

func positionSlice(indexes []int) []string {
	result := make([]string, 0, len(indexes))
	for _, index := range indexes {
		result = append(result, positionKeys[index])
	}
	return result
}

func labeledChars(labels, chars []string) []string {
	result := make([]string, 0, len(labels))
	for index := range labels {
		result = append(result, labels[index]+chars[index])
	}
	return result
}
