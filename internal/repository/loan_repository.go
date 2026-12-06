package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/dottzotb/library-management-api/internal/models"
	"github.com/dottzotb/library-management-api/internal/response"
)

type LoanRepository struct {
	db *sql.DB
}

func NewLoanRepository(db *sql.DB) *LoanRepository {
	return &LoanRepository{db: db}
}

func scanLoan(scanner interface{ Scan(dest ...any) error }) (models.Loan, error) {
	var loan models.Loan
	err := scanner.Scan(
		&loan.ID,
		&loan.BookID,
		&loan.ReaderID,
		&loan.BorrowedAt,
		&loan.DueDate,
		&loan.ReturnedAt,
		&loan.IsReturned,
	)
	return loan, err
}

func (r *LoanRepository) List(ctx context.Context, status string, readerID, bookID int64) ([]models.Loan, error) {
	c, cancel := ctx5(ctx)
	defer cancel()

	query := `
		SELECT id, book_id, reader_id, borrowed_at, due_date, returned_at, is_returned
		FROM loans
		WHERE 1 = 1`
	args := []any{}

	switch status {
	case "active":
		query += " AND is_returned = false"
	case "returned":
		query += " AND is_returned = true"
	}

	if readerID > 0 {
		args = append(args, readerID)
		query += fmt.Sprintf(" AND reader_id = $%d", len(args))
	}
	if bookID > 0 {
		args = append(args, bookID)
		query += fmt.Sprintf(" AND book_id = $%d", len(args))
	}
	query += " ORDER BY id DESC"

	rows, err := r.db.QueryContext(c, query, args...)
	if err != nil {
		return nil, response.ServiceUnavailable("database query failed")
	}
	defer rows.Close()

	loans := []models.Loan{}
	for rows.Next() {
		loan, err := scanLoan(rows)
		if err != nil {
			return nil, response.Internal("failed to read loan row")
		}
		loans = append(loans, loan)
	}
	return loans, rows.Err()
}

func (r *LoanRepository) GetByID(ctx context.Context, id int64) (models.Loan, error) {
	c, cancel := ctx5(ctx)
	defer cancel()

	loan, err := scanLoan(r.db.QueryRowContext(c, `
		SELECT id, book_id, reader_id, borrowed_at, due_date, returned_at, is_returned
		FROM loans WHERE id = $1`, id))
	if err == sql.ErrNoRows {
		return models.Loan{}, response.NotFound("loan not found")
	}
	if err != nil {
		return models.Loan{}, response.Internal("failed to get loan")
	}
	return loan, nil
}

func (r *LoanRepository) Borrow(ctx context.Context, bookID, readerID int64, days int) (models.Loan, error) {
	c, cancel := ctx5(ctx)
	defer cancel()

	tx, err := r.db.BeginTx(c, nil)
	if err != nil {
		return models.Loan{}, response.ServiceUnavailable("database is unavailable")
	}
	defer func() { _ = tx.Rollback() }()

	var availableCopies int
	err = tx.QueryRowContext(c, `
		SELECT available_copies FROM books WHERE id = $1 FOR UPDATE`, bookID).Scan(&availableCopies)
	if errors.Is(err, sql.ErrNoRows) {
		return models.Loan{}, response.NotFound("book not found")
	}
	if err != nil {
		return models.Loan{}, response.Internal("failed to lock book")
	}
	if availableCopies <= 0 {
		return models.Loan{}, response.Conflict("no available copies of this book")
	}

	var isActive bool
	err = tx.QueryRowContext(c, `
		SELECT is_active FROM readers WHERE id = $1 FOR UPDATE`, readerID).Scan(&isActive)
	if errors.Is(err, sql.ErrNoRows) {
		return models.Loan{}, response.NotFound("reader not found")
	}
	if err != nil {
		return models.Loan{}, response.Internal("failed to lock reader")
	}
	if !isActive {
		return models.Loan{}, response.Conflict("reader is not active")
	}

	var activeLoans int
	err = tx.QueryRowContext(c, `
		SELECT COUNT(*) FROM loans WHERE reader_id = $1 AND is_returned = false`, readerID).Scan(&activeLoans)
	if err != nil {
		return models.Loan{}, response.Internal("failed to count active loans")
	}
	if activeLoans >= 5 {
		return models.Loan{}, response.Conflict("reader has reached the limit of 5 active loans")
	}

	if _, err = tx.ExecContext(c, `
		UPDATE books SET available_copies = available_copies - 1 WHERE id = $1`, bookID); err != nil {
		return models.Loan{}, response.Internal("failed to update book availability")
	}

	var loan models.Loan
	err = tx.QueryRowContext(c, `
		INSERT INTO loans (book_id, reader_id, borrowed_at, due_date, is_returned)
		VALUES ($1, $2, NOW(), NOW() + ($3 || ' days')::interval, false)
		RETURNING id, borrowed_at, due_date`, bookID, readerID, days,
	).Scan(&loan.ID, &loan.BorrowedAt, &loan.DueDate)
	if err != nil {
		return models.Loan{}, response.Internal("failed to create loan")
	}

	loan.BookID = bookID
	loan.ReaderID = readerID
	loan.IsReturned = false

	if err = tx.Commit(); err != nil {
		return models.Loan{}, response.Internal("failed to commit loan transaction")
	}
	return loan, nil
}

