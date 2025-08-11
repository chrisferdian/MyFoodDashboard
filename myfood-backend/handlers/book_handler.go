package handlers

import (
	"database/sql"
	"encoding/json"
	"myfood-backend/db" // 👈 this one is required
	"net/http"
	"strconv"
	"strings"

	"myfood-backend/models"

	"github.com/gorilla/mux"
)

var books []models.Book
var nextID = 1

// GetBooks godoc
// @Summary      Get all books
// @Description  Retrieve all books from the database
// @Tags         books
// @Produce      json
// @Success      200  {array}  models.Book
// @Router       /books [get]
func GetBooks(w http.ResponseWriter, r *http.Request) {
	rows, err := db.DB.Query("SELECT id, title, author, year FROM books")
	if err != nil {
		http.Error(w, "Failed to fetch books", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var result []models.Book

	for rows.Next() {
		var b models.Book
		err := rows.Scan(&b.ID, &b.Title, &b.Author, &b.Year)
		if err != nil {
			http.Error(w, "Scan error", http.StatusInternalServerError)
			return
		}
		result = append(result, b)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

// GetBook godoc
// @Summary      Get a book by ID
// @Description  Retrieve a single book by its ID
// @Tags         books
// @Produce      json
// @Param        id   path      int  true  "Book ID"
// @Success      200  {object}  models.Book
// @Failure      400  {string}  string  "Invalid ID"
// @Failure      404  {string}  string  "Book not found"
// @Router       /books/{id} [get]
func GetBook(w http.ResponseWriter, r *http.Request) {
	idParam := mux.Vars(r)["id"]
	id, err := strconv.Atoi(idParam)
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	var book models.Book
	err = db.DB.QueryRow("SELECT id, title, author, year FROM books WHERE id = ?", id).
		Scan(&book.ID, &book.Title, &book.Author, &book.Year)

	if err != nil {
		if err == sql.ErrNoRows {
			http.Error(w, "Book not found", http.StatusNotFound)
		} else {
			http.Error(w, "Query error", http.StatusInternalServerError)
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(book)
}

// CreateBook godoc
// @Summary      Create a new book
// @Description  Add a new book to the collection
// @Tags         books
// @Accept       json
// @Produce      json
// @Param        book  body      models.Book  true  "Book to create"
// @Success      200   {object}  models.Book
// @Failure      400   {string}  string  "Invalid input"
// @Router       /books [post]
func CreateBook(w http.ResponseWriter, r *http.Request) {
	var book models.Book
	err := json.NewDecoder(r.Body).Decode(&book)
	if err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if strings.TrimSpace(book.Title) == "" ||
		strings.TrimSpace(book.Author) == "" ||
		book.Year <= 0 {
		http.Error(w, "Title, author, and valid year are required", http.StatusBadRequest)
		return
	}

	res, err := db.DB.Exec("INSERT INTO books (title, author, year) VALUES (?, ?, ?)",
		book.Title, book.Author, book.Year)
	if err != nil {
		http.Error(w, "Insert failed", http.StatusInternalServerError)
		return
	}

	id, _ := res.LastInsertId()
	book.ID = int(id)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(book)
}

// UpdateBook godoc
// @Summary      Update an existing book
// @Description  Modify a book's title, author, or year by ID
// @Tags         books
// @Accept       json
// @Produce      json
// @Param        id    path      int          true  "Book ID"
// @Param        book  body      models.Book  true  "Updated book"
// @Success      200   {object}  models.Book
// @Failure      400   {string}  string  "Invalid input"
// @Failure      404   {string}  string  "Book not found"
// @Router       /books/{id} [put]
func UpdateBook(w http.ResponseWriter, r *http.Request) {
	idParam := mux.Vars(r)["id"]
	id, err := strconv.Atoi(idParam)
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	var updatedBook models.Book
	err = json.NewDecoder(r.Body).Decode(&updatedBook)
	if err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if strings.TrimSpace(updatedBook.Title) == "" ||
		strings.TrimSpace(updatedBook.Author) == "" ||
		updatedBook.Year <= 0 {
		http.Error(w, "Title, author, and valid year are required", http.StatusBadRequest)
		return
	}

	res, err := db.DB.Exec("UPDATE books SET title = ?, author = ?, year = ? WHERE id = ?",
		updatedBook.Title, updatedBook.Author, updatedBook.Year, id)

	if err != nil {
		http.Error(w, "Update failed", http.StatusInternalServerError)
		return
	}

	rowsAffected, _ := res.RowsAffected()
	if rowsAffected == 0 {
		http.Error(w, "Book not found", http.StatusNotFound)
		return
	}

	updatedBook.ID = id
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(updatedBook)
}

// DeleteBook godoc
// @Summary      Delete a book
// @Description  Remove a book from the collection by ID
// @Tags         books
// @Produce      json
// @Param        id   path      int  true  "Book ID"
// @Success      204  {string}  string  "No Content"
// @Failure      400  {string}  string  "Invalid ID"
// @Failure      404  {string}  string  "Book not found"
// @Router       /books/{id} [delete]
func DeleteBook(w http.ResponseWriter, r *http.Request) {
	idParam := mux.Vars(r)["id"]
	id, err := strconv.Atoi(idParam)
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	res, err := db.DB.Exec("DELETE FROM books WHERE id = ?", id)
	if err != nil {
		http.Error(w, "Delete failed", http.StatusInternalServerError)
		return
	}

	rowsAffected, _ := res.RowsAffected()
	if rowsAffected == 0 {
		http.Error(w, "Book not found", http.StatusNotFound)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
