package db

import (
	"fmt"

	"github.com/jmoiron/sqlx"
	_ "github.com/jackc/pgx/v5/stdlib"
)

type Config struct {
	Host     string
	Port     string
	User     string
	Password string
	DBName   string
}

func Connect(cfg Config) (*sqlx.DB, error) {
	dsn := fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=disable&sslnegotiation=direct",
		cfg.User, cfg.Password, cfg.Host, cfg.Port, cfg.DBName,
	)
	return sqlx.Connect("pgx", dsn)
}