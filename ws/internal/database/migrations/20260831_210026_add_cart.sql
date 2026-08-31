-- +goose Up

-- Server-side cart (one row per user + product)
CREATE TABLE cart_items (
    id         BIGSERIAL PRIMARY KEY,
    user_id    BIGINT NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    product_id BIGINT NOT NULL REFERENCES products (id) ON DELETE CASCADE,
    quantity   INTEGER NOT NULL CHECK (quantity > 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (user_id, product_id)
);

CREATE INDEX idx_cart_items_user_id ON cart_items (user_id);

-- Admin permissions (users + roles management)
INSERT INTO permissions (resource, action) VALUES
    ('users', 'create'), ('users', 'read'), ('users', 'update'), ('users', 'delete'),
    ('roles', 'read'), ('roles', 'update')
ON CONFLICT DO NOTHING;

-- super_admin → all new permissions
INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM roles r
CROSS JOIN permissions p
WHERE r.slug = 'super_admin'
  AND p.resource IN ('users', 'roles')
ON CONFLICT DO NOTHING;

-- +goose Down
DELETE FROM role_permissions
WHERE permission_id IN (
    SELECT id FROM permissions WHERE resource IN ('users', 'roles')
);

DELETE FROM permissions WHERE resource IN ('users', 'roles');

DROP TABLE IF EXISTS cart_items;