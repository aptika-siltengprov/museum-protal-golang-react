-- +goose Up
CREATE TABLE IF NOT EXISTS staff_members (
    id UUID PRIMARY KEY,
    email TEXT NOT NULL,
    display_name TEXT NOT NULL,
    password_hash TEXT,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX IF NOT EXISTS staff_members_email_lower_uidx ON staff_members (LOWER(email));

CREATE TABLE IF NOT EXISTS roles (
    id UUID PRIMARY KEY,
    name TEXT NOT NULL UNIQUE,
    description TEXT NOT NULL DEFAULT ''
);

INSERT INTO roles (id, name, description) VALUES
    (gen_random_uuid(), 'administrator', 'Full administrative access to the museum portal'),
    (gen_random_uuid(), 'curator', 'Manages collections, artifacts, and exhibitions'),
    (gen_random_uuid(), 'editor', 'Manages editorial articles and events')
ON CONFLICT (name) DO NOTHING;

CREATE TABLE IF NOT EXISTS staff_member_roles (
    staff_member_id UUID NOT NULL REFERENCES staff_members(id) ON DELETE CASCADE,
    role_id UUID NOT NULL REFERENCES roles(id) ON DELETE CASCADE,
    PRIMARY KEY (staff_member_id, role_id)
);

-- +goose Down
DROP TABLE IF EXISTS staff_member_roles;
DROP TABLE IF EXISTS roles;
DROP TABLE IF EXISTS staff_members;
