package handlers

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/dottzotb/library-management-api/internal/models"
)

type fakeBookService struct {
	books []models.Book
}

func (f *fakeBookService) List(_ context.Context, _ string) ([]models.Book, error) {
	return f.books, nil
}

func (f *fakeBookService) Get(_ context.Context, id int64) (models.Book, error) {
	for _, book := range f.books {
		if book.ID == id {
			return book, nil
		}
	}
	return models.Book{}, responseNotFound()
}

func (f *fakeBookService) Create(_ context.Context, book models.Book) (models.Book, error) {
	book.ID = int64(len(f.books) + 1)
	f.books = append(f.books, book)
	return book, nil
}

func (f *fakeBookService) Update(_ context.Context, book models.Book) (models.Book, error) {
	return book, nil
}

func (f *fakeBookService) Delete(_ context.Context, _ int64) error {
	return nil
}

func TestCreateBookReturns201(t *testing.T) {
	handler := NewBookHandler(&fakeBookService{})

	body := `{"title":"Go in Action","author":"William Kennedy","year":2015,"genre":"programming","total_copies":3,"available_copies":3}`
	request := httptest.NewRequest(http.MethodPost, "/api/books", strings.NewReader(body))
	w := httptest.NewRecorder()

	handler.Create(w, request)

	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d", w.Code)
	}
}

func TestListBooksReturns200(t *testing.T) {
	service := &fakeBookService{books: []models.Book{{ID: 1, Title: "Test", Author: "Author", Year: 2024, Genre: "test", TotalCopies: 1, AvailableCopies: 1}}}
	handler := NewBookHandler(service)

	w := httptest.NewRecorder()
	handler.List(w, httptest.NewRequest(http.MethodGet, "/api/books", nil))

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
}

func TestGetBookNotFound(t *testing.T) {
	handler := NewBookHandler(&fakeBookService{})

	request := httptest.NewRequest(http.MethodGet, "/api/books/99", nil)
	request.SetPathValue("id", "99")
	w := httptest.NewRecorder()

	handler.Get(w, request)

	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", w.Code)
	}
}
