package postgres

import (
	"context"
	"embed"
	"fmt"

	"github.com/Masterminds/squirrel"
	"github.com/brainztechs/edu-quest/internal/adapter/config"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

//go:embed migrations/*
var migrationsFS embed.FS

type DB struct {
	*pgxpool.Pool
	QueryBuilder *squirrel.StatementBuilderType
	url          string
}

func New(ctx context.Context, config *config.DB) (*DB, error) {
	url := fmt.Sprintf("%s://%s:%s@%s:%s/%s?sslmode=%s",
		config.Connection,
		config.User,
		config.Password,
		config.Host,
		config.Port,
		config.Name,
		config.Ssl,
	)
	db, err := pgxpool.New(ctx, url)
	if err != nil {
		return nil, err
	}
	err = db.Ping(ctx)
	if err != nil {
		return nil, err
	}
	psql := squirrel.StatementBuilder.PlaceholderFormat(squirrel.Dollar)
	return &DB{
		db,
		&psql,
		url,
	}, nil
}

// Migrate runs the database migrations using Goose
func (db *DB) Migrate() error {
	fmt.Println("Running migrations with Goose...")

	// Set the embedded filesystem for Goose
	goose.SetBaseFS(migrationsFS)

	// Ensure Goose recognizes the PostgreSQL dialect
	if err := goose.SetDialect("postgres"); err != nil {
		return fmt.Errorf("failed to set goose dialect: %w", err)
	}

	// Create a *sql.DB from the pgxpool.Pool
	sqlDB := stdlib.OpenDBFromPool(db.Pool)
	defer sqlDB.Close()

	// Allow missing migrations to avoid skipping important migrations
	// goose.WithAllowMissing()

	// Run migrations
	if err := goose.Up(sqlDB, "migrations", goose.WithAllowMissing()); err != nil {
		return fmt.Errorf("goose migrations failed: %w", err)
	}

	fmt.Println("Migrations applied successfully with Goose.")
	return nil
}

func (db *DB) ErrorCode(err error) string {
	pgErr := err.(*pgconn.PgError)
	return pgErr.Code
}

// Close closes the database connection
func (db *DB) Close() {
	db.Pool.Close()
}