func (r *LoanRepository) Return(ctx context.Context, loanID int64) (models.Loan, error) {
	c, cancel := ctx5(ctx)
	defer cancel()

	tx, err := r.db.BeginTx(c, nil)
	if err != nil {
		return models.Loan{}, response.ServiceUnavailable("database is unavailable")
	}
	defer func() { _ = tx.Rollback() }()

	var bookID int64
	var isReturned bool
	err = tx.QueryRowContext(c, `
		SELECT book_id, is_returned FROM loans WHERE id = $1 FOR UPDATE`, loanID).Scan(&bookID, &isReturned)
	if errors.Is(err, sql.ErrNoRows) {
		return models.Loan{}, response.NotFound("loan not found")
	}
	if err != nil {
		return models.Loan{}, response.Internal("failed to lock loan")
	}
	if isReturned {
		return models.Loan{}, response.Conflict("loan already returned")
	}

	if _, err = tx.ExecContext(c, `
		UPDATE loans SET returned_at = NOW(), is_returned = true WHERE id = $1`, loanID); err != nil {
		return models.Loan{}, response.Internal("failed to return loan")
	}
	if _, err = tx.ExecContext(c, `
		UPDATE books SET available_copies = available_copies + 1 WHERE id = $1`, bookID); err != nil {
		return models.Loan{}, response.Internal("failed to restore book availability")
	}

	if err = tx.Commit(); err != nil {
		return models.Loan{}, response.Internal("failed to commit return transaction")
	}

	return r.GetByID(ctx, loanID)
}

func (r *LoanRepository) ListByReader(ctx context.Context, readerID int64) ([]models.Loan, error) {
	c, cancel := ctx5(ctx)
	defer cancel()

	rows, err := r.db.QueryContext(c, `
		SELECT id, book_id, reader_id, borrowed_at, due_date, returned_at, is_returned
		FROM loans WHERE reader_id = $1 ORDER BY id DESC`, readerID)
	if err != nil {
		return nil, response.ServiceUnavailable("database query failed")
	}
	defer rows.Close()

	loans := []models.Loan{}
	for rows.Next() {
		loan, err := scanLoan(rows)
		if err != nil {
			return nil, response.Internal("failed to read loan row")
		}
		loans = append(loans, loan)
	}
	return loans, rows.Err()
}

func (r *LoanRepository) CountActiveByReader(ctx context.Context, readerID int64) (int, error) {
	c, cancel := ctx5(ctx)
	defer cancel()

	var count int
	err := r.db.QueryRowContext(c, `
		SELECT COUNT(*) FROM loans WHERE reader_id = $1 AND is_returned = false`, readerID).Scan(&count)
	if err != nil {
		return 0, response.Internal("failed to count active loans")
	}
	return count, nil
}

func (r *LoanRepository) StatsOverall(ctx context.Context) (models.OverallStats, error) {
	c, cancel := ctx5(ctx)
	defer cancel()

	var stats models.OverallStats
	err := r.db.QueryRowContext(c, `
		SELECT
			(SELECT COUNT(*) FROM books),
			(SELECT COALESCE(SUM(total_copies), 0) FROM books),
			(SELECT COALESCE(SUM(available_copies), 0) FROM books),
			(SELECT COUNT(*) FROM readers),
			(SELECT COUNT(*) FROM readers WHERE is_active),
			(SELECT COUNT(*) FROM loans),
			(SELECT COUNT(*) FROM loans WHERE is_returned = false),
			(SELECT COUNT(*) FROM loans WHERE is_returned = true)`).Scan(
		&stats.TotalBooks, &stats.TotalCopies, &stats.AvailableCopies,
		&stats.TotalReaders, &stats.ActiveReaders,
		&stats.TotalLoans, &stats.ActiveLoans, &stats.ReturnedLoans,
	)
	if err != nil {
		return models.OverallStats{}, response.Internal("failed to calculate statistics")
	}
	return stats, nil
}

func (r *LoanRepository) StatsBooks(ctx context.Context) (models.BookStats, error) {
	c, cancel := ctx5(ctx)
	defer cancel()

	var stats models.BookStats
	err := r.db.QueryRowContext(c, `
		SELECT COUNT(*), COALESCE(SUM(total_copies), 0), COALESCE(SUM(available_copies), 0),
		       COUNT(DISTINCT genre)
		FROM books`).Scan(
		&stats.TotalBooks, &stats.TotalCopies, &stats.AvailableCopies, &stats.DistinctGenres)
	if err != nil {
		return models.BookStats{}, response.Internal("failed to calculate book statistics")
	}
	return stats, nil
}

func (r *LoanRepository) StatsReaders(ctx context.Context) (models.ReaderStats, error) {
	c, cancel := ctx5(ctx)
	defer cancel()

	var stats models.ReaderStats
	err := r.db.QueryRowContext(c, `
		SELECT COUNT(*),
		       COUNT(*) FILTER (WHERE is_active),
		       COUNT(*) FILTER (WHERE NOT is_active)
		FROM readers`).Scan(&stats.TotalReaders, &stats.ActiveReaders, &stats.InactiveReaders)
	if err != nil {
		return models.ReaderStats{}, response.Internal("failed to calculate reader statistics")
	}
	return stats, nil
}

func (r *LoanRepository) StatsLoans(ctx context.Context) (models.LoanStats, error) {
	c, cancel := ctx5(ctx)
	defer cancel()

	var stats models.LoanStats
	err := r.db.QueryRowContext(c, `
		SELECT COUNT(*),
		       COUNT(*) FILTER (WHERE NOT is_returned),
		       COUNT(*) FILTER (WHERE is_returned)
		FROM loans`).Scan(&stats.TotalLoans, &stats.ActiveLoans, &stats.ReturnedLoans)
	if err != nil {
		return models.LoanStats{}, response.Internal("failed to calculate loan statistics")
	}
	return stats, nil
}
