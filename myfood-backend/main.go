package main

import (
	"log"
	"net/http"

	"myfood-backend/db"
	"myfood-backend/handlers"

	gorillaHandlers "github.com/gorilla/handlers"
	"github.com/gorilla/mux"

	_ "myfood-backend/docs"

	httpSwagger "github.com/swaggo/http-swagger"
)

// @title           MyFood API
// @version         1.0
// @description     This is the MyFood Book Management API.
// @host            localhost:8080
// @BasePath        /
func main() {
	db.Init()

	router := mux.NewRouter()

	router.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Healthy!"))
	}).Methods("GET")

	// Book API
	router.HandleFunc("/books", handlers.GetBooks).Methods("GET")
	router.HandleFunc("/books/{id}", handlers.GetBook).Methods("GET")
	router.HandleFunc("/books", handlers.CreateBook).Methods("POST")
	router.HandleFunc("/books/{id}", handlers.UpdateBook).Methods("PUT")
	router.HandleFunc("/books/{id}", handlers.DeleteBook).Methods("DELETE")

	// URL Processing API
	router.HandleFunc("/process-url", handlers.ProcessURL).Methods("POST")

	// Swagger docs
	router.PathPrefix("/swagger/").Handler(httpSwagger.WrapHandler)

	// ✅ Apply CORS to router before serving
	corsOpts := gorillaHandlers.AllowedOrigins([]string{"http://localhost:3000"})
	corsHeaders := gorillaHandlers.AllowedHeaders([]string{"Content-Type"})
	corsMethods := gorillaHandlers.AllowedMethods([]string{"GET", "POST", "PUT", "DELETE"})

	log.Println("🚀 Server running at http://localhost:8080")
	log.Fatal(
		http.ListenAndServe(
			":8080",
			gorillaHandlers.CORS(corsOpts, corsHeaders, corsMethods)(router),
		),
	)
}
