package store

import (
	"github.com/fandevtianldiii/GoBlog/internal/db"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Store interface {
	db.Querier
}

type SQLStore struct {
	connPool *pgxpool.Pool
	*db.Queries
}

func NewStore(connPool *pgxpool.Pool) Store {
	return &SQLStore{
		connPool: connPool,
		Queries:  db.New(connPool),
	}
}
