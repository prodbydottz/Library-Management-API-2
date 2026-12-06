package handlers

import (
	"context"
	"database/sql"
	"net/http"
	"time"

	"github.com/dottzotb/library-management-api/internal/response"
)

type HealthHandler struct {
	db *sql.DB
}

func NewHealthHandler(db *sql.DB) *HealthHandler {
	return &HealthHandler{db: db}
}

func (h *HealthHandler) Health(w http.ResponseWriter, r *http.Request) {
	response.JSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *HealthHandler) HealthDB(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()

	if err := h.db.PingContext(ctx); err != nil {
		response.Error(w, response.ServiceUnavailable("database is unavailable"))
		return
	}
	response.JSON(w, http.StatusOK, map[string]string{"status": "ok", "database": "up"})
}
