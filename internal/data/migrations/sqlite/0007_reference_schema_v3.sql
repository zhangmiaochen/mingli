-- R1 data schema v3: add a declarative relatedEntries field to the knowledge
-- dataset so ADM-08 "关联" has a versioned, reviewable representation. No
-- relation instances or knowledge records are seeded.
UPDATE reference_datasets
SET schema_version = '3',
    fields_json = substr(fields_json, 1, length(fields_json) - 1) || ',
  {
    "key": "relatedEntries",
    "label": "关联条目",
    "type": "json",
    "required": false,
    "help": "JSON 数组，元素为 {dataset, key, relation?, note?}。dataset 必须为已预置数据集 key（hanzi、dictionary、classics、astronomy、astrology、calendar、knowledge）；key 为目标记录主键且不能指向当前知识条目自身；relation 为可选关系名（不超过 64 字符）；note 为可选说明（不超过 500 字符）。仅声明关联，不建立反向索引，目标记录的存在性与可见性由 R2 查询/审核按当前数据判定，不得据此虚构目标",
    "options": []
  }
]',
    updated_at = CURRENT_TIMESTAMP
WHERE key = 'knowledge';
