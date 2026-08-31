package service

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"golang.org/x/crypto/bcrypt"

	"golang-monorepo/internal/auth"
	"golang-monorepo/internal/config"
	"golang-monorepo/internal/domain"
	"golang-monorepo/internal/repository"
)

var emailPattern = regexp.MustCompile(`^[^\s@]+@[^\s@]+\.[^\s@]+$`)

type AuthService struct {
	users    *repository.UserRepository
	prestige *repository.PrestigeRepository
	perms    *repository.PermissionRepository
	jwt      *auth.JWTService
	cfg      *config.Config
}

func NewAuthService(
	users *repository.UserRepository,
	prestige *repository.PrestigeRepository,
	perms *repository.PermissionRepository,
	jwt *auth.JWTService,
	cfg *config.Config,
) *AuthService {
	return &AuthService{users: users, prestige: prestige, perms: perms, jwt: jwt, cfg: cfg}
}

func (s *AuthService) Register(ctx context.Context, in domain.RegisterInput) (domain.AuthResponse, error) {
	in.Name = strings.TrimSpace(in.Name)
	in.Email = strings.TrimSpace(strings.ToLower(in.Email))
	in.Password = strings.TrimSpace(in.Password)

	if in.Name == "" || in.Email == "" || in.Password == "" {
		return domain.AuthResponse{}, fmt.Errorf("%w: name, email, and password are required", domain.ErrInvalid)
	}
	if !emailPattern.MatchString(in.Email) {
		return domain.AuthResponse{}, fmt.Errorf("%w: invalid email", domain.ErrInvalid)
	}
	if len(in.Password) < 8 {
		return domain.AuthResponse{}, fmt.Errorf("%w: password must be at least 8 characters", domain.ErrInvalid)
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), s.cfg.BcryptRounds)
	if err != nil {
		return domain.AuthResponse{}, err
	}

	// Public register → ALWAYS "user" role (never cashier / super_admin)
	user, err := s.users.Create(ctx, in.Name, in.Email, string(hash), "user")
	if err != nil {
		return domain.AuthResponse{}, err
	}

	return s.buildAuthResponse(ctx, user)
}

func (s *AuthService) Login(ctx context.Context, in domain.LoginInput) (domain.AuthResponse, error) {
	in.Email = strings.TrimSpace(strings.ToLower(in.Email))

	user, err := s.users.GetByEmail(ctx, in.Email)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return domain.AuthResponse{}, fmt.Errorf("%w: invalid credentials", domain.ErrUnauthorized)
		}
		return domain.AuthResponse{}, err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(in.Password)); err != nil {
		return domain.AuthResponse{}, fmt.Errorf("%w: invalid credentials", domain.ErrUnauthorized)
	}

	return s.buildAuthResponse(ctx, user)
}

func (s *AuthService) Me(ctx context.Context, userUUID string) (domain.PublicUser, error) {
	user, err := s.users.GetByUUID(ctx, userUUID)
	if err != nil {
		return domain.PublicUser{}, err
	}

	claims, err := s.perms.LoadForUser(ctx, user.ID)
	if err != nil {
		return domain.PublicUser{}, err
	}

	prestige, err := s.loadPrestigeStatus(ctx, user.ID)
	if err != nil {
		return domain.PublicUser{}, err
	}

	return domain.PublicUser{
		ID:          user.ID,
		Name:        user.Name,
		Email:       user.Email,
		Roles:       claims.Roles,
		Permissions: claims.Permissions,
		Prestige:    prestige,
	}, nil
}

func (s *AuthService) buildAuthResponse(ctx context.Context, user domain.User) (domain.AuthResponse, error) {
	claims, err := s.perms.LoadForUser(ctx, user.ID)
	if err != nil {
		return domain.AuthResponse{}, err
	}

	prestige, err := s.loadPrestigeStatus(ctx, user.ID)
	if err != nil {
		return domain.AuthResponse{}, err
	}

	public := domain.PublicUser{
		ID:          user.ID,
		Name:        user.Name,
		Email:       user.Email,
		Roles:       claims.Roles,
		Permissions: claims.Permissions,
		Prestige:    prestige,
	}

	token, err := s.jwt.Sign(public)
	if err != nil {
		return domain.AuthResponse{}, err
	}

	return domain.AuthResponse{User: public, Token: token}, nil
}

func (s *AuthService) loadPrestigeStatus(ctx context.Context, userUUID string) (domain.PrestigeStatus, error) {
	userID, err := s.users.GetInternalIDByUUID(ctx, userUUID)
	if err != nil {
		return domain.PrestigeStatus{}, err
	}
	active, expiresAt, err := s.prestige.HasActivePrestige(ctx, userID)
	if err != nil {
		return domain.PrestigeStatus{}, err
	}
	return domain.PrestigeStatus{Active: active, ExpiresAt: expiresAt}, nil
}
