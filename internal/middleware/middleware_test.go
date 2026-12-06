package middleware

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

type fakeParser struct {
	userID int64
	role   string
	err    error
}

func (f fakeParser) ParseToken(token string) (int64, string, error) {
	return f.userID, f.role, f.err
}

func TestAuthenticateMissingToken(t *testing.T) {
	handler := Authenticate(fakeParser{})(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Fatal("next handler must not be called")
	}))

	w := httptest.NewRecorder()
	handler.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/books", nil))

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", w.Code)
	}
}

func TestAuthenticateInvalidToken(t *testing.T) {
	parser := fakeParser{err: errors.New("invalid token")}
	handler := Authenticate(parser)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Fatal("next handler must not be called")
	}))

	request := httptest.NewRequest(http.MethodGet, "/api/books", nil)
	request.Header.Set("Authorization", "Bearer invalid-token")

	w := httptest.NewRecorder()
	handler.ServeHTTP(w, request)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", w.Code)
	}
}

func TestAuthenticateValidToken(t *testing.T) {
	parser := fakeParser{userID: 7, role: "ADMIN"}
	var received Identity

	handler := Authenticate(parser)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		received, _ = IdentityFromContext(r.Context())
		w.WriteHeader(http.StatusOK)
	}))

	request := httptest.NewRequest(http.MethodGet, "/api/books", nil)
	request.Header.Set("Authorization", "Bearer valid-token")

	w := httptest.NewRecorder()
	handler.ServeHTTP(w, request)

	if w.Code != http.StatusOK || received.UserID != 7 || received.Role != "ADMIN" {
		t.Fatalf("unexpected result: status=%d identity=%v", w.Code, received)
	}
}

func TestRequireRoleForbidden(t *testing.T) {
	handler := RequireRole("ADMIN")(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Fatal("next handler must not be called")
	}))

	request := httptest.NewRequest(http.MethodGet, "/api/books", nil)
	request = request.WithContext(withIdentity(request.Context(), Identity{UserID: 1, Role: "USER"}))

	w := httptest.NewRecorder()
	handler.ServeHTTP(w, request)

	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403, got %d", w.Code)
	}
}

func TestRequireRoleAllowed(t *testing.T) {
	handler := RequireRole("USER", "ADMIN")(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	request := httptest.NewRequest(http.MethodGet, "/api/books", nil)
	request = request.WithContext(withIdentity(request.Context(), Identity{UserID: 1, Role: "USER"}))

	w := httptest.NewRecorder()
	handler.ServeHTTP(w, request)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
}
