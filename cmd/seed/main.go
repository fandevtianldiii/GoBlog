package main

import (
	"context"
	"log"
	"time"

	"github.com/fandevtianldiii/GoBlog/internal/config"
	"github.com/fandevtianldiii/GoBlog/internal/seed"
	"github.com/fandevtianldiii/GoBlog/internal/store"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {

	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatal("Unable to load config: ", err.Error())
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Minute*15)
	defer cancel()

	connPool, err := pgxpool.New(ctx, cfg.DB.DBUrl)
	if err != nil {
		log.Fatal("Unable to establish database connection: ", err.Error())
		return
	}

	store := store.NewStore(connPool)
	seeder := seed.NewSeeder(&store)

	// Add Users
	err = seeder.SeedRandomUser(ctx, 10)
	if err != nil {
		log.Fatal("Error while seeding random user: %w", err.Error())
		return
	}
}
