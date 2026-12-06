package models

type OverallStats struct {
	TotalBooks      int `json:"total_books"`
	TotalCopies     int `json:"total_copies"`
	AvailableCopies int `json:"available_copies"`
	TotalReaders    int `json:"total_readers"`
	ActiveReaders   int `json:"active_readers"`
	TotalLoans      int `json:"total_loans"`
	ActiveLoans     int `json:"active_loans"`
	ReturnedLoans   int `json:"returned_loans"`
}

type BookStats struct {
	TotalBooks      int `json:"total_books"`
	TotalCopies     int `json:"total_copies"`
	AvailableCopies int `json:"available_copies"`
	DistinctGenres  int `json:"distinct_genres"`
}

type ReaderStats struct {
	TotalReaders    int `json:"total_readers"`
	ActiveReaders   int `json:"active_readers"`
	InactiveReaders int `json:"inactive_readers"`
}

type LoanStats struct {
	TotalLoans    int `json:"total_loans"`
	ActiveLoans   int `json:"active_loans"`
	ReturnedLoans int `json:"returned_loans"`
}
