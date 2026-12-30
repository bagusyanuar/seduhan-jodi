CREATE TABLE IF NOT EXISTS org.companies (
    id          UUID PRIMARY KEY,
    name        VARCHAR(150) NOT NULL,
    legal_name  VARCHAR(200) NULL,
    address     TEXT NULL,
    city        VARCHAR(100) NULL,
    postal_code VARCHAR(10) NULL,
    phone       VARCHAR(30) NULL,
    email       VARCHAR(254) NULL,
    npwp        VARCHAR(16) NULL CHECK (npwp ~ '^[0-9]{15,16}$'),
    is_pkp      BOOLEAN NOT NULL DEFAULT false,
    pkp_since   DATE NULL,
    version     INT NOT NULL DEFAULT 1,
    created_at  TIMESTAMPTZ NOT NULL,
    updated_at  TIMESTAMPTZ NOT NULL,
    updated_by  UUID NULL,
    CONSTRAINT chk_org_companies_pkp CHECK (NOT is_pkp OR (npwp IS NOT NULL AND pkp_since IS NOT NULL))
);

CREATE UNIQUE INDEX IF NOT EXISTS uq_org_companies_singleton ON org.companies ((true));

CREATE TABLE IF NOT EXISTS org.locations (
    id          UUID PRIMARY KEY,
    company_id  UUID NOT NULL REFERENCES org.companies(id),
    type        VARCHAR(50) NOT NULL CHECK (type IN ('warehouse', 'outlet')),
    code        VARCHAR(10) NOT NULL CHECK (code ~ '^[A-Z0-9]{2,10}$'),
    name        VARCHAR(150) NOT NULL,
    address     TEXT NULL,
    city        VARCHAR(100) NULL,
    postal_code VARCHAR(10) NULL,
    phone       VARCHAR(30) NULL,
    status      VARCHAR(50) NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'inactive')),
    version     INT NOT NULL DEFAULT 1,
    created_at  TIMESTAMPTZ NOT NULL,
    updated_at  TIMESTAMPTZ NOT NULL,
    updated_by  UUID NULL,
    CONSTRAINT uq_org_locations_company_code UNIQUE (company_id, code)
);

CREATE INDEX IF NOT EXISTS idx_org_locations_company_type_status ON org.locations (company_id, type, status);

CREATE TABLE IF NOT EXISTS org.users (
    id                   UUID PRIMARY KEY,
    company_id           UUID NOT NULL REFERENCES org.companies(id),
    name                 VARCHAR(150) NOT NULL,
    username             VARCHAR(50) NOT NULL CHECK (username ~ '^[a-z0-9][a-z0-9._-]{2,49}$'),
    email                VARCHAR(254) NULL CHECK (email = lower(btrim(email))),
    status               VARCHAR(50) NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'inactive')),
    must_change_password BOOLEAN NOT NULL DEFAULT false,
    last_login_at        TIMESTAMPTZ NULL,
    version              INT NOT NULL DEFAULT 1,
    created_at           TIMESTAMPTZ NOT NULL,
    updated_at           TIMESTAMPTZ NOT NULL,
    created_by           UUID NULL,
    updated_by           UUID NULL,
    CONSTRAINT uq_org_users_company_username UNIQUE (company_id, username),
    CONSTRAINT uq_org_users_company_email UNIQUE (company_id, email)
);

CREATE INDEX IF NOT EXISTS idx_org_users_company_status_name ON org.users (company_id, status, name);

CREATE TABLE IF NOT EXISTS org.user_identities (
    id                  UUID PRIMARY KEY,
    company_id          UUID NOT NULL,
    user_id             UUID NOT NULL REFERENCES org.users(id),
    provider            VARCHAR(50) NOT NULL CHECK (provider IN ('password', 'oidc')),
    subject             VARCHAR(255) NOT NULL,
    password_hash       VARCHAR(100) NULL,
    password_changed_at TIMESTAMPTZ NULL,
    created_at          TIMESTAMPTZ NOT NULL,
    updated_at          TIMESTAMPTZ NOT NULL,
    CONSTRAINT chk_org_user_identities_password_hash CHECK (provider <> 'password' OR password_hash IS NOT NULL),
    CONSTRAINT uq_org_user_identities_provider_subject UNIQUE (provider, subject),
    CONSTRAINT uq_org_user_identities_user_provider UNIQUE (user_id, provider)
);

