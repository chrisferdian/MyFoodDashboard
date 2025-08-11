package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"myfood-backend/models"
	"github.com/gorilla/mux"
)

func resetBooks() {
	books = []models.Book{}
	nextID = 1
}

func TestBookHandlers(t *testing.T) {
	resetBooks()

	// --- Create a new book ---
	t.Run("CreateBook", func(t *testing.T) {
		newBook := models.Book{
			Title:  "The Pragmatic Programmer",
			Author: "Andy Hunt",
			Year:   1999,
		}
		body, _ := json.Marshal(newBook)
		req := httptest.NewRequest("POST", "/books", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")

		rr := httptest.NewRecorder()
		handler := http.HandlerFunc(CreateBook)
		handler.ServeHTTP(rr, req)

		if rr.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d", rr.Code)
		}

		var created models.Book
		json.Unmarshal(rr.Body.Bytes(), &created)
		if created.ID != 1 {
			t.Errorf("expected ID 1, got %d", created.ID)
		}
	})

	// --- Get all books ---
	t.Run("GetBooks", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/books", nil)
		rr := httptest.NewRecorder()

		handler := http.HandlerFunc(GetBooks)
		handler.ServeHTTP(rr, req)

		if rr.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d", rr.Code)
		}
	})

	// --- Get book by ID ---
	t.Run("GetBook", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/books/1", nil)
		rr := httptest.NewRecorder()
		handler := http.HandlerFunc(GetBook)

		// Simulate route param
		req = muxWithVars(req, "id", "1")

		handler.ServeHTTP(rr, req)

		if rr.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d", rr.Code)
		}
	})

	// --- Get non-existing book ---
	t.Run("GetBook_NotFound", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/books/999", nil)
		rr := httptest.NewRecorder()
		handler := http.HandlerFunc(GetBook)

		req = muxWithVars(req, "id", "999")

		handler.ServeHTTP(rr, req)
		if rr.Code != http.StatusNotFound {
			t.Fatalf("expected 404, got %d", rr.Code)
		}
	})

	// --- Update book ---
	t.Run("UpdateBook", func(t *testing.T) {
		updated := models.Book{
			Title:  "Updated Title",
			Author: "Updated Author",
			Year:   2000,
		}
		body, _ := json.Marshal(updated)
		req := httptest.NewRequest("PUT", "/books/1", bytes.NewBuffer(body))
		req = muxWithVars(req, "id", "1")
		rr := httptest.NewRecorder()
		handler := http.HandlerFunc(UpdateBook)

		handler.ServeHTTP(rr, req)

		if rr.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d", rr.Code)
		}
	})

	// --- Delete book ---
	t.Run("DeleteBook", func(t *testing.T) {
		req := httptest.NewRequest("DELETE", "/books/1", nil)
		req = muxWithVars(req, "id", "1")
		rr := httptest.NewRecorder()
		handler := http.HandlerFunc(DeleteBook)

		handler.ServeHTTP(rr, req)

		if rr.Code != http.StatusNoContent {
			t.Fatalf("expected 204, got %d", rr.Code)
		}
	})

	// --- Delete non-existing book ---
	t.Run("DeleteBook_NotFound", func(t *testing.T) {
		req := httptest.NewRequest("DELETE", "/books/999", nil)
		req = muxWithVars(req, "id", "999")
		rr := httptest.NewRecorder()
		handler := http.HandlerFunc(DeleteBook)

		handler.ServeHTTP(rr, req)

		if rr.Code != http.StatusNotFound {
			t.Fatalf("expected 404, got %d", rr.Code)
		}
	})

	t.Run("CreateBook_Invalid", func(t *testing.T) {
		invalid := models.Book{
			Title:  "",
			Author: "Someone",
			Year:   0,
		}
		body, _ := json.Marshal(invalid)
		req := httptest.NewRequest("POST", "/books", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
	
		rr := httptest.NewRecorder()
		handler := http.HandlerFunc(CreateBook)
		handler.ServeHTTP(rr, req)
	
		if rr.Code != http.StatusBadRequest {
			t.Fatalf("expected 400, got %d", rr.Code)
		}
	})

	t.Run("UpdateBook_Invalid", func(t *testing.T) {
		invalid := models.Book{
			Title:  "",
			Author: "",
			Year:   -1,
		}
		body, _ := json.Marshal(invalid)
		req := httptest.NewRequest("PUT", "/books/1", bytes.NewBuffer(body))
		req = muxWithVars(req, "id", "1")
		rr := httptest.NewRecorder()
		handler := http.HandlerFunc(UpdateBook)
	
		handler.ServeHTTP(rr, req)
	
		if rr.Code != http.StatusBadRequest {
			t.Fatalf("expected 400, got %d", rr.Code)
		}
	})
	
}

func muxWithVars(req *http.Request, key, value string) *http.Request {
	return mux.SetURLVars(req, map[string]string{key: value})
}