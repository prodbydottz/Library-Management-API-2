package services

import (
	"context"

	"github.com/dottzotb/library-management-api/internal/models"
	"github.com/dottzotb/library-management-api/internal/response"
)

type BookFinder interface {
	GetByID(ctx context.Context, id int64) (models.Book, error)
}

type ReaderFinder interface {
	GetByID(ctx context.Context, id int64) (models.Reader, error)
}

type LoanRepository interface {
	List(ctx context.Context, status string, readerID, bookID int64) ([]models.Loan, error)
	GetByID(ctx context.Context, id int64) (models.Loan, error)
	Borrow(ctx context.Context, bookID, readerID int64, days int) (models.Loan, error)
	Return(ctx context.Context, loanID int64) (models.Loan, error)
	ListByReader(ctx context.Context, readerID int64) ([]models.Loan, error)
	CountActiveByReader(ctx context.Context, readerID int64) (int, error)
	StatsOverall(ctx context.Context) (models.OverallStats, error)
	StatsBooks(ctx context.Context) (models.BookStats, error)
	StatsReaders(ctx context.Context) (models.ReaderStats, error)
	StatsLoans(ctx context.Context) (models.LoanStats, error)
}

type LoanService struct {
	books   BookFinder
	readers ReaderFinder
	repo    LoanRepository
}

func NewLoanService(books BookFinder, readers ReaderFinder, repo LoanRepository) *LoanService {
	return &LoanService{books: books, readers: readers, repo: repo}
}

func (s *LoanService) List(ctx context.Context, status string, readerID, bookID int64) ([]models.Loan, error) {
	if status != "" && status != "active" && status != "returned" {
		return nil, response.BadRequest("status must be active or returned")
	}
	return s.repo.List(ctx, status, readerID, bookID)
}

func (s *LoanService) Get(ctx context.Context, id int64) (models.Loan, error) {
	if id <= 0 {
		return models.Loan{}, response.BadRequest("invalid loan id")
	}
	return s.repo.GetByID(ctx, id)
}

func (s *LoanService) Borrow(ctx context.Context, bookID, readerID int64, days int) (models.Loan, error) {
	if bookID <= 0 || readerID <= 0 {
		return models.Loan{}, response.BadRequest("book_id and reader_id are required")
	}
	if days <= 0 {
		days = 14
	}
	if days > 60 {
		return models.Loan{}, response.BadRequest("loan period cannot exceed 60 days")
	}

	book, err := s.books.GetByID(ctx, bookID)
	if err != nil {
		return models.Loan{}, err
	}
	if book.AvailableCopies <= 0 {
		return models.Loan{}, response.Conflict("no available copies of this book")
	}

	reader, err := s.readers.GetByID(ctx, readerID)
	if err != nil {
		return models.Loan{}, err
	}
	if !reader.IsActive {
		return models.Loan{}, response.Conflict("reader is not active")
	}

	active, err := s.repo.CountActiveByReader(ctx, readerID)
	if err != nil {
		return models.Loan{}, err
	}
	if active >= 5 {
		return models.Loan{}, response.Conflict("reader has reached the limit of 5 active loans")
	}

	return s.repo.Borrow(ctx, bookID, readerID, days)
}

func (s *LoanService) Return(ctx context.Context, loanID int64) (models.Loan, error) {
	if loanID <= 0 {
		return models.Loan{}, response.BadRequest("invalid loan id")
	}
	loan, err := s.repo.GetByID(ctx, loanID)
	if err != nil {
		return models.Loan{}, err
	}
	if loan.IsReturned {
		return models.Loan{}, response.Conflict("loan already returned")
	}
	return s.repo.Return(ctx, loanID)
}

func (s *LoanService) History(ctx context.Context, readerID int64) ([]models.Loan, error) {
	if readerID <= 0 {
		return nil, response.BadRequest("invalid reader id")
	}
	return s.repo.ListByReader(ctx, readerID)
}

func (s *LoanService) OverallStats(ctx context.Context) (models.OverallStats, error) {
	return s.repo.StatsOverall(ctx)
}

func (s *LoanService) BookStats(ctx context.Context) (models.BookStats, error) {
	return s.repo.StatsBooks(ctx)
}

func (s *LoanService) ReaderStats(ctx context.Context) (models.ReaderStats, error) {
	return s.repo.StatsReaders(ctx)
}

func (s *LoanService) LoanStats(ctx context.Context) (models.LoanStats, error) {
	return s.repo.StatsLoans(ctx)
}
