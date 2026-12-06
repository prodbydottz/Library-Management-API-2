package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/dottzotb/library-management-api/internal/models"
	"github.com/dottzotb/library-management-api/internal/response"
)

type ReaderRepository struct {
	db *sql.DB
}

func NewReaderRepository(db *sql.DB) *ReaderRepository {
	return &ReaderRepository{db: db}
}

func scanReader(scanner interface{ Scan(dest ...any) error }) (models.Reader, error) {
	var reader models.Reader
	err := scanner.Scan(
		&reader.ID,
		&reader.FirstName,
		&reader.LastName,
		&reader.Email,
		&reader.Age,
		&reader.IsActive,
	)
	return reader, err
}

func (r *ReaderRepository) List(ctx context.Context, search string) ([]models.Reader, error) {
	c, cancel := ctx5(ctx)
	defer cancel()

	rows, err := r.db.QueryContext(c, `
		SELECT id, first_name, last_name, email, age, is_active
		FROM readers
		WHERE ($1 = '' OR first_name ILIKE '%' || $1 || '%' OR last_name ILIKE '%' || $1 || '%' OR email ILIKE '%' || $1 || '%')
		ORDER BY id`, search)
	if err != nil {
		return nil, response.ServiceUnavailable("database query failed")
	}
	defer rows.Close()

	readers := []models.Reader{}
	for rows.Next() {
		reader, err := scanReader(rows)
		if err != nil {
			return nil, response.Internal("failed to read reader row")
		}
		readers = append(readers, reader)
	}
	return readers, rows.Err()
}

func (r *ReaderRepository) GetByID(ctx context.Context, id int64) (models.Reader, error) {
	c, cancel := ctx5(ctx)
	defer cancel()

	reader, err := scanReader(r.db.QueryRowContext(c, `
		SELECT id, first_name, last_name, email, age, is_active
		FROM readers WHERE id = $1`, id))
	if err == sql.ErrNoRows {
		return models.Reader{}, response.NotFound("reader not found")
	}
	if err != nil {
		return models.Reader{}, response.Internal("failed to get reader")
	}
	return reader, nil
}

func (r *ReaderRepository) Create(ctx context.Context, reader models.Reader) (models.Reader, error) {
	c, cancel := ctx5(ctx)
	defer cancel()

	err := r.db.QueryRowContext(c, `
		INSERT INTO readers (first_name, last_name, email, age, is_active)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, first_name, last_name, email, age, is_active`,
		reader.FirstName, reader.LastName, reader.Email, reader.Age, reader.IsActive,
	).Scan(&reader.ID, &reader.FirstName, &reader.LastName, &reader.Email, &reader.Age, &reader.IsActive)

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return models.Reader{}, response.Conflict("reader email already exists")
	}
	if err != nil {
		return models.Reader{}, response.Internal("failed to create reader")
	}
	return reader, nil
}

func (r *ReaderRepository) Update(ctx context.Context, reader models.Reader) (models.Reader, error) {
	c, cancel := ctx5(ctx)
	defer cancel()

	err := r.db.QueryRowContext(c, `
		UPDATE readers
		SET first_name = $1, last_name = $2, email = $3, age = $4, is_active = $5
		WHERE id = $6
		RETURNING id, first_name, last_name, email, age, is_active`,
		reader.FirstName, reader.LastName, reader.Email, reader.Age, reader.IsActive, reader.ID,
	).Scan(&reader.ID, &reader.FirstName, &reader.LastName, &reader.Email, &reader.Age, &reader.IsActive)

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return models.Reader{}, response.Conflict("reader email already exists")
	}
	if err == sql.ErrNoRows {
		return models.Reader{}, response.NotFound("reader not found")
	}
	if err != nil {
		return models.Reader{}, response.Internal("failed to update reader")
	}
	return reader, nil
}

func (r *ReaderRepository) Delete(ctx context.Context, id int64) error {
	c, cancel := ctx5(ctx)
	defer cancel()

	result, err := r.db.ExecContext(c, "DELETE FROM readers WHERE id = $1", id)
	if err != nil {
		return response.Conflict("reader cannot be deleted because it has loan records")
	}
	if affected, _ := result.RowsAffected(); affected == 0 {
		return response.NotFound("reader not found")
	}
	return nil
}
