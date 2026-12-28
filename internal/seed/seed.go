package seed

import (
	"context"

	"github.com/fandevtianldiii/GoBlog/internal/db"
	"github.com/fandevtianldiii/GoBlog/internal/hash"
	"github.com/fandevtianldiii/GoBlog/internal/store"
	"github.com/go-faker/faker/v4"
)

type Seeder struct {
	store.Store
}

func NewSeeder(store *store.Store) *Seeder {
	return &Seeder{Store: *store}
}

func (s *Seeder) SeedRandomUser(ctx context.Context, count int) error {
	passwordHash, err := hash.HashPassword("password123")
	if err != nil {
		return err
	}

	for i := 0; i < count; i++ {
		args := db.CreateUserParams{
			Username:     faker.Username(),
			Email:        faker.Email(),
			PasswordHash: passwordHash,
			FullName:     faker.Name(),
		}
		err := s.Store.CreateUser(ctx, args)
		if err != nil {
			return err
		}
	}
	return nil
}
