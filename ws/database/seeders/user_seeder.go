package seeder

import (
	"context"
	"fmt"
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
	user := s.deps.SeederCfg.DefaultUser

	passwordHash, err := bcrypt.GenerateFromPassword(
		[]byte(user.Password),
		s.deps.Cfg.BcryptRounds,
	)
	if err != nil {
		return err
	}

	encryptedToken, err := s.deps.Enc.EncryptString(user.APIToken)
	if err != nil {
		return err
	}

	_, err = s.deps.DB.ExecContext(ctx, `
		INSERT INTO users (name, email, password_hash, encrypted_api_token)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (email) DO UPDATE
		SET name = EXCLUDED.name,
		    password_hash = EXCLUDED.password_hash,
		    encrypted_api_token = EXCLUDED.encrypted_api_token,
		    updated_at = NOW()
	`, user.Name, user.Email, string(passwordHash), encryptedToken)
	if err != nil {
		return err
	}

	log.Println("default user seeded:")
	fmt.Printf("email: %s\npassword: %s\n", user.Email, user.Password)

	return nil
}
