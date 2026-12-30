CREATE TABLE profiles (
    id TEXT PRIMARY KEY,
    owner_user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    payload_encrypted TEXT NOT NULL,
    current_version INTEGER NOT NULL DEFAULT 1,
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX idx_profiles_owner ON profiles(owner_user_id, updated_at);

CREATE TABLE birth_infos (
    id TEXT PRIMARY KEY,
    profile_id TEXT NOT NULL REFERENCES profiles(id) ON DELETE CASCADE,
    version INTEGER NOT NULL,
    schema_version TEXT NOT NULL,
    payload_encrypted TEXT NOT NULL,
    created_by TEXT REFERENCES users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL,
    UNIQUE (profile_id, version)
);

CREATE INDEX idx_birth_infos_profile ON birth_infos(profile_id, version);

CREATE TABLE profile_shares (
    profile_id TEXT NOT NULL REFERENCES profiles(id) ON DELETE CASCADE,
    grantee_user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    access_level TEXT NOT NULL CHECK (access_level IN ('view', 'edit')),
    granted_by TEXT NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    created_at TIMESTAMPTZ NOT NULL,
    PRIMARY KEY (profile_id, grantee_user_id)
);

CREATE INDEX idx_profile_shares_grantee ON profile_shares(grantee_user_id);
