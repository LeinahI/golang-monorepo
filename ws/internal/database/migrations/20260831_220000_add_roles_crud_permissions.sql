-- +goose Up
INSERT INTO permissions (resource, action) VALUES
    ('roles', 'create'),
    ('roles', 'delete')
ON CONFLICT DO NOTHING;

INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM roles r
CROSS JOIN permissions p
WHERE r.slug = 'super_admin'
  AND p.resource = 'roles'
  AND p.action IN ('create', 'delete')
ON CONFLICT DO NOTHING;

-- +goose Down
DELETE FROM role_permissions
WHERE permission_id IN (
    SELECT id FROM permissions
    WHERE resource = 'roles' AND action IN ('create', 'delete')
);

DELETE FROM permissions
WHERE resource = 'roles' AND action IN ('create', 'delete');
