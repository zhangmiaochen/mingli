-- R1 data schema v2: extend hanzi/classics field coverage for the DATA-01/02/05
-- attributes without seeding any real records or sources.
-- strokeSystems entries gain optional per-system radical and extraStrokes; the
-- top-level hanzi dataset gains kangxiRadical, normLevel and compatibilityRisk.
-- classics gains an item-level licenseNote while the source registry remains
-- the authoritative licence record.
UPDATE reference_datasets
SET schema_version = '2',
    fields_json = replace(
        substr(fields_json, 1, length(fields_json) - 1),
        'note?: 备注}',
        'radical?: 部首, extraStrokes?: 部外笔画, note?: 备注}'
    ) || ',
  {
    "key": "kangxiRadical",
    "label": "康熙部首",
    "type": "text",
    "required": false,
    "help": "康熙字典部首及出处版本由授权字典来源提供，需与 strokeSystems 中 kangxi 条目来源一致，无可靠来源时留空",
    "options": []
  },
  {
    "key": "normLevel",
    "label": "规范等级",
    "type": "select",
    "required": false,
    "help": "按授权来源的规范字典版本记录，无来源时留空，不推定",
    "options": [
      {
        "value": "level1",
        "label": "一级通用规范汉字"
      },
      {
        "value": "level2",
        "label": "二级通用规范汉字"
      },
      {
        "value": "level3",
        "label": "三级通用规范汉字"
      },
      {
        "value": "outside",
        "label": "规范表外字"
      },
      {
        "value": "unknown",
        "label": "未核定"
      }
    ]
  },
  {
    "key": "compatibilityRisk",
    "label": "显示与输入兼容性风险",
    "type": "json",
    "required": false,
    "help": "JSON 数组，元素建议 {channel: household_registration|id_card|mobile_input|cross_platform_display, level: low|medium|high|unknown, note, source}。仅在核实后填写，不推定",
    "options": []
  }
]',
    updated_at = CURRENT_TIMESTAMP
WHERE key = 'hanzi';

UPDATE reference_datasets
SET schema_version = '2',
    fields_json = substr(fields_json, 1, length(fields_json) - 1) || ',
  {
    "key": "licenseNote",
    "label": "版权或授权信息",
    "type": "textarea",
    "required": false,
    "help": "该条引文的版权或授权说明。整体授权见来源登记 licenseName 与 licenseUrl，此处记录条目级限制或署名要求，不替代来源授权",
    "options": []
  }
]',
    updated_at = CURRENT_TIMESTAMP
WHERE key = 'classics';
