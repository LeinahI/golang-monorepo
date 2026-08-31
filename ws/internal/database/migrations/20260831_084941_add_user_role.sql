-- +goose Up
ALTER TABLE users
    ADD COLUMN role VARCHAR(50) NOT NULL DEFAULT 'user'
    CHECK (role IN ('super_admin', 'cashier', 'user'));

CREATE INDEX idx_users_role ON users (role);

-- +goose Down
DROP INDEX IF EXISTS idx_users_role;
ALTER TABLE users DROP COLUMN IF EXISTS role;
