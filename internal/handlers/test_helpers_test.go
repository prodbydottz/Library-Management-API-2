package handlers

import "github.com/dottzotb/library-management-api/internal/response"

func responseNotFound() error {
	return response.NotFound("book not found")
}
