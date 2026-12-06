-- Library Management API: initial PostgreSQL schema
CREATE TABLE IF NOT EXISTS users (
    id            BIGSERIAL PRIMARY KEY,
    username      TEXT NOT NULL UNIQUE,
    email         TEXT NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    role          TEXT NOT NULL DEFAULT 'USER' CHECK (role IN ('USER', 'ADMIN')),
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS books (
    id               BIGSERIAL PRIMARY KEY,
    title            TEXT NOT NULL,
    author           TEXT NOT NULL,
    year             INT NOT NULL CHECK (year >= 1000 AND year <= EXTRACT(YEAR FROM NOW())::INT + 1),
    genre            TEXT NOT NULL DEFAULT 'general',
    total_copies     INT NOT NULL CHECK (total_copies > 0),
    available_copies INT NOT NULL CHECK (available_copies >= 0)
);

CREATE TABLE IF NOT EXISTS readers (
    id         BIGSERIAL PRIMARY KEY,
    first_name TEXT NOT NULL,
    last_name  TEXT NOT NULL,
    email      TEXT NOT NULL UNIQUE,
    age        INT NOT NULL CHECK (age >= 0 AND age <= 120),
    is_active  BOOLEAN NOT NULL DEFAULT TRUE
);

CREATE TABLE IF NOT EXISTS loans (
    id          BIGSERIAL PRIMARY KEY,
    book_id     BIGINT NOT NULL REFERENCES books(id) ON DELETE RESTRICT,
    reader_id   BIGINT NOT NULL REFERENCES readers(id) ON DELETE RESTRICT,
    borrowed_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    due_date    TIMESTAMPTZ NOT NULL,
    returned_at TIMESTAMPTZ,
    is_returned BOOLEAN NOT NULL DEFAULT FALSE
);

CREATE INDEX IF NOT EXISTS idx_loans_reader_active ON loans(reader_id) WHERE is_returned = FALSE;
CREATE INDEX IF NOT EXISTS idx_loans_book_active ON loans(book_id) WHERE is_returned = FALSE;
CREATE INDEX IF NOT EXISTS idx_books_title_author ON books(title, author);
