package handlers

import (
	"context"
	"net/http"
	"strconv"

	"github.com/dottzotb/library-management-api/internal/models"
	"github.com/dottzotb/library-management-api/internal/response"
)

type BookService interface {
	List(ctx context.Context, search string) ([]models.Book, error)
	Get(ctx context.Context, id int64) (models.Book, error)
	Create(ctx context.Context, book models.Book) (models.Book, error)
	Update(ctx context.Context, book models.Book) (models.Book, error)
	Delete(ctx context.Context, id int64) error
}

type BookHandler struct {
	service BookService
}

func NewBookHandler(service BookService) *BookHandler {
	return &BookHandler{service: service}
}

func (h *BookHandler) List(w http.ResponseWriter, r *http.Request) {
	books, err := h.service.List(r.Context(), r.URL.Query().Get("search"))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, books)
}

func (h *BookHandler) Search(w http.ResponseWriter, r *http.Request) {
	h.List(w, r)
}

func (h *BookHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		response.Error(w, err)
		return
	}
	book, err := h.service.Get(r.Context(), id)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, book)
}

func (h *BookHandler) Create(w http.ResponseWriter, r *http.Request) {
	var book models.Book
	if err := response.Decode(r, &book); err != nil {
		response.Error(w, err)
		return
	}
	created, err := h.service.Create(r.Context(), book)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusCreated, created)
}

func (h *BookHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		response.Error(w, err)
		return
	}
	var book models.Book
	if err := response.Decode(r, &book); err != nil {
		response.Error(w, err)
		return
	}
	book.ID = id
	updated, err := h.service.Update(r.Context(), book)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, updated)
}

func (h *BookHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		response.Error(w, err)
		return
	}
	if err := h.service.Delete(r.Context(), id); err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, map[string]string{"message": "book deleted"})
}

func pathID(r *http.Request) (int64, error) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		return 0, response.BadRequest("invalid id")
	}
	return id, nil
}