CREATE TABLE IF NOT EXISTS org.sessions (
    id                  UUID PRIMARY KEY,
    company_id          UUID NOT NULL,
    user_id             UUID NOT NULL REFERENCES org.users(id),
    refresh_token_hash  CHAR(64) NOT NULL,
    previous_token_hash CHAR(64) NULL,
    rotated_at          TIMESTAMPTZ NULL,
    user_agent          VARCHAR(500) NULL,
    ip                  VARCHAR(45) NULL,
    created_at          TIMESTAMPTZ NOT NULL,
    last_used_at        TIMESTAMPTZ NOT NULL,
    expires_at          TIMESTAMPTZ NOT NULL,
    revoked_at          TIMESTAMPTZ NULL,
    revoked_reason      VARCHAR(50) NULL CHECK (revoked_reason IN (
        'logout',
        'logout_all',
        'revoked_by_user',
        'password_changed',
        'password_reset',
        'user_deactivated',
        'identifier_changed',
        'token_reuse'
    ))
);

CREATE INDEX IF NOT EXISTS idx_org_sessions_active_user ON org.sessions (user_id) WHERE revoked_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_org_sessions_company_user_created ON org.sessions (company_id, user_id, created_at);

CREATE TABLE IF NOT EXISTS org.login_attempts (
    id             UUID PRIMARY KEY,
    company_id     UUID NOT NULL,
    identifier     VARCHAR(254) NOT NULL,
    user_id        UUID NULL,
    succeeded      BOOLEAN NOT NULL,
    failure_reason VARCHAR(50) NULL CHECK (failure_reason IN ('unknown_identifier', 'wrong_password', 'inactive', 'locked')),
    ip             VARCHAR(45) NULL,
    user_agent     VARCHAR(500) NULL,
    created_at     TIMESTAMPTZ NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_org_login_attempts_company_created ON org.login_attempts (company_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_org_login_attempts_company_user_created ON org.login_attempts (company_id, user_id, created_at DESC);

CREATE TABLE IF NOT EXISTS org.permissions (
    code             VARCHAR(150) PRIMARY KEY,
    module           VARCHAR(50) NOT NULL,
    group_label      VARCHAR(100) NOT NULL,
    label            VARCHAR(150) NOT NULL,
    description      TEXT NULL,
    sort_order       INT NOT NULL DEFAULT 0,
    owner_only_grant BOOLEAN NOT NULL DEFAULT false
);

CREATE TABLE IF NOT EXISTS org.builtin_roles (
    code        VARCHAR(50) PRIMARY KEY,
    name        VARCHAR(100) NOT NULL,
    description TEXT NULL,
    sort_order  INT NOT NULL
);

CREATE TABLE IF NOT EXISTS org.builtin_role_permissions (
    role_code       VARCHAR(50) NOT NULL REFERENCES org.builtin_roles(code) ON DELETE CASCADE,
    permission_code VARCHAR(150) NOT NULL REFERENCES org.permissions(code) ON DELETE CASCADE,
    PRIMARY KEY (role_code, permission_code)
);

CREATE TABLE IF NOT EXISTS org.roles (
    id          UUID PRIMARY KEY,
    company_id  UUID NOT NULL REFERENCES org.companies(id),
    code        VARCHAR(50) NULL REFERENCES org.builtin_roles(code),
    name        VARCHAR(100) NOT NULL,
    description TEXT NULL,
    is_system   BOOLEAN NOT NULL DEFAULT false,
    status      VARCHAR(50) NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'inactive')),
    version     INT NOT NULL DEFAULT 1,
    created_at  TIMESTAMPTZ NOT NULL,
    updated_at  TIMESTAMPTZ NOT NULL,
    created_by  UUID NULL,
    updated_by  UUID NULL,
    CONSTRAINT chk_org_roles_system_code CHECK (is_system = (code IS NOT NULL)),
    CONSTRAINT uq_org_roles_company_code UNIQUE (company_id, code)
);

CREATE UNIQUE INDEX IF NOT EXISTS uq_org_roles_company_name ON org.roles (company_id, lower(name));

CREATE TABLE IF NOT EXISTS org.role_permissions (
    role_id         UUID NOT NULL REFERENCES org.roles(id),
    permission_code VARCHAR(150) NOT NULL REFERENCES org.permissions(code) ON DELETE CASCADE,
    PRIMARY KEY (role_id, permission_code)
);

CREATE TABLE IF NOT EXISTS org.user_roles (
    id         UUID PRIMARY KEY,
    company_id UUID NOT NULL,
    user_id    UUID NOT NULL REFERENCES org.users(id),
    role_id    UUID NOT NULL REFERENCES org.roles(id),
    outlet_id  UUID NULL,
    created_at TIMESTAMPTZ NOT NULL,
    created_by UUID NULL,
    CONSTRAINT uq_org_user_roles_user_role_outlet UNIQUE NULLS NOT DISTINCT (user_id, role_id, outlet_id)
);

CREATE INDEX IF NOT EXISTS idx_org_user_roles_role_id ON org.user_roles (role_id);
