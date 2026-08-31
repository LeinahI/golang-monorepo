-- +goose Up
CREATE TABLE roles (
    id         BIGSERIAL PRIMARY KEY,
    uuid       UUID NOT NULL DEFAULT gen_random_uuid(),
    name       VARCHAR(100) NOT NULL,
    slug       VARCHAR(100) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX idx_roles_uuid ON roles (uuid);
CREATE UNIQUE INDEX idx_roles_slug ON roles (slug);

CREATE TABLE permissions (
    id       BIGSERIAL PRIMARY KEY,
    resource VARCHAR(50) NOT NULL,
    action   VARCHAR(20) NOT NULL,
    UNIQUE (resource, action)
);

CREATE TABLE role_permissions (
    role_id       BIGINT NOT NULL REFERENCES roles (id) ON DELETE CASCADE,
    permission_id BIGINT NOT NULL REFERENCES permissions (id) ON DELETE CASCADE,
    PRIMARY KEY (role_id, permission_id)
);

CREATE TABLE user_roles (
    user_id BIGINT NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    role_id BIGINT NOT NULL REFERENCES roles (id) ON DELETE CASCADE,
    PRIMARY KEY (user_id, role_id)
);

CREATE INDEX idx_user_roles_user_id ON user_roles (user_id);

-- Seed permissions (4 resources × 4 actions)
INSERT INTO permissions (resource, action) VALUES
    ('categories', 'create'), ('categories', 'read'), ('categories', 'update'), ('categories', 'delete'),
    ('products', 'create'), ('products', 'read'), ('products', 'update'), ('products', 'delete'),
    ('user_prestige', 'create'), ('user_prestige', 'read'), ('user_prestige', 'update'), ('user_prestige', 'delete'),
    ('payments', 'create'), ('payments', 'read'), ('payments', 'update'), ('payments', 'delete');

-- Seed roles
INSERT INTO roles (name, slug) VALUES
    ('Super Admin', 'super_admin'),
    ('Cashier', 'cashier'),
    ('Cashier Two', 'cashier_two'),
    ('Customer', 'user');

-- super_admin → all permissions
INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM roles r CROSS JOIN permissions p WHERE r.slug = 'super_admin';

-- cashier → categories CRU + products CRUD
INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM roles r
JOIN permissions p ON (
    (p.resource = 'categories' AND p.action IN ('create', 'read', 'update'))
    OR (p.resource = 'products' AND p.action IN ('create', 'read', 'update', 'delete'))
) WHERE r.slug = 'cashier';

-- cashier_two → user_prestige CRU + payments CRU
INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM roles r
JOIN permissions p ON (
    (p.resource = 'user_prestige' AND p.action IN ('create', 'read', 'update'))
    OR (p.resource = 'payments' AND p.action IN ('create', 'read', 'update'))
) WHERE r.slug = 'cashier_two';

-- Migrate existing users.role → user_roles before dropping column
INSERT INTO user_roles (user_id, role_id)
SELECT u.id, r.id
FROM users u
JOIN roles r ON r.slug = u.role
WHERE u.role IS NOT NULL;

DROP INDEX IF EXISTS idx_users_role;
ALTER TABLE users DROP COLUMN IF EXISTS role;

-- +goose Down
ALTER TABLE users ADD COLUMN role VARCHAR(50) NOT NULL DEFAULT 'user';
CREATE INDEX idx_users_role ON users (role);

DROP TABLE IF EXISTS user_roles;
DROP TABLE IF EXISTS role_permissions;
DROP TABLE IF EXISTS permissions;
DROP TABLE IF EXISTS roles;