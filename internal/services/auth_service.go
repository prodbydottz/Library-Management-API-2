package services

import (
	"context"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"

	"github.com/dottzotb/library-management-api/internal/models"
	"github.com/dottzotb/library-management-api/internal/response"
)

type UserRepository interface {
	Create(ctx context.Context, user models.User) (models.User, error)
	GetByUsernameOrEmail(ctx context.Context, login string) (models.User, error)
	GetByID(ctx context.Context, id int64) (models.User, error)
}

type AuthService struct {
	repo   UserRepository
	secret []byte
}

func NewAuthService(repo UserRepository, secret string) *AuthService {
	return &AuthService{repo: repo, secret: []byte(secret)}
}

func (s *AuthService) Register(ctx context.Context, username, email, password string) (models.User, error) {
	username = strings.TrimSpace(username)
	email = strings.TrimSpace(strings.ToLower(email))

	if len(username) < 3 {
		return models.User{}, response.BadRequest("username must contain at least 3 characters")
	}
	if !strings.Contains(email, "@") || !strings.Contains(email, ".") {
		return models.User{}, response.BadRequest("valid email is required")
	}
	if len(password) < 8 {
		return models.User{}, response.BadRequest("password must contain at least 8 characters")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return models.User{}, response.Internal("failed to hash password")
	}

	user, err := s.repo.Create(ctx, models.User{
		Username:     username,
		Email:        email,
		PasswordHash: string(hash),
		Role:         "USER",
	})
	if err != nil {
		return models.User{}, err
	}
	user.PasswordHash = ""
	return user, nil
}

func (s *AuthService) Login(ctx context.Context, login, password string) (string, models.User, error) {
	user, err := s.repo.GetByUsernameOrEmail(ctx, strings.TrimSpace(login))
	if err != nil {
		return "", models.User{}, response.Unauthorized("invalid credentials")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return "", models.User{}, response.Unauthorized("invalid credentials")
	}

	token, err := s.generateToken(user)
	if err != nil {
		return "", models.User{}, response.Internal("failed to create token")
	}
	user.PasswordHash = ""
	return token, user, nil
}

func (s *AuthService) Me(ctx context.Context, userID int64) (models.User, error) {
	user, err := s.repo.GetByID(ctx, userID)
	if err != nil {
		return models.User{}, err
	}
	user.PasswordHash = ""
	return user, nil
}

func (s *AuthService) generateToken(user models.User) (string, error) {
	claims := jwt.MapClaims{
		"sub":  user.ID,
		"role": user.Role,
		"exp":  time.Now().Add(24 * time.Hour).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(s.secret)
}

func (s *AuthService) ParseToken(tokenString string) (int64, string, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (any, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, response.Unauthorized("invalid token")
		}
		return s.secret, nil
	})
	if err != nil || !token.Valid {
		return 0, "", response.Unauthorized("invalid or expired token")
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return 0, "", response.Unauthorized("invalid token claims")
	}

	sub, ok := claims["sub"].(float64)
	if !ok {
		return 0, "", response.Unauthorized("invalid token subject")
	}
	role, _ := claims["role"].(string)

	return int64(sub), role, nil
}
