package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"

	"github.com/dottzotb/library-management-api/internal/database"
	"github.com/dottzotb/library-management-api/internal/handlers"
	"github.com/dottzotb/library-management-api/internal/repository"
	"github.com/dottzotb/library-management-api/internal/router"
	"github.com/dottzotb/library-management-api/internal/services"
)

func main() {
	dsn := os.Getenv("DATABASE_URL")
	jwtSecret := os.Getenv("JWT_SECRET")
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	if dsn == "" || jwtSecret == "" {
		log.Fatal("DATABASE_URL and JWT_SECRET must be set")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	db, err := database.New(ctx, dsn)
	if err != nil {
		log.Fatalf("database connection failed: %v", err)
	}
	defer db.Close()

	bookRepo := repository.NewBookRepository(db)
	readerRepo := repository.NewReaderRepository(db)
	loanRepo := repository.NewLoanRepository(db)
	userRepo := repository.NewUserRepository(db)

	deps := router.Dependencies{
		Book:   handlers.NewBookHandler(services.NewBookService(bookRepo)),
		Reader: handlers.NewReaderHandler(services.NewReaderService(readerRepo, loanRepo)),
		Loan:   handlers.NewLoanHandler(services.NewLoanService(bookRepo, readerRepo, loanRepo)),
		Auth:   handlers.NewAuthHandler(services.NewAuthService(userRepo, jwtSecret)),
		Health: handlers.NewHealthHandler(db),
	}

	server := &http.Server{
		Addr:              ":" + port,
		Handler:           router.New(deps),
		ReadHeaderTimeout: 10 * time.Second,
	}

	log.Printf("Library Management API is listening on :%s", port)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}
