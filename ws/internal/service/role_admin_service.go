package service

import (
	"context"
	"fmt"

	"golang-monorepo/internal/domain"
	"golang-monorepo/internal/repository"
)

var editableRoleSlugs = map[string]struct{}{
	"cashier":     {},
	"cashier_two": {},
}

type RoleAdminService struct {
	roles *repository.RoleRepository
}

func NewRoleAdminService(roles *repository.RoleRepository) *RoleAdminService {
	return &RoleAdminService{roles: roles}
}

func (s *RoleAdminService) List(ctx context.Context) ([]domain.RoleWithPermissions, error) {
	roles, err := s.roles.ListRolesWithPermissions(ctx)
	if err != nil {
		return nil, err
	}
	if roles == nil {
		return []domain.RoleWithPermissions{}, nil
	}
	return roles, nil
}

func (s *RoleAdminService) UpdatePermissions(
	ctx context.Context,
	roleSlug string,
	in domain.UpdateRolePermissionsInput,
) (domain.RoleWithPermissions, error) {
	if roleSlug == "super_admin" {
		return domain.RoleWithPermissions{}, fmt.Errorf("%w: super_admin permissions cannot be changed via API", domain.ErrForbidden)
	}
	if _, ok := editableRoleSlugs[roleSlug]; !ok {
		return domain.RoleWithPermissions{}, fmt.Errorf("%w: role %q is not editable", domain.ErrForbidden, roleSlug)
	}
	return s.roles.SetRolePermissions(ctx, roleSlug, in.PermissionKeys)
}
