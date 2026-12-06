package repository

import (
	"context"
	"database/sql"
	"time"

	"github.com/dottzotb/library-management-api/internal/models"
	"github.com/dottzotb/library-management-api/internal/response"
)

type BookRepository struct {
	db *sql.DB
}

func NewBookRepository(db *sql.DB) *BookRepository {
	return &BookRepository{db: db}
}

func ctx5(ctx context.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(ctx, 5*time.Second)
}

func scanBook(scanner interface{ Scan(dest ...any) error }) (models.Book, error) {
	var book models.Book
	err := scanner.Scan(
		&book.ID,
		&book.Title,
		&book.Author,
		&book.Year,
		&book.Genre,
		&book.TotalCopies,
		&book.AvailableCopies,
	)
	return book, err
}

func (r *BookRepository) List(ctx context.Context, search string) ([]models.Book, error) {
	c, cancel := ctx5(ctx)
	defer cancel()

	rows, err := r.db.QueryContext(c, `
		SELECT id, title, author, year, genre, total_copies, available_copies
		FROM books
		WHERE ($1 = '' OR title ILIKE '%' || $1 || '%' OR author ILIKE '%' || $1 || '%')
		ORDER BY id`, search)
	if err != nil {
		return nil, response.ServiceUnavailable("database query failed")
	}
	defer rows.Close()

	books := []models.Book{}
	for rows.Next() {
		book, err := scanBook(rows)
		if err != nil {
			return nil, response.Internal("failed to read book row")
		}
		books = append(books, book)
	}
	return books, rows.Err()
}

func (r *BookRepository) GetByID(ctx context.Context, id int64) (models.Book, error) {
	c, cancel := ctx5(ctx)
	defer cancel()

	book, err := scanBook(r.db.QueryRowContext(c, `
		SELECT id, title, author, year, genre, total_copies, available_copies
		FROM books WHERE id = $1`, id))
	if err == sql.ErrNoRows {
		return models.Book{}, response.NotFound("book not found")
	}
	if err != nil {
		return models.Book{}, response.Internal("failed to get book")
	}
	return book, nil
}

func (r *BookRepository) Create(ctx context.Context, book models.Book) (models.Book, error) {
	c, cancel := ctx5(ctx)
	defer cancel()

	err := r.db.QueryRowContext(c, `
		INSERT INTO books (title, author, year, genre, total_copies, available_copies)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, title, author, year, genre, total_copies, available_copies`,
		book.Title, book.Author, book.Year, book.Genre, book.TotalCopies, book.AvailableCopies,
	).Scan(&book.ID, &book.Title, &book.Author, &book.Year, &book.Genre, &book.TotalCopies, &book.AvailableCopies)
	if err != nil {
		return models.Book{}, response.Internal("failed to create book")
	}
	return book, nil
}

func (r *BookRepository) Update(ctx context.Context, book models.Book) (models.Book, error) {
	c, cancel := ctx5(ctx)
	defer cancel()

	err := r.db.QueryRowContext(c, `
		UPDATE books
		SET title = $1, author = $2, year = $3, genre = $4,
		    total_copies = $5, available_copies = $6
		WHERE id = $7
		RETURNING id, title, author, year, genre, total_copies, available_copies`,
		book.Title, book.Author, book.Year, book.Genre, book.TotalCopies, book.AvailableCopies, book.ID,
	).Scan(&book.ID, &book.Title, &book.Author, &book.Year, &book.Genre, &book.TotalCopies, &book.AvailableCopies)
	if err == sql.ErrNoRows {
		return models.Book{}, response.NotFound("book not found")
	}
	if err != nil {
		return models.Book{}, response.Internal("failed to update book")
	}
	return book, nil
}

func (r *BookRepository) Delete(ctx context.Context, id int64) error {
	c, cancel := ctx5(ctx)
	defer cancel()

	result, err := r.db.ExecContext(c, "DELETE FROM books WHERE id = $1", id)
	if err != nil {
		return response.Conflict("book cannot be deleted because it has loan records")
	}
	if affected, _ := result.RowsAffected(); affected == 0 {
		return response.NotFound("book not found")
	}
	return nil
}
