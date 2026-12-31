import type { BaziChartResult } from '@/api/bazi'

export function makeBaziFixture(): BaziChartResult {
  return {
    "schemaVersion": "mingli-bazi-chart-v1",
    "profile": {
      "id": "bazi-preview-v1",
      "name": "八字基础排盘预览规则包",
      "status": "preview",
      "ruleVersion": "preview-1",
      "algorithmVersion": "0.2.0-preview",
      "notice": "预览规则包，未经领域审核：立春换年、十二节换月；默认子初换日（A）+ 民用时间，可切换 A/B/C 与民用/平太阳/真太阳；不判断旺衰、格局、喜用，不构成命运结论或唯一标准。",
      "yearBoundary": "立春交节（精确时刻，以 R1 节气绝对时刻比较）",
      "monthBoundary": "十二节交节（精确时刻，以 R1 节气绝对时刻比较）",
      "hourBoundary": "标准十二时辰（子时自 23:00 起）；整点边界归入新时段",
      "dayBoundary": "A：23:00 换日；B/C：00:00 换日（具体日柱/时干按 A/B/C）",
      "defaultZiHourMode": "A",
      "defaultTimeBasis": "civil",
      "solarTermSource": "R1 pkg/core/calendar SolarTerms（lunar-go@v1.4.9，UTC+08:00 参考）",
      "trueSolarMethod": "平太阳时按经度与 UTC 换算；真太阳时另加 NOAA 近似均时差（预览算法）"
    },
    "input": {
      "date": "1990-05-15",
      "time": "14:30:00",
      "timezone": "Asia/Shanghai",
      "longitude": 121.47,
      "ziHourMode": "A",
      "timeBasis": "civil"
    },
    "time": {
      "civilDateTime": "1990-05-15T14:30:00+09:00",
      "utcInstant": "1990-05-15T05:30:00Z",
      "timezone": "Asia/Shanghai",
      "offsetSeconds": 32400,
      "dst": true,
      "boundaryClock": "1990-05-15 14:30:00",
      "timeBasis": "civil",
      "boundaryClockBasis": "civil",
      "ziHourMode": "A",
      "correctionSeconds": 0,
      "equationOfTimeSeconds": 0,
      "yearBoundaryTerm": {
        "name": "立春",
        "instantUtc": "1990-02-04T02:14:00Z",
        "localDateTime": "1990-02-04T10:14:00+08:00"
      },
      "monthBoundaryTerm": {
        "name": "立夏",
        "instantUtc": "1990-05-05T18:35:26Z",
        "localDateTime": "1990-05-06T03:35:26+09:00"
      },
      "solarTermZone": "UTC+08:00"
    },
    "chart": {
      "year": {
        "position": "year",
        "label": "年柱",
        "gan": "庚",
        "zhi": "午",
        "ganZhi": "庚午",
        "ganWuXing": "金",
        "zhiWuXing": "火",
        "ganShiShen": "比肩",
        "hiddenStems": [
          {
            "gan": "丁",
            "wuXing": "火",
            "shiShen": "正官",
            "isMain": true,
            "touGan": false
          },
          {
            "gan": "己",
            "wuXing": "土",
            "shiShen": "正印",
            "isMain": false,
            "touGan": false
          }
        ],
        "naYin": "路旁土",
        "changSheng": "沐浴",
        "xun": "甲子",
        "xunKong": "戌亥"
      },
      "month": {
        "position": "month",
        "label": "月柱",
        "gan": "辛",
        "zhi": "巳",
        "ganZhi": "辛巳",
        "ganWuXing": "金",
        "zhiWuXing": "火",
        "ganShiShen": "劫财",
        "hiddenStems": [
          {
            "gan": "丙",
            "wuXing": "火",
            "shiShen": "七杀",
            "isMain": true,
            "touGan": false
          },
          {
            "gan": "庚",
            "wuXing": "金",
            "shiShen": "比肩",
            "isMain": false,
            "touGan": true
          },
          {
            "gan": "戊",
            "wuXing": "土",
            "shiShen": "偏印",
            "isMain": false,
            "touGan": false
          }
        ],
        "naYin": "白蜡金",
        "changSheng": "长生",
        "xun": "甲戌",
        "xunKong": "申酉"
      },
      "day": {
        "position": "day",
        "label": "日柱",
        "gan": "庚",
        "zhi": "辰",
        "ganZhi": "庚辰",
        "ganWuXing": "金",
        "zhiWuXing": "土",
        "ganShiShen": "日主",
        "hiddenStems": [
          {
            "gan": "戊",
            "wuXing": "土",
            "shiShen": "偏印",
            "isMain": true,
            "touGan": false
          },
          {
            "gan": "乙",
            "wuXing": "木",
            "shiShen": "正财",
            "isMain": false,
            "touGan": false
          },
          {
            "gan": "癸",
            "wuXing": "水",
            "shiShen": "伤官",
            "isMain": false,
            "touGan": true
          }
        ],
        "naYin": "白蜡金",
        "changSheng": "养",
        "xun": "甲戌",
        "xunKong": "申酉"
      },
      "time": {
        "position": "time",
        "label": "时柱",
        "gan": "癸",
        "zhi": "未",
        "ganZhi": "癸未",
        "ganWuXing": "水",
        "zhiWuXing": "土",
        "ganShiShen": "伤官",
        "hiddenStems": [
          {
            "gan": "己",
            "wuXing": "土",
            "shiShen": "正印",
            "isMain": true,
            "touGan": false
          },
          {
            "gan": "丁",
            "wuXing": "火",
            "shiShen": "正官",
            "isMain": false,
            "touGan": false
          },
          {
            "gan": "乙",
            "wuXing": "木",
            "shiShen": "正财",
            "isMain": false,
            "touGan": false
          }
        ],
        "naYin": "杨柳木",
        "changSheng": "冠带",
        "xun": "甲戌",
        "xunKong": "申酉"
      },
      "dayMaster": {
        "gan": "庚",
        "wuXing": "金",
        "yinYang": "阳"
      },
      "monthCommand": {
        "zhi": "巳",
        "wuXing": "火",
        "mainHiddenStem": "丙",
        "mainShiShen": "七杀"
      },
      "fiveElements": {
        "heavenlyStems": {
          "wood": 0,
          "fire": 0,
          "earth": 0,
          "metal": 3,
          "water": 1
        },
        "earthlyBranches": {
          "wood": 0,
          "fire": 2,
          "earth": 2,
          "metal": 0,
          "water": 0
        },
        "hiddenStems": {
          "wood": 2,
          "fire": 3,
          "earth": 4,
          "metal": 1,
          "water": 1
        },
        "total": {
          "wood": 2,
          "fire": 5,
          "earth": 6,
          "metal": 4,
          "water": 2
        }
      },
      "relations": [
        {
          "kind": "branch_combine",
          "kindLabel": "地支六合",
          "positions": [
            "year",
            "time"
          ],
          "positionLabels": [
            "年支",
            "时支"
          ],
          "characters": [
            "午",
            "未"
          ],
          "description": "年午与时未形成地支六合"
        },
        {
          "kind": "branch_directional",
          "kindLabel": "地支三会",
          "positions": [
            "month",
            "year",
            "time"
          ],
          "positionLabels": [
            "月支",
            "年支",
            "时支"
          ],
          "characters": [
            "巳",
            "午",
            "未"
          ],
          "description": "月巳、年午、时未形成地支三会火局"
        }
      ]
    },
    "notices": [
      "仅提供四柱、藏干、十神、纳音、十二长生、空亡、透干与干支关系等排盘事实；不判断旺衰、格局、喜用、调候和特殊格局。",
      "年/月柱按 R1 节气的绝对时刻比较；平太阳时/真太阳时只改变日柱/时柱使用的边界钟，不移动出生时刻相对交节的绝对位置。"
    ]
  }
}
