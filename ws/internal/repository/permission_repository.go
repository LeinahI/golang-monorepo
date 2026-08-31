package repository

import (
	"context"
	"database/sql"

	"golang-monorepo/internal/domain"
)

type PermissionRepository struct {
	db *sql.DB
}

func NewPermissionRepository(db *sql.DB) *PermissionRepository {
	return &PermissionRepository{db: db}
}

func (r *PermissionRepository) LoadForUser(ctx context.Context, userUUID string) (domain.AuthClaims, error) {
	var userID int64
	var email string
	err := r.db.QueryRowContext(ctx, `
		SELECT id, email FROM users WHERE uuid = $1
	`, userUUID).Scan(&userID, &email)
	if err != nil {
		return domain.AuthClaims{}, err
	}

	rows, err := r.db.QueryContext(ctx, `
		SELECT DISTINCT ro.slug, p.resource, p.action
		FROM user_roles ur
		JOIN roles ro ON ro.id = ur.role_id
		JOIN role_permissions rp ON rp.role_id = ro.id
		JOIN permissions p ON p.id = rp.permission_id
		WHERE ur.user_id = $1
		ORDER BY ro.slug, p.resource, p.action
	`, userID)
	if err != nil {
		return domain.AuthClaims{}, err
	}
	defer rows.Close()

	roles := []string{}
	permissions := []domain.Permission{}
	roleSeen := map[string]struct{}{}

	for rows.Next() {
		var roleSlug, resource, action string
		if err := rows.Scan(&roleSlug, &resource, &action); err != nil {
			return domain.AuthClaims{}, err
		}
		if _, ok := roleSeen[roleSlug]; !ok {
			roleSeen[roleSlug] = struct{}{}
			roles = append(roles, roleSlug)
		}
		permissions = append(permissions, domain.Permission{
			Resource: domain.Resource(resource),
			Action:   domain.Action(action),
		})
	}

	isSuperAdmin := false
	for _, slug := range roles {
		if slug == "super_admin" {
			isSuperAdmin = true
			break
		}
	}

	return domain.AuthClaims{
		UserID:       userUUID,
		Email:        email,
		Roles:        roles,
		Permissions:  permissions,
		IsSuperAdmin: isSuperAdmin,
	}, rows.Err()
}
