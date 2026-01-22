package repository

import (
	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"

	"slicing/internal/app/config"
)

type BaseRepository struct {
	DB *sqlx.DB
}

func NewBaseRepository() (*BaseRepository, error) {
	cfg := &config.AppConfig{}
	connString := cfg.GetDB()

	db, err := sqlx.Connect("postgres", connString)
	if err != nil {
		return nil, err
	}

	if err := db.Ping(); err != nil {
		return nil, err
	}

	return &BaseRepository{DB: db}, nil
}
