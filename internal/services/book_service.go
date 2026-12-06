package services

import (
	"context"
	"strings"
	"time"

	"github.com/dottzotb/library-management-api/internal/models"
	"github.com/dottzotb/library-management-api/internal/response"
)

type BookRepository interface {
	List(ctx context.Context, search string) ([]models.Book, error)
	GetByID(ctx context.Context, id int64) (models.Book, error)
	Create(ctx context.Context, book models.Book) (models.Book, error)
	Update(ctx context.Context, book models.Book) (models.Book, error)
	Delete(ctx context.Context, id int64) error
}

type BookService struct {
	repo BookRepository
}

func NewBookService(repo BookRepository) *BookService {
	return &BookService{repo: repo}
}

func (s *BookService) List(ctx context.Context, search string) ([]models.Book, error) {
	return s.repo.List(ctx, strings.TrimSpace(search))
}

func (s *BookService) Get(ctx context.Context, id int64) (models.Book, error) {
	if id <= 0 {
		return models.Book{}, response.BadRequest("invalid book id")
	}
	return s.repo.GetByID(ctx, id)
}

func (s *BookService) Create(ctx context.Context, book models.Book) (models.Book, error) {
	if err := validateBook(book); err != nil {
		return models.Book{}, err
	}
	return s.repo.Create(ctx, book)
}

func (s *BookService) Update(ctx context.Context, book models.Book) (models.Book, error) {
	if book.ID <= 0 {
		return models.Book{}, response.BadRequest("invalid book id")
	}
	if err := validateBook(book); err != nil {
		return models.Book{}, err
	}
	return s.repo.Update(ctx, book)
}

func (s *BookService) Delete(ctx context.Context, id int64) error {
	if id <= 0 {
		return response.BadRequest("invalid book id")
	}
	return s.repo.Delete(ctx, id)
}

func validateBook(book models.Book) error {
	if strings.TrimSpace(book.Title) == "" {
		return response.BadRequest("title is required")
	}
	if strings.TrimSpace(book.Author) == "" {
		return response.BadRequest("author is required")
	}
	currentYear := time.Now().Year()
	if book.Year < 1000 || book.Year > currentYear+1 {
		return response.BadRequest("year must be between 1000 and next year")
	}
	if book.TotalCopies <= 0 {
		return response.BadRequest("total_copies must be greater than 0")
	}
	if book.AvailableCopies < 0 || book.AvailableCopies > book.TotalCopies {
		return response.BadRequest("available_copies must be between 0 and total_copies")
	}
	if strings.TrimSpace(book.Genre) == "" {
		book.Genre = "general"
	}
	return nil
}
