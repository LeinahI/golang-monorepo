package service

import (
	"context"
	"fmt"
	"strings"

	"golang.org/x/crypto/bcrypt"

	"golang-monorepo/internal/config"
	"golang-monorepo/internal/domain"
	"golang-monorepo/internal/repository"
)

var assignableRoleSlugs = map[string]struct{}{
	"user":        {},
	"cashier":     {},
	"cashier_two": {},
}

type UserAdminService struct {
	users *repository.UserRepository
	cfg   *config.Config
}

func NewUserAdminService(users *repository.UserRepository, cfg *config.Config) *UserAdminService {
	return &UserAdminService{users: users, cfg: cfg}
}

func (s *UserAdminService) List(ctx context.Context) ([]domain.AdminUser, error) {
	users, err := s.users.ListAll(ctx)
	if err != nil {
		return nil, err
	}
	if users == nil {
		return []domain.AdminUser{}, nil
	}
	return users, nil
}

func (s *UserAdminService) Create(ctx context.Context, in domain.CreateAdminUserInput) (domain.AdminUser, error) {
	in.Name = strings.TrimSpace(in.Name)
	in.Email = strings.TrimSpace(strings.ToLower(in.Email))
	in.Password = strings.TrimSpace(in.Password)

	if in.Name == "" || in.Email == "" || in.Password == "" {
		return domain.AdminUser{}, fmt.Errorf("%w: name, email, and password are required", domain.ErrInvalid)
	}
	if len(in.Password) < 8 {
		return domain.AdminUser{}, fmt.Errorf("%w: password must be at least 8 characters", domain.ErrInvalid)
	}
	if len(in.Roles) == 0 {
		return domain.AdminUser{}, fmt.Errorf("%w: at least one role is required", domain.ErrInvalid)
	}
	if err := validateAssignableRoles(in.Roles); err != nil {
		return domain.AdminUser{}, err
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), s.cfg.BcryptRounds)
	if err != nil {
		return domain.AdminUser{}, err
	}
	return s.users.CreateWithRoles(ctx, in.Name, in.Email, string(hash), in.Roles)
}

func (s *UserAdminService) Update(
	ctx context.Context,
	targetUUID string,
	in domain.UpdateAdminUserInput,
) (domain.AdminUser, error) {
	if len(in.Roles) == 0 {
		return domain.AdminUser{}, fmt.Errorf("%w: roles are required", domain.ErrInvalid)
	}
	if err := validateAssignableRoles(in.Roles); err != nil {
		return domain.AdminUser{}, err
	}

	var name, email, passwordHash *string
	if in.Name != nil {
		trimmed := strings.TrimSpace(*in.Name)
		if trimmed == "" {
			return domain.AdminUser{}, fmt.Errorf("%w: name cannot be empty", domain.ErrInvalid)
		}
		name = &trimmed
	}
	if in.Email != nil {
		trimmed := strings.TrimSpace(strings.ToLower(*in.Email))
		if trimmed == "" {
			return domain.AdminUser{}, fmt.Errorf("%w: email cannot be empty", domain.ErrInvalid)
		}
		email = &trimmed
	}
	if in.Password != nil {
		trimmed := strings.TrimSpace(*in.Password)
		if trimmed != "" {
			if len(trimmed) < 8 {
				return domain.AdminUser{}, fmt.Errorf("%w: password must be at least 8 characters", domain.ErrInvalid)
			}
			hash, err := bcrypt.GenerateFromPassword([]byte(trimmed), s.cfg.BcryptRounds)
			if err != nil {
				return domain.AdminUser{}, err
			}
			h := string(hash)
			passwordHash = &h
		}
	}

	return s.users.UpdateAdmin(ctx, targetUUID, name, email, passwordHash, in.Roles)
}

func (s *UserAdminService) Delete(ctx context.Context, actorUUID, targetUUID string) error {
	if actorUUID == targetUUID {
		return fmt.Errorf("%w: you cannot delete your own account", domain.ErrForbidden)
	}
	return s.users.DeleteByUUID(ctx, targetUUID)
}

func validateAssignableRoles(slugs []string) error {
	for _, slug := range slugs {
		if slug == "super_admin" {
			return fmt.Errorf("%w: super_admin cannot be assigned via API", domain.ErrForbidden)
		}
		if _, ok := assignableRoleSlugs[slug]; !ok {
			return fmt.Errorf("%w: unknown or forbidden role %q", domain.ErrInvalid, slug)
		}
	}
	return nil
}
