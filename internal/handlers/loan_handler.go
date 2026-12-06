package handlers

import (
	"context"
	"net/http"
	"strconv"

	"github.com/dottzotb/library-management-api/internal/models"
	"github.com/dottzotb/library-management-api/internal/response"
)

type LoanService interface {
	List(ctx context.Context, status string, readerID, bookID int64) ([]models.Loan, error)
	Get(ctx context.Context, id int64) (models.Loan, error)
	Borrow(ctx context.Context, bookID, readerID int64, days int) (models.Loan, error)
	Return(ctx context.Context, loanID int64) (models.Loan, error)
	History(ctx context.Context, readerID int64) ([]models.Loan, error)
	OverallStats(ctx context.Context) (models.OverallStats, error)
	BookStats(ctx context.Context) (models.BookStats, error)
	ReaderStats(ctx context.Context) (models.ReaderStats, error)
	LoanStats(ctx context.Context) (models.LoanStats, error)
}

type LoanHandler struct {
	service LoanService
}

func NewLoanHandler(service LoanService) *LoanHandler {
	return &LoanHandler{service: service}
}

func (h *LoanHandler) List(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	readerID, _ := strconv.ParseInt(query.Get("reader_id"), 10, 64)
	bookID, _ := strconv.ParseInt(query.Get("book_id"), 10, 64)

	loans, err := h.service.List(r.Context(), query.Get("status"), readerID, bookID)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, loans)
}

func (h *LoanHandler) Create(w http.ResponseWriter, r *http.Request) {
	var request struct {
		BookID   int64 `json:"book_id"`
		ReaderID int64 `json:"reader_id"`
		Days     int   `json:"days"`
	}
	if err := response.Decode(r, &request); err != nil {
		response.Error(w, err)
		return
	}

	loan, err := h.service.Borrow(r.Context(), request.BookID, request.ReaderID, request.Days)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusCreated, loan)
}

func (h *LoanHandler) Return(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		response.Error(w, err)
		return
	}
	loan, err := h.service.Return(r.Context(), id)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, loan)
}

func (h *LoanHandler) OverallStats(w http.ResponseWriter, r *http.Request) {
	stats, err := h.service.OverallStats(r.Context())
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, stats)
}

func (h *LoanHandler) BookStats(w http.ResponseWriter, r *http.Request) {
	stats, err := h.service.BookStats(r.Context())
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, stats)
}

func (h *LoanHandler) ReaderStats(w http.ResponseWriter, r *http.Request) {
	stats, err := h.service.ReaderStats(r.Context())
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, stats)
}

func (h *LoanHandler) LoanStats(w http.ResponseWriter, r *http.Request) {
	stats, err := h.service.LoanStats(r.Context())
	if err != nil {
		response.Error(w, err)
		return
	}
	response.JSON(w, http.StatusOK, stats)
}
