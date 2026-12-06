package repository

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"

	"github.com/dottzotb/library-management-api/internal/models"
)

func integrationDB(t *testing.T) *sql.DB {
	t.Helper()

	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is not set; skipping PostgreSQL integration test")
	}

	db, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatalf("cannot open test database: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		t.Fatalf("cannot connect to test database: %v", err)
	}

	t.Cleanup(func() { _ = db.Close() })
	return db
}

func TestBookCRUDIntegration(t *testing.T) {
	db := integrationDB(t)
	repo := NewBookRepository(db)
	ctx := context.Background()

	suffix := time.Now().UnixNano()
	book := models.Book{
		Title:           fmt.Sprintf("Integration Book %d", suffix),
		Author:          "Integration Author",
		Year:            2024,
		Genre:           "integration",
		TotalCopies:     3,
		AvailableCopies: 3,
	}

	created, err := repo.Create(ctx, book)
	if err != nil {
		t.Fatalf("create failed: %v", err)
	}
	if created.ID == 0 {
		t.Fatal("created book must have an ID")
	}

	got, err := repo.GetByID(ctx, created.ID)
	if err != nil || got.Title != book.Title {
		t.Fatalf("get failed: book=%v err=%v", got, err)
	}

	got.Title = "Updated Integration Book"
	updated, err := repo.Update(ctx, got)
	if err != nil || updated.Title != got.Title {
		t.Fatalf("update failed: book=%v err=%v", updated, err)
	}

	if err := repo.Delete(ctx, created.ID); err != nil {
		t.Fatalf("delete failed: %v", err)
	}

	if _, err := repo.GetByID(ctx, created.ID); err == nil {
		t.Fatal("expected not found after deletion")
	}
}

func TestBorrowTransactionConcurrencyIntegration(t *testing.T) {
	db := integrationDB(t)
	books := NewBookRepository(db)
	readers := NewReaderRepository(db)
	loans := NewLoanRepository(db)
	ctx := context.Background()

	suffix := time.Now().UnixNano()

	book, err := books.Create(ctx, models.Book{
		Title:           fmt.Sprintf("Concurrency Book %d", suffix),
		Author:          "Concurrency Author",
		Year:            2024,
		Genre:           "integration",
		TotalCopies:     1,
		AvailableCopies: 1,
	})
	if err != nil {
		t.Fatalf("create book failed: %v", err)
	}

	readerIDs := make([]int64, 0, 2)
	for i := 0; i < 2; i++ {
		reader, err := readers.Create(ctx, models.Reader{
			FirstName: "Test",
			LastName:  fmt.Sprintf("Reader%d", i),
			Email:     fmt.Sprintf("reader%d-%d@example.com", i, suffix),
			Age:       25,
			IsActive:  true,
		})
		if err != nil {
			t.Fatalf("create reader failed: %v", err)
		}
		readerIDs = append(readerIDs, reader.ID)
	}

	var successes atomic.Int64
	var wg sync.WaitGroup

	for _, readerID := range readerIDs {
		wg.Add(1)
		go func(readerID int64) {
			defer wg.Done()
			_, err := loans.Borrow(ctx, book.ID, readerID, 14)
			if err == nil {
				successes.Add(1)
			}
		}(readerID)
	}
	wg.Wait()

	if successes.Load() != 1 {
		t.Fatalf("expected exactly 1 successful concurrent borrow, got %d", successes.Load())
	}

	final, err := books.GetByID(ctx, book.ID)
	if err != nil || final.AvailableCopies != 0 {
		t.Fatalf("expected 0 available copies, got book=%v err=%v", final, err)
	}
}
