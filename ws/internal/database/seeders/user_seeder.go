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
	for _, demo := range s.deps.SeederCfg.DemoUsers {
		passwordHash, err := bcrypt.GenerateFromPassword(
			[]byte(demo.Password),
			s.deps.Cfg.BcryptRounds,
		)
		if err != nil {
			return err
		}

		encryptedToken, err := s.deps.Enc.EncryptString(demo.APIToken)
		if err != nil {
			return err
		}

		var userID int64
		err = s.deps.DB.QueryRowContext(ctx, `
			INSERT INTO users (name, email, password_hash, encrypted_api_token)
			VALUES ($1, $2, $3, $4)
			ON CONFLICT (email) DO UPDATE
			SET name = EXCLUDED.name,
			    password_hash = EXCLUDED.password_hash,
			    encrypted_api_token = EXCLUDED.encrypted_api_token,
			    updated_at = NOW()
			RETURNING id
		`, demo.Name, demo.Email, string(passwordHash), encryptedToken).Scan(&userID)
		if err != nil {
			return err
		}

		// Replace roles on re-seed
		if _, err := s.deps.DB.ExecContext(ctx, `DELETE FROM user_roles WHERE user_id = $1`, userID); err != nil {
			return err
		}

		for _, roleSlug := range demo.Roles {
			_, err = s.deps.DB.ExecContext(ctx, `
				INSERT INTO user_roles (user_id, role_id)
				SELECT $1, id FROM roles WHERE slug = $2
			`, userID, roleSlug)
			if err != nil {
				return fmt.Errorf("assign role %s to %s: %w", roleSlug, demo.Email, err)
			}
		}

		log.Printf("demo user seeded: email=%s roles=%v", demo.Email, demo.Roles)
		fmt.Printf("email: %s\npassword: %s\nroles: %v\n", demo.Email, demo.Password, demo.Roles)
	}

	return nil
}
