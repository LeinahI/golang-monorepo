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
	for _, user := range s.deps.SeederCfg.DemoUsers {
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
			INSERT INTO users (name, email, password_hash, role, encrypted_api_token)
			VALUES ($1, $2, $3, $4, $5)
			ON CONFLICT (email) DO UPDATE
			SET name = EXCLUDED.name,
			    password_hash = EXCLUDED.password_hash,
			    role = EXCLUDED.role,
			    encrypted_api_token = EXCLUDED.encrypted_api_token,
			    updated_at = NOW()
		`, user.Name, user.Email, string(passwordHash), user.Role, encryptedToken)
		if err != nil {
			return err
		}

		log.Printf("demo user seeded: email=%s role=%s", user.Email, user.Role)
		fmt.Printf("email: %s\npassword: %s\nrole: %s\n", user.Email, user.Password, user.Role)
	}

	return nil
}
