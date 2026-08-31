package service

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"golang-monorepo/internal/domain"
	"golang-monorepo/internal/repository"
)

var roleSlugPattern = regexp.MustCompile(`^[a-z0-9]+(?:[-_][a-z0-9]+)*$`)

var systemRoleSlugs = map[string]struct{}{
	"super_admin": {},
	"user":        {},
}

type RoleAdminService struct {
	roles *repository.RoleRepository
}

func NewRoleAdminService(roles *repository.RoleRepository) *RoleAdminService {
	return &RoleAdminService{roles: roles}
}

func isSystemRole(slug string) bool {
	_, ok := systemRoleSlugs[slug]
	return ok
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

func (s *RoleAdminService) Create(ctx context.Context, in domain.CreateRoleInput) (domain.RoleWithPermissions, error) {
	name := strings.TrimSpace(in.Name)
	slug := strings.TrimSpace(strings.ToLower(in.Slug))
	if name == "" {
		return domain.RoleWithPermissions{}, fmt.Errorf("%w: name is required", domain.ErrInvalid)
	}
	if slug == "" {
		return domain.RoleWithPermissions{}, fmt.Errorf("%w: slug is required", domain.ErrInvalid)
	}
	if !roleSlugPattern.MatchString(slug) {
		return domain.RoleWithPermissions{}, fmt.Errorf("%w: slug must use lowercase letters, numbers, hyphens, or underscores", domain.ErrInvalid)
	}
	if isSystemRole(slug) {
		return domain.RoleWithPermissions{}, fmt.Errorf("%w: slug %q is reserved", domain.ErrForbidden, slug)
	}
	return s.roles.Create(ctx, name, slug)
}

func (s *RoleAdminService) Update(ctx context.Context, roleSlug string, in domain.UpdateRoleInput) (domain.RoleWithPermissions, error) {
	if isSystemRole(roleSlug) {
		return domain.RoleWithPermissions{}, fmt.Errorf("%w: system role %q cannot be edited", domain.ErrForbidden, roleSlug)
	}

	name := strings.TrimSpace(in.Name)
	newSlug := strings.TrimSpace(strings.ToLower(in.Slug))
	if name == "" {
		return domain.RoleWithPermissions{}, fmt.Errorf("%w: name is required", domain.ErrInvalid)
	}
	if newSlug == "" {
		return domain.RoleWithPermissions{}, fmt.Errorf("%w: slug is required", domain.ErrInvalid)
	}
	if !roleSlugPattern.MatchString(newSlug) {
		return domain.RoleWithPermissions{}, fmt.Errorf("%w: slug must use lowercase letters, numbers, hyphens, or underscores", domain.ErrInvalid)
	}
	if isSystemRole(newSlug) {
		return domain.RoleWithPermissions{}, fmt.Errorf("%w: slug %q is reserved", domain.ErrForbidden, newSlug)
	}

	return s.roles.Update(ctx, roleSlug, name, newSlug)
}

func (s *RoleAdminService) Delete(ctx context.Context, roleSlug string) error {
	if isSystemRole(roleSlug) {
		return fmt.Errorf("%w: system role %q cannot be deleted", domain.ErrForbidden, roleSlug)
	}

	count, err := s.roles.CountUsersByRoleSlug(ctx, roleSlug)
	if err != nil {
		return err
	}
	if count > 0 {
		return fmt.Errorf("%w: cannot delete role while %d user(s) are assigned", domain.ErrInvalid, count)
	}

	return s.roles.Delete(ctx, roleSlug)
}

func (s *RoleAdminService) UpdatePermissions(
	ctx context.Context,
	roleSlug string,
	in domain.UpdateRolePermissionsInput,
) (domain.RoleWithPermissions, error) {
	if isSystemRole(roleSlug) {
		return domain.RoleWithPermissions{}, fmt.Errorf("%w: super_admin permissions cannot be changed via API", domain.ErrForbidden)
	}
	return s.roles.SetRolePermissions(ctx, roleSlug, in.PermissionKeys)
}
