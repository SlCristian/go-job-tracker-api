package application

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib" // registers the "pgx" database/sql driver
)

// PostgresStore persists applications in PostgreSQL using database/sql.
type PostgresStore struct {
	db *sql.DB
}

// NewPostgresStore opens a PostgreSQL connection pool and verifies connectivity.
// The caller is responsible for calling Close when the store is no longer needed.
func NewPostgresStore(ctx context.Context, dsn string) (*PostgresStore, error) {
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, fmt.Errorf("open postgres: %w", err)
	}
	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(30 * time.Minute)

	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := db.PingContext(pingCtx); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("ping postgres: %w", err)
	}
	return &PostgresStore{db: db}, nil
}

func (s *PostgresStore) Close() error {
	return s.db.Close()
}

const applicationColumns = `id, company, role, status, url, notes, created_at, updated_at`

func scanApplication(row interface{ Scan(dest ...any) error }) (Application, error) {
	var app Application
	err := row.Scan(
		&app.ID,
		&app.Company,
		&app.Role,
		&app.Status,
		&app.URL,
		&app.Notes,
		&app.CreatedAt,
		&app.UpdatedAt,
	)
	return app, err
}

func (s *PostgresStore) List(ctx context.Context, status string) ([]Application, error) {
	query := `SELECT ` + applicationColumns + ` FROM applications`
	args := []any{}
	if status != "" {
		query += ` WHERE status = $1`
		args = append(args, status)
	}
	query += ` ORDER BY id ASC`

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list applications: %w", err)
	}
	defer rows.Close()

	apps := make([]Application, 0)
	for rows.Next() {
		app, err := scanApplication(rows)
		if err != nil {
			return nil, fmt.Errorf("scan application: %w", err)
		}
		apps = append(apps, app)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate applications: %w", err)
	}
	return apps, nil
}

func (s *PostgresStore) Get(ctx context.Context, id int64) (Application, error) {
	row := s.db.QueryRowContext(ctx, `SELECT `+applicationColumns+` FROM applications WHERE id = $1`, id)
	app, err := scanApplication(row)
	if errors.Is(err, sql.ErrNoRows) {
		return Application{}, ErrNotFound
	}
	if err != nil {
		return Application{}, fmt.Errorf("get application: %w", err)
	}
	return app, nil
}

func (s *PostgresStore) Create(ctx context.Context, in ApplicationInput) (Application, error) {
	row := s.db.QueryRowContext(
		ctx,
		`INSERT INTO applications (company, role, status, url, notes)
		 VALUES ($1, $2, $3, $4, $5)
		 RETURNING `+applicationColumns,
		in.Company, in.Role, in.Status, in.URL, in.Notes,
	)
	app, err := scanApplication(row)
	if err != nil {
		return Application{}, fmt.Errorf("create application: %w", err)
	}
	return app, nil
}

func (s *PostgresStore) Update(ctx context.Context, id int64, in ApplicationInput) (Application, error) {
	row := s.db.QueryRowContext(
		ctx,
		`UPDATE applications
		 SET company = $1, role = $2, status = $3, url = $4, notes = $5, updated_at = NOW()
		 WHERE id = $6
		 RETURNING `+applicationColumns,
		in.Company, in.Role, in.Status, in.URL, in.Notes, id,
	)
	app, err := scanApplication(row)
	if errors.Is(err, sql.ErrNoRows) {
		return Application{}, ErrNotFound
	}
	if err != nil {
		return Application{}, fmt.Errorf("update application: %w", err)
	}
	return app, nil
}

func (s *PostgresStore) Delete(ctx context.Context, id int64) error {
	res, err := s.db.ExecContext(ctx, `DELETE FROM applications WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("delete application: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("delete application rows affected: %w", err)
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *PostgresStore) Stats(ctx context.Context) (map[string]int, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT status, COUNT(*) FROM applications GROUP BY status`)
	if err != nil {
		return nil, fmt.Errorf("stats applications: %w", err)
	}
	defer rows.Close()

	stats := make(map[string]int, len(ValidStatuses))
	for _, status := range ValidStatuses {
		stats[status] = 0
	}
	for rows.Next() {
		var status string
		var count int
		if err := rows.Scan(&status, &count); err != nil {
			return nil, fmt.Errorf("scan stats: %w", err)
		}
		stats[status] = count
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate stats: %w", err)
	}
	return stats, nil
}
