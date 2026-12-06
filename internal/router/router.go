package router

import (
	"encoding/json"
	"net/http"

	"github.com/dottzotb/library-management-api/internal/handlers"
	"github.com/dottzotb/library-management-api/internal/middleware"
	"github.com/dottzotb/library-management-api/internal/response"
)

type Dependencies struct {
	Book   *handlers.BookHandler
	Reader *handlers.ReaderHandler
	Loan   *handlers.LoanHandler
	Auth   *handlers.AuthHandler
	Health *handlers.HealthHandler
}

func New(deps Dependencies) http.Handler {
	mux := http.NewServeMux()

	mux.Handle("GET /api/health", http.HandlerFunc(deps.Health.Health))
	mux.Handle("GET /api/health/db", http.HandlerFunc(deps.Health.HealthDB))
	mux.Handle("POST /api/auth/register", http.HandlerFunc(deps.Auth.Register))
	mux.Handle("POST /api/auth/login", http.HandlerFunc(deps.Auth.Login))

	auth := middleware.Authenticate(deps.Auth)
	protected := func(roles []string, handler http.HandlerFunc) http.Handler {
		return auth(middleware.RequireRole(roles...)(handler))
	}

	userAdmin := []string{"USER", "ADMIN"}
	admin := []string{"ADMIN"}

	mux.Handle("GET /api/books", protected(userAdmin, deps.Book.List))
	mux.Handle("GET /api/books/search", protected(userAdmin, deps.Book.Search))
	mux.Handle("GET /api/books/{id}", protected(userAdmin, deps.Book.Get))
	mux.Handle("POST /api/books", protected(admin, deps.Book.Create))
	mux.Handle("PUT /api/books/{id}", protected(admin, deps.Book.Update))
	mux.Handle("DELETE /api/books/{id}", protected(admin, deps.Book.Delete))

	mux.Handle("GET /api/readers", protected(admin, deps.Reader.List))
	mux.Handle("GET /api/readers/{id}", protected(admin, deps.Reader.Get))
	mux.Handle("POST /api/readers", protected(admin, deps.Reader.Create))
	mux.Handle("PUT /api/readers/{id}", protected(admin, deps.Reader.Update))
	mux.Handle("DELETE /api/readers/{id}", protected(admin, deps.Reader.Delete))
	mux.Handle("GET /api/readers/{id}/loans", protected(admin, deps.Reader.History))

	mux.Handle("GET /api/loans", protected(admin, deps.Loan.List))
	mux.Handle("POST /api/loans", protected(admin, deps.Loan.Create))
	mux.Handle("PUT /api/loans/{id}/return", protected(admin, deps.Loan.Return))

	mux.Handle("GET /api/statistics", protected(admin, deps.Loan.OverallStats))
	mux.Handle("GET /api/statistics/books", protected(admin, deps.Loan.BookStats))
	mux.Handle("GET /api/statistics/readers", protected(admin, deps.Loan.ReaderStats))
	mux.Handle("GET /api/statistics/loans", protected(admin, deps.Loan.LoanStats))

	mux.Handle("GET /api/auth/me", auth(http.HandlerFunc(deps.Auth.Me)))

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		response.Error(w, response.NotFound("route not found"))
	})

	return middleware.Logging(jsonErrors(mux))
}

func jsonErrors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(&errorWriter{ResponseWriter: w}, r)
	})
}

type errorWriter struct {
	http.ResponseWriter
	intercepted bool
}

func (w *errorWriter) WriteHeader(code int) {
	if !w.intercepted && (code == http.StatusNotFound || code == http.StatusMethodNotAllowed) {
		w.intercepted = true
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.ResponseWriter.WriteHeader(code)

		message, errorCode := "route not found", "NOT_FOUND"
		if code == http.StatusMethodNotAllowed {
			message, errorCode = "method not allowed", "METHOD_NOT_ALLOWED"
		}
		_ = json.NewEncoder(w).Encode(response.APIResponse{
			StatusCode:   code,
			IsSuccess:    false,
			ErrorCode:    &errorCode,
			ErrorMessage: &message,
		})
		return
	}
	w.ResponseWriter.WriteHeader(code)
}

func (w *errorWriter) Write(data []byte) (int, error) {
	if w.intercepted {
		return len(data), nil
	}
	return w.ResponseWriter.Write(data)
}
