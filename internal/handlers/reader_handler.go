package handlers

import (
	"context"
	"net/http"

	"github.com/dottzotb/library-management-api/internal/models"
	"github.com/dottzotb/library-management-api/internal/response"
)

type ReaderService interface {
	List(ctx context.Context, search string) ([]models.Reader, error)
	Get(ctx context.Context, id int64) (models.Reader, error)
	Create(ctx context.Context, reader models.Reader) (models.Reader, error)
	Update(ctx context.Context, reader models.Reader) (models.Reader, error)
	Delete(ctx context.Context, id int64) error
	History(ctx context.Context, id int64) ([]models.Loan, error)
}

type ReaderHandler struct {
	service ReaderService
}

func NewReaderHandler(service ReaderService) *ReaderHandler {
	return &ReaderHandler{service: service}
}

func (h *ReaderHandler) List(w http.ResponseWriter, r *http.Request) {
	readers, err := h.service.List(r.Context(), r.URL.Query().Get("search"))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, readers)
}

func (h *ReaderHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		response.Error(w, err)
		return
	}
	reader, err := h.service.Get(r.Context(), id)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, reader)
}

func (h *ReaderHandler) Create(w http.ResponseWriter, r *http.Request) {
	var reader models.Reader
	if err := response.Decode(r, &reader); err != nil {
		response.Error(w, err)
		return
	}
	created, err := h.service.Create(r.Context(), reader)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusCreated, created)
}

func (h *ReaderHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		response.Error(w, err)
		return
	}
	var reader models.Reader
	if err := response.Decode(r, &reader); err != nil {
		response.Error(w, err)
		return
	}
	reader.ID = id
	updated, err := h.service.Update(r.Context(), reader)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, updated)
}

func (h *ReaderHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		response.Error(w, err)
		return
	}
	if err := h.service.Delete(r.Context(), id); err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, map[string]string{"message": "reader deleted"})
}

func (h *ReaderHandler) History(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		response.Error(w, err)
		return
	}
	loans, err := h.service.History(r.Context(), id)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, loans)
}
