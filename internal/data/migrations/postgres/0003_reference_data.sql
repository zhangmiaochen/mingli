-- R1 reference data center: sources, datasets, records, immutable versions and import batches.
-- No reference records are seeded; only the seven code-owned dataset schemas are inserted.
-- The migrator splits on semicolons, so seeded JSON must not contain semicolons.
CREATE TABLE data_sources (
    id TEXT PRIMARY KEY,
    code TEXT NOT NULL UNIQUE,
    name TEXT NOT NULL,
    kind TEXT NOT NULL CHECK (kind IN ('dictionary', 'classic', 'calendar', 'astronomy', 'astrology', 'library', 'knowledge', 'other')),
    publisher TEXT NOT NULL DEFAULT '',
    license_name TEXT NOT NULL DEFAULT '',
    license_url TEXT NOT NULL DEFAULT '',
    authorization_status TEXT NOT NULL DEFAULT 'pending' CHECK (authorization_status IN ('pending', 'authorized', 'restricted')),
    source_version TEXT NOT NULL DEFAULT '',
    notes TEXT NOT NULL DEFAULT '',
    created_by TEXT REFERENCES users(id) ON DELETE SET NULL,
    created_by_email TEXT NOT NULL DEFAULT '',
    updated_by TEXT REFERENCES users(id) ON DELETE SET NULL,
    updated_by_email TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX idx_data_sources_kind ON data_sources(kind);
CREATE INDEX idx_data_sources_authorization ON data_sources(authorization_status);

CREATE TABLE reference_datasets (
    key TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    schema_version TEXT NOT NULL DEFAULT '1',
    fields_json TEXT NOT NULL,
    sort_order INTEGER NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL
);

INSERT INTO reference_datasets (key, name, description, schema_version, fields_json, sort_order, created_at, updated_at) VALUES
    ('hanzi', '汉字资料', '汉字主记录：字形结构、分体系笔画、七类用字属性与多流派五行判定。空数据集，待授权来源确认后导入。', '1', '[
  {
    "key": "char",
    "label": "汉字",
    "type": "text",
    "required": true,
    "help": "单个汉字，必须与记录 key 完全一致",
    "options": []
  },
  {
    "key": "unicode",
    "label": "Unicode 编码",
    "type": "text",
    "required": false,
    "help": "例如 U+660E",
    "options": []
  },
  {
    "key": "simplified",
    "label": "简体字",
    "type": "text",
    "required": false,
    "help": "规范简体写法",
    "options": []
  },
  {
    "key": "traditional",
    "label": "繁体字",
    "type": "text",
    "required": false,
    "help": "繁体或传承写法",
    "options": []
  },
  {
    "key": "radical",
    "label": "部首",
    "type": "text",
    "required": false,
    "help": "部首名称或字形",
    "options": []
  },
  {
    "key": "structure",
    "label": "字形结构",
    "type": "select",
    "required": false,
    "help": "汉字结构类型",
    "options": [
      {
        "value": "left_right",
        "label": "左右结构"
      },
      {
        "value": "top_bottom",
        "label": "上下结构"
      },
      {
        "value": "enclosure",
        "label": "全包围结构"
      },
      {
        "value": "semi_enclosure",
        "label": "半包围结构"
      },
      {
        "value": "single",
        "label": "独体结构"
      },
      {
        "value": "other",
        "label": "其他"
      }
    ]
  },
  {
    "key": "strokeSystems",
    "label": "笔画体系（多来源）",
    "type": "json",
    "required": true,
    "help": "JSON 数组，元素为 {system: modern|kangxi|other, strokes: 正整数, source: 字典或规范名称, note?: 备注}。modern 现代规范笔画与 kangxi 康熙笔画必须分条保存，允许同一体系多来源并存，同一 system+source 不可重复，至少一项",
    "options": []
  },
  {
    "key": "readings",
    "label": "读音",
    "type": "json",
    "required": false,
    "help": "JSON 数组，元素建议 {pinyin, initials, finals, tone, polyphone}，按来源记录多音字",
    "options": []
  },
  {
    "key": "categories",
    "label": "用字分类（七类）",
    "type": "json",
    "required": true,
    "help": "JSON 数组，只能取七类 value：high_frequency 高频常用字、name_common 常用人名用字、general 一般用字、low_frequency 低频用字、rare 生僻字、variant 异体字、compatibility_risk 兼容性风险字，至少一项且不可重复",
    "options": [
      {
        "value": "high_frequency",
        "label": "高频常用字"
      },
      {
        "value": "name_common",
        "label": "常用人名用字"
      },
      {
        "value": "general",
        "label": "一般用字"
      },
      {
        "value": "low_frequency",
        "label": "低频用字"
      },
      {
        "value": "rare",
        "label": "生僻字"
      },
      {
        "value": "variant",
        "label": "异体字"
      },
      {
        "value": "compatibility_risk",
        "label": "兼容性风险字"
      }
    ]
  },
  {
    "key": "wuxing",
    "label": "五行判定（多流派并存）",
    "type": "json",
    "required": true,
    "help": "JSON 数组，元素为 {method, element, school, source?, note?, ruleVersion?, status?}。method 取 meaning|shape|sound|strokes|dictionary，也接受字义|字形|字音|笔画|字典并归一为英文；element 取 金|木|水|火|土；school 为流派名且必填；同一 method+school+source 不可重复，允许不同流派或来源并存；status 取 pending|verified|disputed",
    "options": []
  },
  {
    "key": "meanings",
    "label": "字义与文化属性",
    "type": "json",
    "required": false,
    "help": "JSON 数组，元素建议 {type: 本义|引申义|寓意|褒贬, text, source}",
    "options": []
  },
  {
    "key": "frequency",
    "label": "使用频率与姓名使用频率",
    "type": "json",
    "required": false,
    "help": "JSON 数组，元素建议 {kind: character|name, source, value, unit}；仅在取得可靠来源后填写，不得虚构",
    "options": []
  },
  {
    "key": "nameUsage",
    "label": "姓名适用性",
    "type": "select",
    "required": false,
    "help": "姓名使用建议",
    "options": [
      {
        "value": "suitable",
        "label": "适合人名"
      },
      {
        "value": "caution",
        "label": "谨慎使用"
      },
      {
        "value": "unsuitable",
        "label": "不适合人名"
      },
      {
        "value": "unknown",
        "label": "未知"
      }
    ]
  },
  {
    "key": "variants",
    "label": "异体字与通假避讳",
    "type": "json",
    "required": false,
    "help": "JSON 数组，元素建议 {type: variant|phonetic_loan|taboo, value, source, note}",
    "options": []
  },
  {
    "key": "notes",
    "label": "备注",
    "type": "textarea",
    "required": false,
    "help": "补充说明",
    "options": []
  }
]', 10, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
    ('dictionary', '字典条目', '字典条目资料：词头、读音、释义、版本与出处。空数据集，待授权来源确认后导入。', '1', '[
  {
    "key": "headword",
    "label": "词头",
    "type": "text",
    "required": true,
    "help": "字典条目的词头或字头",
    "options": []
  },
  {
    "key": "reading",
    "label": "读音",
    "type": "text",
    "required": false,
    "help": "注音或拼音",
    "options": []
  },
  {
    "key": "definition",
    "label": "释义",
    "type": "textarea",
    "required": true,
    "help": "条目释义",
    "options": []
  },
  {
    "key": "edition",
    "label": "版本",
    "type": "text",
    "required": false,
    "help": "字典名称与版本",
    "options": []
  },
  {
    "key": "source",
    "label": "出处",
    "type": "text",
    "required": false,
    "help": "资料出处文本；记录来源登记仍以 sourceId 为准",
    "options": []
  },
  {
    "key": "notes",
    "label": "备注",
    "type": "textarea",
    "required": false,
    "help": "补充说明",
    "options": []
  }
]', 20, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
    ('classics', '典籍资料', '诗经、楚辞、唐诗、宋词等典籍条目、原文与释义。空数据集，待授权来源确认后导入。', '1', '[
  {
    "key": "title",
    "label": "篇名",
    "type": "text",
    "required": true,
    "help": "篇名或标题",
    "options": []
  },
  {
    "key": "author",
    "label": "作者",
    "type": "text",
    "required": false,
    "help": "作者或佚名",
    "options": []
  },
  {
    "key": "collection",
    "label": "典籍分类",
    "type": "select",
    "required": false,
    "help": "所属典籍或分类",
    "options": [
      {
        "value": "shijing",
        "label": "诗经"
      },
      {
        "value": "chuci",
        "label": "楚辞"
      },
      {
        "value": "tang_poetry",
        "label": "唐诗"
      },
      {
        "value": "song_ci",
        "label": "宋词"
      },
      {
        "value": "other",
        "label": "其他"
      }
    ]
  },
  {
    "key": "sourceBook",
    "label": "出处",
    "type": "text",
    "required": false,
    "help": "书名或出处",
    "options": []
  },
  {
    "key": "content",
    "label": "原文",
    "type": "textarea",
    "required": true,
    "help": "原文内容",
    "options": []
  },
  {
    "key": "interpretation",
    "label": "释义",
    "type": "textarea",
    "required": false,
    "help": "释义或赏析",
    "options": []
  },
  {
    "key": "relatedChars",
    "label": "关联字词",
    "type": "text",
    "required": false,
    "help": "关联字词，多个用顿号或逗号分隔",
    "options": []
  },
  {
    "key": "tags",
    "label": "标签",
    "type": "json",
    "required": false,
    "help": "JSON 字符串数组",
    "options": []
  },
  {
    "key": "notes",
    "label": "备注",
    "type": "textarea",
    "required": false,
    "help": "补充说明",
    "options": []
  }
]', 30, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
    ('astronomy', '天文资料', '行星、星座、宫位、相位与历表等天文计算资料。空数据集，待授权来源确认后导入。', '1', '[
  {
    "key": "name",
    "label": "名称",
    "type": "text",
    "required": true,
    "help": "行星、星座、宫位、相位或历表名称",
    "options": []
  },
  {
    "key": "category",
    "label": "分类",
    "type": "select",
    "required": false,
    "help": "天文资料类别",
    "options": [
      {
        "value": "planet",
        "label": "行星"
      },
      {
        "value": "constellation",
        "label": "星座"
      },
      {
        "value": "house",
        "label": "宫位"
      },
      {
        "value": "aspect",
        "label": "相位"
      },
      {
        "value": "zodiac",
        "label": "黄道"
      },
      {
        "value": "node",
        "label": "交点"
      },
      {
        "value": "ephemeris",
        "label": "历表"
      },
      {
        "value": "other",
        "label": "其他"
      }
    ]
  },
  {
    "key": "definition",
    "label": "定义",
    "type": "textarea",
    "required": true,
    "help": "定义或说明",
    "options": []
  },
  {
    "key": "parameters",
    "label": "参数",
    "type": "json",
    "required": false,
    "help": "JSON 对象，记录计算或映射参数",
    "options": []
  },
  {
    "key": "source",
    "label": "来源",
    "type": "text",
    "required": false,
    "help": "资料或计算库出处文本；记录来源登记仍以 sourceId 为准",
    "options": []
  },
  {
    "key": "version",
    "label": "来源版本",
    "type": "text",
    "required": false,
    "help": "资料或计算库版本",
    "options": []
  },
  {
    "key": "notes",
    "label": "备注",
    "type": "textarea",
    "required": false,
    "help": "补充说明",
    "options": []
  }
]', 40, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
    ('astrology', '占星资料', '占星定义、盘式与配置参数等解释性知识。空数据集，待授权来源确认后导入。', '1', '[
  {
    "key": "name",
    "label": "名称",
    "type": "text",
    "required": true,
    "help": "占星条目名称",
    "options": []
  },
  {
    "key": "category",
    "label": "分类",
    "type": "select",
    "required": false,
    "help": "占星资料类别",
    "options": [
      {
        "value": "planet",
        "label": "行星"
      },
      {
        "value": "sign",
        "label": "星座"
      },
      {
        "value": "house",
        "label": "宫位"
      },
      {
        "value": "aspect",
        "label": "相位"
      },
      {
        "value": "chart",
        "label": "盘式"
      },
      {
        "value": "config",
        "label": "配置"
      },
      {
        "value": "other",
        "label": "其他"
      }
    ]
  },
  {
    "key": "definition",
    "label": "定义",
    "type": "textarea",
    "required": true,
    "help": "定义或说明",
    "options": []
  },
  {
    "key": "parameters",
    "label": "参数",
    "type": "json",
    "required": false,
    "help": "JSON 对象，记录配置或映射参数",
    "options": []
  },
  {
    "key": "source",
    "label": "来源",
    "type": "text",
    "required": false,
    "help": "资料出处文本；记录来源登记仍以 sourceId 为准",
    "options": []
  },
  {
    "key": "version",
    "label": "来源版本",
    "type": "text",
    "required": false,
    "help": "资料来源版本",
    "options": []
  },
  {
    "key": "notes",
    "label": "备注",
    "type": "textarea",
    "required": false,
    "help": "补充说明",
    "options": []
  }
]', 50, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
    ('calendar', '历法资料', '公历、农历、干支、节气等历法定义与参数。空数据集，待授权来源确认后导入。', '1', '[
  {
    "key": "name",
    "label": "名称",
    "type": "text",
    "required": true,
    "help": "历法条目名称",
    "options": []
  },
  {
    "key": "category",
    "label": "分类",
    "type": "select",
    "required": false,
    "help": "历法资料类别",
    "options": [
      {
        "value": "solar_calendar",
        "label": "公历"
      },
      {
        "value": "lunar_calendar",
        "label": "农历"
      },
      {
        "value": "ganzhi",
        "label": "干支"
      },
      {
        "value": "solar_term",
        "label": "节气"
      },
      {
        "value": "festival",
        "label": "节日"
      },
      {
        "value": "other",
        "label": "其他"
      }
    ]
  },
  {
    "key": "definition",
    "label": "定义",
    "type": "textarea",
    "required": true,
    "help": "定义或说明",
    "options": []
  },
  {
    "key": "parameters",
    "label": "参数",
    "type": "json",
    "required": false,
    "help": "JSON 对象，记录历法参数或映射",
    "options": []
  },
  {
    "key": "source",
    "label": "来源",
    "type": "text",
    "required": false,
    "help": "资料来源文本；记录来源登记仍以 sourceId 为准",
    "options": []
  },
  {
    "key": "version",
    "label": "来源版本",
    "type": "text",
    "required": false,
    "help": "资料来源版本",
    "options": []
  },
  {
    "key": "notes",
    "label": "备注",
    "type": "textarea",
    "required": false,
    "help": "补充说明",
    "options": []
  }
]', 60, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
    ('knowledge', '知识资料', '术语、概念、方法与文化知识条目。空数据集，待授权来源确认后导入。', '1', '[
  {
    "key": "title",
    "label": "标题",
    "type": "text",
    "required": true,
    "help": "知识条目标题",
    "options": []
  },
  {
    "key": "category",
    "label": "分类",
    "type": "select",
    "required": false,
    "help": "知识资料类别",
    "options": [
      {
        "value": "terminology",
        "label": "术语"
      },
      {
        "value": "concept",
        "label": "概念"
      },
      {
        "value": "method",
        "label": "方法"
      },
      {
        "value": "culture",
        "label": "文化"
      },
      {
        "value": "other",
        "label": "其他"
      }
    ]
  },
  {
    "key": "content",
    "label": "内容",
    "type": "textarea",
    "required": true,
    "help": "知识条目正文",
    "options": []
  },
  {
    "key": "source",
    "label": "来源",
    "type": "text",
    "required": false,
    "help": "出处文本；记录来源登记仍以 sourceId 为准",
    "options": []
  },
  {
    "key": "tags",
    "label": "标签",
    "type": "json",
    "required": false,
    "help": "JSON 字符串数组",
    "options": []
  },
  {
    "key": "notes",
    "label": "备注",
    "type": "textarea",
    "required": false,
    "help": "补充说明",
    "options": []
  }
]', 70, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP);

CREATE TABLE reference_import_batches (
    id TEXT PRIMARY KEY,
    dataset_id TEXT NOT NULL REFERENCES reference_datasets(key) ON DELETE RESTRICT,
    format TEXT NOT NULL CHECK (format IN ('csv', 'json', 'xlsx')),
    file_name TEXT NOT NULL DEFAULT '',
    file_size INTEGER NOT NULL DEFAULT 0,
    file_sha256 TEXT NOT NULL DEFAULT '',
    preview_digest TEXT NOT NULL,
    source_id TEXT REFERENCES data_sources(id) ON DELETE RESTRICT,
    mapping_json TEXT NOT NULL DEFAULT '{}',
    skip_invalid_rows BOOLEAN NOT NULL DEFAULT FALSE,
    status TEXT NOT NULL DEFAULT 'applied' CHECK (status IN ('applied', 'rolled_back')),
    total_rows INTEGER NOT NULL DEFAULT 0,
    valid_rows INTEGER NOT NULL DEFAULT 0,
    error_rows INTEGER NOT NULL DEFAULT 0,
    applied_rows INTEGER NOT NULL DEFAULT 0,
    skipped_rows INTEGER NOT NULL DEFAULT 0,
    created_by TEXT REFERENCES users(id) ON DELETE SET NULL,
    created_by_email TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL,
    rolled_back_by TEXT REFERENCES users(id) ON DELETE SET NULL,
    rolled_back_by_email TEXT NOT NULL DEFAULT '',
    rolled_back_at TIMESTAMPTZ
);

CREATE INDEX idx_reference_import_batches_created ON reference_import_batches(created_at);
CREATE INDEX idx_reference_import_batches_dataset ON reference_import_batches(dataset_id, created_at);

CREATE TABLE reference_records (
    id TEXT PRIMARY KEY,
    dataset_id TEXT NOT NULL REFERENCES reference_datasets(key) ON DELETE RESTRICT,
    key TEXT NOT NULL,
    payload_json TEXT NOT NULL,
    source_id TEXT NOT NULL REFERENCES data_sources(id) ON DELETE RESTRICT,
    version INTEGER NOT NULL,
    review_status TEXT NOT NULL CHECK (review_status IN ('draft', 'in_review', 'approved', 'rejected')),
    active BOOLEAN NOT NULL DEFAULT TRUE,
    created_by TEXT REFERENCES users(id) ON DELETE SET NULL,
    created_by_email TEXT NOT NULL DEFAULT '',
    updated_by TEXT REFERENCES users(id) ON DELETE SET NULL,
    updated_by_email TEXT NOT NULL DEFAULT '',
    submitted_by TEXT REFERENCES users(id) ON DELETE SET NULL,
    submitted_at TIMESTAMPTZ,
    reviewed_by TEXT REFERENCES users(id) ON DELETE SET NULL,
    reviewed_by_email TEXT NOT NULL DEFAULT '',
    reviewed_at TIMESTAMPTZ,
    review_note TEXT NOT NULL DEFAULT '',
    retired_by TEXT REFERENCES users(id) ON DELETE SET NULL,
    retired_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL,
    UNIQUE (dataset_id, key)
);

CREATE INDEX idx_reference_records_source ON reference_records(source_id);
CREATE INDEX idx_reference_records_listing ON reference_records(dataset_id, updated_at);

CREATE TABLE reference_record_versions (
    id TEXT PRIMARY KEY,
    record_id TEXT NOT NULL REFERENCES reference_records(id) ON DELETE RESTRICT,
    version INTEGER NOT NULL,
    action TEXT NOT NULL CHECK (action IN ('created', 'updated', 'submitted', 'reviewed', 'retired', 'reactivated', 'imported', 'rolled_back')),
    key TEXT NOT NULL,
    payload_json TEXT NOT NULL,
    source_id TEXT NOT NULL REFERENCES data_sources(id) ON DELETE RESTRICT,
    review_status TEXT NOT NULL CHECK (review_status IN ('draft', 'in_review', 'approved', 'rejected')),
    active BOOLEAN NOT NULL,
    created_by TEXT REFERENCES users(id) ON DELETE SET NULL,
    created_by_email TEXT NOT NULL DEFAULT '',
    content_author_id TEXT REFERENCES users(id) ON DELETE SET NULL,
    content_author_email TEXT NOT NULL DEFAULT '',
    reviewed_by TEXT REFERENCES users(id) ON DELETE SET NULL,
    reviewed_by_email TEXT NOT NULL DEFAULT '',
    review_comment TEXT NOT NULL DEFAULT '',
    reviewed_at TIMESTAMPTZ,
    batch_id TEXT REFERENCES reference_import_batches(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL,
    UNIQUE (record_id, version)
);

CREATE INDEX idx_reference_record_versions_batch ON reference_record_versions(batch_id);

CREATE TABLE reference_import_rows (
    id TEXT PRIMARY KEY,
    batch_id TEXT NOT NULL REFERENCES reference_import_batches(id) ON DELETE CASCADE,
    row_number INTEGER NOT NULL,
    status TEXT NOT NULL CHECK (status IN ('applied', 'skipped')),
    record_id TEXT REFERENCES reference_records(id) ON DELETE RESTRICT,
    key TEXT NOT NULL DEFAULT '',
    action TEXT NOT NULL DEFAULT '' CHECK (action IN ('', 'created', 'updated')),
    before_version INTEGER NOT NULL DEFAULT 0,
    after_version INTEGER NOT NULL DEFAULT 0,
    before_snapshot_json TEXT NOT NULL DEFAULT '',
    errors_json TEXT NOT NULL DEFAULT '[]',
    rollback_status TEXT NOT NULL DEFAULT '' CHECK (rollback_status IN ('', 'restored', 'retired', 'skipped')),
    rollback_reason TEXT NOT NULL DEFAULT '',
    rollback_version INTEGER NOT NULL DEFAULT 0,
    rollback_observed_version INTEGER NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL,
    UNIQUE (batch_id, row_number)
);

CREATE INDEX idx_reference_import_rows_batch ON reference_import_rows(batch_id, row_number);
