package services

import (
	"context"
	"errors"
	"testing"

	"github.com/dottzotb/library-management-api/internal/models"
	"github.com/dottzotb/library-management-api/internal/response"
)

type fakeBookFinder struct {
	book models.Book
	err  error
}

func (f fakeBookFinder) GetByID(_ context.Context, _ int64) (models.Book, error) {
	return f.book, f.err
}

type fakeReaderFinder struct {
	reader models.Reader
	err    error
}

func (f fakeReaderFinder) GetByID(_ context.Context, _ int64) (models.Reader, error) {
	return f.reader, f.err
}

type fakeLoanRepo struct {
	activeLoans int
	borrowErr   error
	borrowed    bool
}

func (f *fakeLoanRepo) List(_ context.Context, _ string, _, _ int64) ([]models.Loan, error) {
	return nil, nil
}

func (f *fakeLoanRepo) GetByID(_ context.Context, _ int64) (models.Loan, error) {
	return models.Loan{}, nil
}

func (f *fakeLoanRepo) Borrow(_ context.Context, _, _ int64, _ int) (models.Loan, error) {
	if f.borrowErr != nil {
		return models.Loan{}, f.borrowErr
	}
	f.borrowed = true
	return models.Loan{ID: 1, BookID: 1, ReaderID: 1}, nil
}

func (f *fakeLoanRepo) Return(_ context.Context, _ int64) (models.Loan, error) {
	return models.Loan{}, nil
}

func (f *fakeLoanRepo) ListByReader(_ context.Context, _ int64) ([]models.Loan, error) {
	return nil, nil
}

func (f *fakeLoanRepo) CountActiveByReader(_ context.Context, _ int64) (int, error) {
	return f.activeLoans, nil
}

func (f *fakeLoanRepo) StatsOverall(_ context.Context) (models.OverallStats, error) {
	return models.OverallStats{}, nil
}

func (f *fakeLoanRepo) StatsBooks(_ context.Context) (models.BookStats, error) {
	return models.BookStats{}, nil
}

func (f *fakeLoanRepo) StatsReaders(_ context.Context) (models.ReaderStats, error) {
	return models.ReaderStats{}, nil
}

func (f *fakeLoanRepo) StatsLoans(_ context.Context) (models.LoanStats, error) {
	return models.LoanStats{}, nil
}

func newLoanService(activeLoans int, borrowErr error) *LoanService {
	return NewLoanService(
		fakeBookFinder{book: models.Book{ID: 1, AvailableCopies: 1}},
		fakeReaderFinder{reader: models.Reader{ID: 1, IsActive: true}},
		&fakeLoanRepo{activeLoans: activeLoans, borrowErr: borrowErr},
	)
}

func TestBorrowSuccess(t *testing.T) {
	service := newLoanService(0, nil)

	loan, err := service.Borrow(context.Background(), 1, 1, 14)
	if err != nil || loan.ID != 1 {
		t.Fatalf("expected successful borrow, got loan=%v err=%v", loan, err)
	}
}

func TestBorrowLimitReached(t *testing.T) {
	service := newLoanService(5, nil)

	_, err := service.Borrow(context.Background(), 1, 1, 14)
	var appErr *response.AppError
	if !errors.As(err, &appErr) || appErr.Status != 409 {
		t.Fatalf("expected 409, got %v", err)
	}
}

func TestBorrowNoAvailableCopies(t *testing.T) {
	service := NewLoanService(
		fakeBookFinder{book: models.Book{ID: 1, AvailableCopies: 0}},
		fakeReaderFinder{reader: models.Reader{ID: 1, IsActive: true}},
		&fakeLoanRepo{},
	)

	_, err := service.Borrow(context.Background(), 1, 1, 14)
	var appErr *response.AppError
	if !errors.As(err, &appErr) || appErr.Status != 409 {
		t.Fatalf("expected 409, got %v", err)
	}
}

func TestReturnAlreadyReturned(t *testing.T) {
	repo := &fakeLoanRepo{}
	service := NewLoanService(fakeBookFinder{}, fakeReaderFinder{}, repo)

	_, err := service.Return(context.Background(), 1)
	var appErr *response.AppError
	if !errors.As(err, &appErr) || appErr.Status != 409 {
		t.Fatalf("expected 409, got %v", err)
	}
}
