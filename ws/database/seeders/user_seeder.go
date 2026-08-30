package seeder

import (
	"context"
	"log"

	"golang.org/x/crypto/bcrypt"
)

type UserSeeder struct {
	deps Deps
}

func NewUserSeeder(deps Deps) *UserSeeder {
	return &UserSeeder{deps: deps}
}

func (s *UserSeeder) Name() string { return "users" }

func (s *UserSeeder) Run(ctx context.Context) error {
	passwordHash, err := bcrypt.GenerateFromPassword(
		[]byte("password"),
		s.deps.Cfg.BcryptRounds,
	)
	if err != nil {
		return err
	}

	encryptedToken, err := s.deps.Enc.EncryptString("demo-api-token-for-test-user")
	if err != nil {
		return err
	}

	_, err = s.deps.DB.ExecContext(ctx, `
		INSERT INTO users (name, email, password_hash, encrypted_api_token)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (email) DO UPDATE
		SET password_hash = EXCLUDED.password_hash,
		    encrypted_api_token = EXCLUDED.encrypted_api_token,
		    updated_at = NOW()
	`, "Test User", "test@example.com", string(passwordHash), encryptedToken)
	if err != nil {
		return err
	}

	var storedToken string
	if err := s.deps.DB.QueryRowContext(ctx, `
		SELECT encrypted_api_token FROM users WHERE email = $1
	`, "test@example.com").Scan(&storedToken); err != nil {
		return err
	}

	plain, err := s.deps.Enc.DecryptString(storedToken)
	if err != nil {
		return err
	}
	log.Printf("decrypted demo token: %q", plain)

	return nil
}
