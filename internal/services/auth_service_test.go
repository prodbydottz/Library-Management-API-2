package services

import (
	"context"
	"errors"
	"testing"

	"golang.org/x/crypto/bcrypt"

	"github.com/dottzotb/library-management-api/internal/models"
	"github.com/dottzotb/library-management-api/internal/response"
)

type fakeUserRepo struct {
	users   map[string]models.User
	nextID  int64
	createE error
}

func (f *fakeUserRepo) Create(_ context.Context, user models.User) (models.User, error) {
	if f.createE != nil {
		return models.User{}, f.createE
	}
	f.nextID++
	user.ID = f.nextID
	f.users[user.Email] = user
	f.users[user.Username] = user
	return user, nil
}

func (f *fakeUserRepo) GetByUsernameOrEmail(_ context.Context, login string) (models.User, error) {
	user, ok := f.users[login]
	if !ok {
		return models.User{}, response.Unauthorized("invalid credentials")
	}
	return user, nil
}

func (f *fakeUserRepo) GetByID(_ context.Context, id int64) (models.User, error) {
	for _, user := range f.users {
		if user.ID == id {
			return user, nil
		}
	}
	return models.User{}, response.NotFound("user not found")
}

func TestRegisterHashesPassword(t *testing.T) {
	repo := &fakeUserRepo{users: map[string]models.User{}}
	service := NewAuthService(repo, "test-secret")

	user, err := service.Register(context.Background(), "dottz", "dottz@example.com", "password123")
	if err != nil {
		t.Fatalf("register failed: %v", err)
	}
	if user.Role != "USER" {
		t.Fatalf("expected USER role, got %s", user.Role)
	}

	stored := repo.users["dottz@example.com"]
	if stored.PasswordHash == "password123" {
		t.Fatal("password must not be stored in plain text")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(stored.PasswordHash), []byte("password123")); err != nil {
		t.Fatalf("stored hash is invalid: %v", err)
	}
}

func TestLoginSuccessAndJWT(t *testing.T) {
	repo := &fakeUserRepo{users: map[string]models.User{}}
	service := NewAuthService(repo, "test-secret")

	if _, err := service.Register(context.Background(), "dottz", "dottz@example.com", "password123"); err != nil {
		t.Fatalf("register failed: %v", err)
	}

	token, user, err := service.Login(context.Background(), "dottz@example.com", "password123")
	if err != nil {
		t.Fatalf("login failed: %v", err)
	}
	if token == "" || user.Username != "dottz" {
		t.Fatalf("unexpected login result: token=%q user=%v", token, user)
	}

	userID, role, err := service.ParseToken(token)
	if err != nil || userID != user.ID || role != "USER" {
		t.Fatalf("token validation failed: userID=%d role=%q err=%v", userID, role, err)
	}
}

func TestLoginWrongPassword(t *testing.T) {
	repo := &fakeUserRepo{users: map[string]models.User{}}
	service := NewAuthService(repo, "test-secret")

	if _, err := service.Register(context.Background(), "dottz", "dottz@example.com", "password123"); err != nil {
		t.Fatalf("register failed: %v", err)
	}

	_, _, err := service.Login(context.Background(), "dottz@example.com", "wrong-password")
	var appErr *response.AppError
	if !errors.As(err, &appErr) || appErr.Status != 401 {
		t.Fatalf("expected 401, got %v", err)
	}
}
