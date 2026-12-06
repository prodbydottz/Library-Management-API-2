package response

import (
	"encoding/json"
	"net/http/httptest"
	"testing"
)

func TestJSONWritesEnvelope(t *testing.T) {
	w := httptest.NewRecorder()
	JSON(w, 200, map[string]string{"status": "ok"})

	if w.Code != 200 {
		t.Fatalf("expected status 200, got %d", w.Code)
	}

	var body APIResponse
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if !body.IsSuccess || body.Result == nil || body.ErrorCode != nil {
		t.Fatalf("unexpected response envelope: %v", body)
	}
}

func TestErrorMapsAppError(t *testing.T) {
	w := httptest.NewRecorder()
	Error(w, NotFound("book not found"))

	if w.Code != 404 {
		t.Fatalf("expected status 404, got %d", w.Code)
	}

	var body APIResponse
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if body.IsSuccess || body.ErrorCode == nil || *body.ErrorCode != "NOT_FOUND" {
		t.Fatalf("unexpected error envelope: %v", body)
	}
}
