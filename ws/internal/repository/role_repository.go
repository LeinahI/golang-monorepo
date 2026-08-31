package repository

import (
	"context"
	"database/sql"
	"errors"

	"golang-monorepo/internal/domain"
)

type RoleRepository struct {
	db *sql.DB
}

func NewRoleRepository(db *sql.DB) *RoleRepository {
	return &RoleRepository{db: db}
}

// ListRolesWithPermissions returns every role with its current permissions.
// The frontend hides super_admin from the edit UI; the API still lists it for completeness.
func (r *RoleRepository) ListRolesWithPermissions(ctx context.Context) ([]domain.RoleWithPermissions, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT ro.slug, ro.name, p.resource, p.action
		FROM roles ro
		LEFT JOIN role_permissions rp ON rp.role_id = ro.id
		LEFT JOIN permissions p ON p.id = rp.permission_id
		ORDER BY ro.slug, p.resource, p.action
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	bySlug := map[string]*domain.RoleWithPermissions{}
	order := []string{}

	for rows.Next() {
		var slug, name string
		var resource, action sql.NullString
		if err := rows.Scan(&slug, &name, &resource, &action); err != nil {
			return nil, err
		}
		role, ok := bySlug[slug]
		if !ok {
			role = &domain.RoleWithPermissions{Slug: slug, Name: name, Permissions: []domain.Permission{}}
			bySlug[slug] = role
			order = append(order, slug)
		}
		if resource.Valid && action.Valid {
			role.Permissions = append(role.Permissions, domain.Permission{
				Resource: domain.Resource(resource.String),
				Action:   domain.Action(action.String),
			})
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	out := make([]domain.RoleWithPermissions, 0, len(order))
	for _, slug := range order {
		out = append(out, *bySlug[slug])
	}
	return out, nil
}

// SetRolePermissions replaces all permissions for roleSlug with the given keys.
func (r *RoleRepository) SetRolePermissions(
	ctx context.Context,
	roleSlug string,
	permissionKeys []string,
) (domain.RoleWithPermissions, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.RoleWithPermissions{}, err
	}
	defer tx.Rollback()

	var roleID int64
	var roleName string
	err = tx.QueryRowContext(ctx, `
		SELECT id, name FROM roles WHERE slug = $1
	`, roleSlug).Scan(&roleID, &roleName)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.RoleWithPermissions{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.RoleWithPermissions{}, err
	}

	if _, err := tx.ExecContext(ctx, `DELETE FROM role_permissions WHERE role_id = $1`, roleID); err != nil {
		return domain.RoleWithPermissions{}, err
	}

	perms := make([]domain.Permission, 0, len(permissionKeys))
	for _, key := range permissionKeys {
		p, err := domain.ParsePermission(key)
		if err != nil {
			return domain.RoleWithPermissions{}, err
		}
		perms = append(perms, p)

		_, err = tx.ExecContext(ctx, `
			INSERT INTO role_permissions (role_id, permission_id)
			SELECT $1, id FROM permissions WHERE resource = $2 AND action = $3
		`, roleID, string(p.Resource), string(p.Action))
		if err != nil {
			return domain.RoleWithPermissions{}, err
		}
	}

	if err := tx.Commit(); err != nil {
		return domain.RoleWithPermissions{}, err
	}

	return domain.RoleWithPermissions{
		Slug:        roleSlug,
		Name:        roleName,
		Permissions: perms,
	}, nil
}
