package services

import (
	"context"
	"strings"

	"github.com/dottzotb/library-management-api/internal/models"
	"github.com/dottzotb/library-management-api/internal/response"
)

type ReaderRepository interface {
	List(ctx context.Context, search string) ([]models.Reader, error)
	GetByID(ctx context.Context, id int64) (models.Reader, error)
	Create(ctx context.Context, reader models.Reader) (models.Reader, error)
	Update(ctx context.Context, reader models.Reader) (models.Reader, error)
	Delete(ctx context.Context, id int64) error
}

type ReaderLoanCounter interface {
	CountActiveByReader(ctx context.Context, readerID int64) (int, error)
}

type ReaderService struct {
	repo  ReaderRepository
	loans ReaderLoanCounter
}

func NewReaderService(repo ReaderRepository, loans ReaderLoanCounter) *ReaderService {
	return &ReaderService{repo: repo, loans: loans}
}

func (s *ReaderService) List(ctx context.Context, search string) ([]models.Reader, error) {
	return s.repo.List(ctx, strings.TrimSpace(search))
}

func (s *ReaderService) Get(ctx context.Context, id int64) (models.Reader, error) {
	if id <= 0 {
		return models.Reader{}, response.BadRequest("invalid reader id")
	}
	return s.repo.GetByID(ctx, id)
}

func (s *ReaderService) Create(ctx context.Context, reader models.Reader) (models.Reader, error) {
	if err := validateReader(reader); err != nil {
		return models.Reader{}, err
	}
	return s.repo.Create(ctx, reader)
}

func (s *ReaderService) Update(ctx context.Context, reader models.Reader) (models.Reader, error) {
	if reader.ID <= 0 {
		return models.Reader{}, response.BadRequest("invalid reader id")
	}
	if err := validateReader(reader); err != nil {
		return models.Reader{}, err
	}
	return s.repo.Update(ctx, reader)
}

func (s *ReaderService) Delete(ctx context.Context, id int64) error {
	if id <= 0 {
		return response.BadRequest("invalid reader id")
	}
	active, err := s.loans.CountActiveByReader(ctx, id)
	if err != nil {
		return err
	}
	if active > 0 {
		return response.Conflict("reader has active loans and cannot be deleted")
	}
	return s.repo.Delete(ctx, id)
}

func (s *ReaderService) History(ctx context.Context, id int64) ([]models.Loan, error) {
	if id <= 0 {
		return nil, response.BadRequest("invalid reader id")
	}
	if _, err := s.repo.GetByID(ctx, id); err != nil {
		return nil, err
	}
	return s.loans.ListByReader(ctx, id)
}

func validateReader(reader models.Reader) error {
	if strings.TrimSpace(reader.FirstName) == "" || strings.TrimSpace(reader.LastName) == "" {
		return response.BadRequest("first_name and last_name are required")
	}
	if !strings.Contains(reader.Email, "@") || !strings.Contains(reader.Email, ".") {
		return response.BadRequest("valid email is required")
	}
	if reader.Age < 0 || reader.Age > 120 {
		return response.BadRequest("age must be between 0 and 120")
	}
	return nil
}
