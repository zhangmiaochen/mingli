-- R1 calendar snapshots bound to immutable birth-information versions.
-- Existing rows keep empty defaults and are treated as legacy (no snapshot /
-- no version attribution) by the read path; new rows always populate the
-- encrypted snapshot and version columns atomically with the birth version.
ALTER TABLE birth_infos ADD COLUMN calendar_snapshot_encrypted TEXT NOT NULL DEFAULT '';
ALTER TABLE birth_infos ADD COLUMN calendar_algorithm_version TEXT NOT NULL DEFAULT '';
ALTER TABLE birth_infos ADD COLUMN calendar_rule_key TEXT NOT NULL DEFAULT '';
ALTER TABLE birth_infos ADD COLUMN calendar_rule_version TEXT NOT NULL DEFAULT '';
ALTER TABLE birth_infos ADD COLUMN calendar_data_version TEXT NOT NULL DEFAULT '';

CREATE INDEX idx_birth_infos_calendar_rule ON birth_infos(calendar_rule_key, calendar_rule_version);
