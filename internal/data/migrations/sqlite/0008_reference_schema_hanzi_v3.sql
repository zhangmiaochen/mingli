-- R1 data schema v3 for hanzi: each strokeSystems entry may carry the source
-- dictionary/standard version, its verification status and the source update
-- time (DATA-02). Existing entries without these optional fields stay valid;
-- no records or stroke values are seeded.
UPDATE reference_datasets
SET schema_version = '3',
    fields_json = replace(
        fields_json,
        'radical?: 部首, extraStrokes?: 部外笔画, note?: 备注}',
        'radical?: 部首, extraStrokes?: 部外笔画, sourceVersion?: 字典或规范版本, status?: pending|verified|disputed, updatedAt?: RFC3339 来源更新时间, note?: 备注}'
    ),
    updated_at = CURRENT_TIMESTAMP
WHERE key = 'hanzi';
