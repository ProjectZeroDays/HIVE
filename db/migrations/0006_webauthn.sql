-- WebAuthn single-admin identity, credentials, and single-use ceremony state.
-- Private keys remain in authenticators; only public credential records are stored.

CREATE TABLE IF NOT EXISTS webauthn_identity (
    id              SMALLINT PRIMARY KEY DEFAULT 1 CHECK (id = 1),
    handle          BYTEA NOT NULL UNIQUE CHECK (octet_length(handle) BETWEEN 32 AND 64),
    auth_version    BIGINT NOT NULL DEFAULT 0,
    recovery_state  TEXT NOT NULL DEFAULT 'available' CHECK (recovery_state IN ('available','reset_required')),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS webauthn_credentials (
    id                  BIGSERIAL PRIMARY KEY,
    rp_id               TEXT NOT NULL,
    credential_id       BYTEA NOT NULL,
    public_key          BYTEA NOT NULL,
    attestation_type    TEXT NOT NULL DEFAULT '',
    transports          TEXT[] NOT NULL DEFAULT '{}',
    raw_flags           INTEGER NOT NULL DEFAULT 0,
    backup_eligible     BOOLEAN NOT NULL DEFAULT false,
    backup_state        BOOLEAN NOT NULL DEFAULT false,
    aaguid              BYTEA,
    sign_count          BIGINT NOT NULL DEFAULT 0,
    clone_warning       BOOLEAN NOT NULL DEFAULT false,
    attachment          TEXT NOT NULL DEFAULT '',
    friendly_name       TEXT NOT NULL,
    record              JSONB NOT NULL,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    last_used_at        TIMESTAMPTZ,
    revoked_at          TIMESTAMPTZ,
    UNIQUE (rp_id, credential_id)
);
CREATE INDEX IF NOT EXISTS idx_webauthn_credentials_active
    ON webauthn_credentials(rp_id) WHERE revoked_at IS NULL;

CREATE TABLE IF NOT EXISTS webauthn_ceremonies (
    token_hash          BYTEA PRIMARY KEY,
    purpose             TEXT NOT NULL CHECK (purpose IN ('register','login','reverify','manage','reset')),
    grant_purpose       TEXT CHECK (grant_purpose IS NULL OR grant_purpose IN ('manage','reset')),
    session_data        JSONB NOT NULL DEFAULT '{}',
    rp_id               TEXT NOT NULL,
    origin              TEXT NOT NULL,
    user_handle         BYTEA,
    auth_session_hash   BYTEA,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    expires_at          TIMESTAMPTZ NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_webauthn_ceremonies_expiry ON webauthn_ceremonies(expires_at);
