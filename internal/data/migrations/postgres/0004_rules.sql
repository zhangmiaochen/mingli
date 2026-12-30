CREATE TABLE algorithm_versions (
    code TEXT PRIMARY KEY,
    module TEXT NOT NULL,
    version TEXT NOT NULL,
    name TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    source_ref TEXT NOT NULL DEFAULT '',
    dependency TEXT NOT NULL DEFAULT '',
    rule_key TEXT NOT NULL,
    status TEXT NOT NULL DEFAULT 'published' CHECK (status IN ('published')),
    created_by TEXT NOT NULL DEFAULT 'system',
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL,
    UNIQUE (module, version)
);

CREATE TABLE rule_versions (
    id TEXT PRIMARY KEY,
    rule_key TEXT NOT NULL,
    name TEXT NOT NULL,
    module TEXT NOT NULL CHECK (module IN ('calendar', 'sample')),
    version TEXT NOT NULL,
    algorithm_version TEXT NOT NULL,
    scope TEXT NOT NULL DEFAULT '',
    description TEXT NOT NULL DEFAULT '',
    params_json TEXT NOT NULL DEFAULT '{}',
    data_refs_json TEXT NOT NULL DEFAULT '[]',
    affected_fields_json TEXT NOT NULL DEFAULT '[]',
    status TEXT NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'in_review', 'published', 'rejected', 'retired')),
    change_note TEXT NOT NULL DEFAULT '',
    based_on_id TEXT,
    created_by TEXT NOT NULL,
    created_by_email TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL,
    submitted_by TEXT,
    submitted_by_email TEXT NOT NULL DEFAULT '',
    submitted_at TIMESTAMPTZ,
    reviewed_by TEXT,
    reviewed_by_email TEXT NOT NULL DEFAULT '',
    reviewed_at TIMESTAMPTZ,
    review_note TEXT NOT NULL DEFAULT '',
    published_by TEXT,
    published_by_email TEXT NOT NULL DEFAULT '',
    published_at TIMESTAMPTZ,
    retired_by TEXT,
    retired_by_email TEXT NOT NULL DEFAULT '',
    retired_at TIMESTAMPTZ,
    retire_note TEXT NOT NULL DEFAULT '',
    UNIQUE (rule_key, version)
);

CREATE INDEX idx_rule_versions_key_status ON rule_versions(rule_key, status);
CREATE INDEX idx_rule_versions_module ON rule_versions(module, created_at);
CREATE INDEX idx_rule_versions_status ON rule_versions(status, created_at);

-- At most one published version per rule_key. The service retires the current
-- published row before publishing its successor inside one transaction.
CREATE UNIQUE INDEX idx_rule_versions_one_published ON rule_versions(rule_key) WHERE status = 'published';

CREATE TABLE validation_runs (
    id TEXT PRIMARY KEY,
    category TEXT NOT NULL,
    algorithm_version TEXT NOT NULL,
    status TEXT NOT NULL CHECK (status IN ('passed', 'failed')),
    total INTEGER NOT NULL,
    passed INTEGER NOT NULL,
    failed INTEGER NOT NULL,
    duration_ms INTEGER NOT NULL,
    results_json TEXT NOT NULL DEFAULT '[]',
    run_by TEXT NOT NULL,
    run_by_email TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX idx_validation_runs_category ON validation_runs(category, created_at);
