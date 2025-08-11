# 🍱 myfood-backend

A backend API for managing books and processing URLs — built with Go, SQLite, and fully documented using Swagger.  
Ideal for technical assessments or as a starter backend for real-world applications.

---

## 🛠 Tech Stack

- **Go** 1.21+
- **SQLite** (via `database/sql`)
- **Gorilla Mux** for routing
- **Swagger** for API documentation
- **Air** for hot-reloading during development

---

## 📦 Project Structure

myfood-backend/
├── main.go
├── go.mod / go.sum
├── db/
│ └── sqlite.go
├── handlers/
│ ├── book_handler.go
│ └── url_handler.go
├── models/
│ └── book.go
├── docs/ # auto-generated Swagger files
├── myfood.db # SQLite database
├── .air.toml # Air dev config
└── README.md

---

## 🚀 Getting Started

### 1. Install Go modules

```bash
go mod tidy
```

### 2. Run the API
With `go run:`

``` bash
go run main.go
```

Or with hot reload (`air`):

Install air (if you haven’t):
```
go install github.com/cosmtrek/air@latest
```

Then run:
```
air
```

🔁 App will reload automatically on file change.


## 📘 Swagger Docs
Interactive API documentation is available at:

👉 http://localhost:8080/swagger/index.html

Generated with `swag`:
```
swag init
```

## 📚 API Endpoints

📘 Books
| Method | Endpoint      | Description             |
| ------ | ------------- | ----------------------- |
| GET    | `/books`      | List all books          |
| GET    | `/books/{id}` | Get a specific book     |
| POST   | `/books`      | Add a new book          |
| PUT    | `/books/{id}` | Update an existing book |
| DELETE | `/books/{id}` | Delete a book           |

🔗 URL Processing
| Method | Endpoint       | Description                          |
| ------ | -------------- | ------------------------------------ |
| POST   | `/process-url` | Process and normalize a provided URL |


## 🧪 Running Tests
Run unit tests with coverage:

```
go test ./handlers/ -v
```

✅ Coverage: ~93%

## 🧼 Features
- Full CRUD for books with validation
- SQLite database integration
- URL processing (canonicalization, redirection)
- Swagger docs with detailed annotations
- Clean structure and modular code
- Dev-friendly hot reloading with air
- Unit tests with high coverage

## 💡 Ideas for Extension
- Add JWT authentication middleware
- Migrate to PostgreSQL or MySQL
- Add pagination + filtering to /books

### 👨‍💻 Author
Developed by Chris Ferdian — 2025